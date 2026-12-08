package ops

import (
	"strings"
)

// Region is the region in a Chinese company name and the divisions the address Gear read in it.
// (contract/openapi.yaml).
type Region struct {
	Text      string
	Divisions []Division
}

// Division is one administrative division (GB/T 2260 code, official name, level).
type Division struct{ Code, Name, Level string }

// cnName is a Chinese company name without its legal form and branch, waiting for its region to be read.
// (contract/openapi.yaml).
type cnName struct {
	rest    string
	group   string
	bracket [3]string
}

func newCNName(base string) *cnName {
	n := &cnName{rest: base}
	// 集团 or (集团) before the legal form (企业名称登记管理规定实施办法 (2023) article 17).
	for _, g := range []string{"(集团)", "集团"} {
		if r, ok := strings.CutSuffix(base, g); ok && len([]rune(r)) >= 2 {
			n.rest, n.group = r, "集团"
			break
		}
	}
	// A region in brackets after the trade name (企业名称登记管理规定实施办法 (2023) article 9).
	if open := strings.Index(n.rest, "("); open > 0 {
		if end := strings.Index(n.rest[open:], ")"); end > 0 && len([]rune(n.rest[:open])) >= 2 {
			n.bracket = [3]string{n.rest[:open], n.rest[open+1 : open+end], n.rest[open+end+1:]}
		}
	}
	return n
}

// regionTexts are the texts the address Gear is asked to read: the bracketed text, and every leading part of
// the name of two to twelve characters (contract/openapi.yaml).
func (n *cnName) regionTexts() []string {
	if n.bracket[1] != "" {
		return []string{n.bracket[1]}
	}
	r := []rune(n.rest)
	var out []string
	for k := 2; k <= min(12, len(r)-1); k++ {
		out = append(out, string(r[:k]))
	}
	return out
}

// CompanyRegionTexts lists the texts whose divisions FinishCompanies needs (contract/openapi.yaml).
func CompanyRegionTexts(cs []Company) []string {
	var out []string
	for _, c := range cs {
		if c.cn != nil {
			out = append(out, c.cn.regionTexts()...)
		}
	}
	return out
}

// FinishCompanies splits the Chinese names into region, trade name and industry, given the divisions of the
// texts that the address Gear read whole (regions; a text it did not read whole is absent) (contract/openapi.yaml).
func FinishCompanies(cs []Company, regions map[string][]Division) {
	for i := range cs {
		c := &cs[i]
		n := c.cn
		if n == nil {
			continue
		}
		c.Group = n.group
		c.cn = nil
		if b := n.bracket; b[1] != "" {
			if d, ok := regions[b[1]]; ok || b[1] == "中国" {
				c.Region = &Region{Text: b[1], Divisions: d}
				c.TradeName = b[0]
				c.Industry = b[2]
				if b[2] == "" {
					c.TradeName, c.Industry = splitIndustry(b[0])
				}
				continue
			}
		}
		r := []rune(n.rest)
		done := false
		for k := min(12, len(r)-1); k >= 2 && !done; k-- {
			d, ok := regions[string(r[:k])]
			if !ok || !countyInFull(string(r[:k]), d) {
				continue
			}
			if trade, industry := splitIndustry(string(r[k:])); len([]rune(trade)) >= 2 {
				c.Region = &Region{Text: string(r[:k]), Divisions: d}
				c.TradeName, c.Industry = trade, industry
				done = true
			}
		}
		if !done {
			c.TradeName, c.Industry = splitIndustry(n.rest)
		}
		if len([]rune(c.TradeName)) < 2 {
			c.Problems = append(c.Problems, ProblemNoTradeName)
		}
	}
}

// splitIndustry takes the longest run of industry words off the end of s, keeping a trade name of at least two
// characters (企业名称登记管理规定实施办法 (2023) article 10).
func splitIndustry(s string) (trade, industry string) {
	trade = s
	for {
		best := ""
		for _, w := range industryWords {
			if strings.HasSuffix(trade, w) && len(w) > len(best) && len([]rune(trade))-len([]rune(w)) >= 2 {
				best = w
			}
		}
		if best == "" {
			return trade, industry
		}
		trade = strings.TrimSuffix(trade, best)
		industry = best + industry
	}
}

// industryWords name industries and business features in Chinese company names, which follow the industry
// classification (企业名称登记管理规定实施办法 (2023) article 11; 国民经济行业分类 GB/T 4754-2017): the industries in
// the short forms names use, and the business features names commonly carry (实业, 控股, 国际).
var industryWords = []string{
	"农业", "林业", "牧业", "渔业", "养殖", "种植", "农产品", "畜牧", "矿业", "煤业", "煤炭", "石油", "天然气", "化工",
	"石化", "制造", "制药", "医药", "生物", "药业", "食品", "饮料", "酒业", "烟草", "纺织", "服装", "服饰", "鞋业",
	"皮革", "家具", "家居", "造纸", "纸业", "印刷", "包装", "文具", "体育用品", "玩具", "橡胶", "塑料", "塑胶",
	"建材", "材料", "新材料", "玻璃", "陶瓷", "水泥", "钢铁", "钢材", "金属", "有色金属", "冶金", "机械", "设备",
	"机电", "电机", "电气", "电器", "电子", "电力", "电源", "仪器", "仪表", "汽车", "汽车销售", "汽车服务", "车业",
	"船舶", "航空", "航天", "铁路", "轨道交通", "交通", "运输", "物流", "快递", "仓储", "供应链", "货运", "客运",
	"航运", "港口", "能源", "新能源", "光伏", "环保", "环境", "水务", "燃气", "热力", "建筑", "建设", "工程",
	"建筑工程", "装饰", "装修", "安装", "市政", "园林", "绿化", "房地产", "房地产开发", "地产", "置业", "物业",
	"物业管理", "批发", "零售", "商贸", "贸易", "商业", "进出口", "百货", "超市", "商店", "餐饮", "餐饮管理",
	"酒店", "酒店管理", "住宿", "旅游", "旅行社", "信息", "信息技术", "网络", "网络科技", "网络技术", "软件",
	"计算机", "系统", "数据", "大数据", "云计算", "人工智能", "智能", "通信", "通讯", "电信", "互联网", "电子商务",
	"科技", "技术", "数码", "半导体", "集成电路", "金融", "银行", "保险", "证券", "基金", "基金管理", "信托",
	"期货", "资产管理", "资本", "资产", "投资", "投资管理", "创业投资", "股权投资", "融资租赁", "租赁", "担保",
	"典当", "拍卖", "支付", "咨询", "管理", "企业管理", "管理咨询", "商务", "商务服务", "服务", "人力资源", "劳务",
	"广告", "传媒", "文化", "文化传播", "传播", "影视", "娱乐", "演艺", "出版", "教育", "教育科技", "培训",
	"医疗", "医疗器械", "器械", "健康", "养老", "卫生", "体育", "设计", "规划", "测绘", "检测", "认证", "研究",
	"研究院", "会计", "审计", "税务", "法律", "知识产权", "安全", "保安", "安防", "清洁", "家政", "维修", "化妆品",
	"日用品", "珠宝", "首饰", "工艺品", "实业", "控股", "发展", "国际", "开发", "产业", "工业", "电商", "新能源汽车",
}

// countyInFull rejects a region read down to a county from its short form (广州白云 for 白云区): after a
// prefecture such a short form is more often the start of the trade name (广州白云山医药集团股份有限公司, the
// registered name in https://www.gzbys.com).
func countyInFull(text string, d []Division) bool {
	last := d[len(d)-1]
	return last.Level != "county" || strings.HasSuffix(text, last.Name)
}
