package names

import (
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/names/internal/casejson"
)

// The reference outputs in tests/sources (launchpad docs/platform/gears.md section 2.4) are compared with the
// Gear's answers on the same values: each vector agrees, or its value is listed with why the contract answers
// otherwise, and a listed value must still differ.

type vectorFile struct {
	Reference map[string]any   `json:"reference"`
	Vectors   []map[string]any `json:"vectors"`
}

func readVectors(t *testing.T, path string) vectorFile {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("tests", "sources", path))
	if err != nil {
		t.Fatal(err)
	}
	var f vectorFile
	if err := casejson.Decode(b, &f); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	for _, k := range []string{"name", "version", "runtime"} {
		if f.Reference[k] == nil {
			t.Errorf("%s: reference has no %s", path, k)
		}
	}
	return f
}

func answer(t *testing.T, url, path string, v map[string]any) map[string]any {
	t.Helper()
	req := map[string]any{}
	if p, ok := v["params"].(map[string]any); ok {
		maps.Copy(req, p)
	}
	req["values"] = []any{v["value"]}
	code, _, body, err := post(url+path, req)
	var got struct{ Results []map[string]any }
	if err != nil || code != http.StatusOK || casejson.Decode(body, &got) != nil || len(got.Results) != 1 {
		t.Fatalf("%s %v: %d %s %v", path, v["value"], code, body, err)
	}
	return got.Results[0]
}

func str(m map[string]any, k string) string {
	s, _ := m[k].(string)
	return s
}

func join(parts ...string) string { return strings.Join(strings.Fields(strings.Join(parts, " ")), " ") }

func compareVectors(t *testing.T, path, op string, differences map[string]string, agree func(got, ref map[string]any) bool) {
	t.Helper()
	dir, c := installed(t, gearkit.Config{})
	s := serverWith(t, dir, c)
	f := readVectors(t, path)
	agreed := 0
	for _, v := range f.Vectors {
		got := answer(t, s.URL, op, v)
		value := str(v, "value")
		same := agree(got, v)
		why, listed := differences[value]
		switch {
		case same && listed:
			t.Errorf("%s: %s now agrees with the reference; drop it from the differences (%s)", path, value, why)
		case !same && !listed:
			t.Errorf("%s: %s differs from the reference:\n got %v\n ref %v", path, value, got, v)
		case same:
			agreed++
		}
	}
	t.Logf("%s: %d/%d agree", path, agreed, len(f.Vectors))
}

// nameparserDifferences: where the contract splits a name otherwise than nameparser 3.2.1.
var nameparserDifferences = map[string]string{
	"刘杨 帆":               "a family name given apart by a space is a double surname (GB/T 28039-2011 5.1.2); nameparser reads 杨 as the given name",
	"项司徒 文良":             "a family name given apart by a space is a double surname (GB/T 28039-2011 5.1.2); nameparser reads 司徒 as the given name",
	"东方岳 峰":              "a family name given apart by a space is a double surname (GB/T 28039-2011 5.1.2); nameparser reads 岳 as the given name",
	"海伦・凯勒":              "the contract reads the katakana middle dot as the 间隔号 of a transliterated name in Han script; nameparser reads Japanese order",
	"山田太郎":               "the contract cannot split kanji without a space and keeps it as given (no_split); nameparser keeps it as family",
	"DE GAULLE Charles":  "the contract reads the family name written in capitals; nameparser leaves the name unsplit",
	"Luís Vaz de Camões": "pt: the contract takes two surnames (Vaz, de Camões); nameparser takes one and keeps Vaz as a middle name",
	"Abu Abdullah Muhammad ibn Ismail al-Bukhari": "ar: the contract reads the kunya, the ism and the nasab apart; nameparser takes the kunya as given and the nasab into the family",
	"Bartók Béla": "hu: the contract writes the family name first; nameparser has no Hungarian pack and reads given first",
}

// TestPersonsAgainstNameparser compares parsePersonNames with nameparser 3.2.1, the reference, on every case of
// tests/cases/parsePersonNames.json (bench/native/nameparser_vectors.py writes the vectors): the family name (or,
// without one, the patronymic) and all the names before it, given, middle and patronymic, as one text.
func TestPersonsAgainstNameparser(t *testing.T) {
	compareVectors(t, "nameparser/persons.json", "/persons/parse", nameparserDifferences, func(got, ref map[string]any) bool {
		family, given := str(got, "family"), join(str(got, "given"), str(got, "middle"), str(got, "patronymic"))
		if family == "" {
			family, given = str(got, "patronymic"), join(str(got, "given"), str(got, "middle"))
		}
		return family == str(ref, "family") && given == join(str(ref, "given"), str(ref, "middle"))
	})
}

// TestReadingsAgainstPinyinPro compares the pinyin of parsePersonNames with pinyin-pro 3.29.5 in surname mode, the
// reference, on every Han case asking for a reading (bench/native/pinyin-pro/vectors.mjs writes the vectors): the
// syllables, without the capitals, spaces, hyphens and syllable-dividing marks of GB/T 28039-2011.
func TestReadingsAgainstPinyinPro(t *testing.T) {
	compareVectors(t, "pinyin-pro/readings.json", "/persons/parse", nil, func(got, ref map[string]any) bool {
		r, _ := got["reading"].(map[string]any)
		ours := strings.NewReplacer(" ", "", "-", "", "'", "").Replace(strings.ToLower(str(r, "text")))
		var syllables []string
		list, _ := ref["syllables"].([]any)
		for _, x := range list {
			s, _ := x.(string)
			syllables = append(syllables, s)
		}
		return ours == strings.Join(syllables, "")
	})
}

// TestReadingsAgainstICU compares the pinyin of parsePersonNames with the CLDR transform Han-Latin/Names of ICU4J
// 77.1, the reference, on every Han case asking for a reading (bench/native/icu/IcuNamesVectors.java writes the
// vectors): the syllables, without capitals, spaces, hyphens and syllable-dividing marks.
func TestReadingsAgainstICU(t *testing.T) {
	compareVectors(t, "icu/readings.json", "/persons/parse", nil, func(got, ref map[string]any) bool {
		r, _ := got["reading"].(map[string]any)
		plain := strings.NewReplacer(" ", "", "-", "", "'", "")
		return plain.Replace(strings.ToLower(str(r, "text"))) == plain.Replace(str(ref, "reading"))
	})
}

// cleancoDifferences: where the contract reads a legal form that cleanco 2.3 does not know, so its base name keeps
// the form (tests/sources/cleanco/companies.json).
var cleancoDifferences = map[string]string{
	"Construcciones García S.L.U.":      "cleanco 2.3 has no S.L.U.; the Ley de Sociedades de Capital article 13 has it",
	"Cemex, S.A.B. de C.V.":             "cleanco 2.3 reads only C.V. as a form; tradename's table has S.A.B. de C.V.",
	"Bodegas Torres, Sociedad Limitada": "cleanco 2.3 has no Sociedad Limitada; Ley de Sociedades de Capital article 6 allows it",
	"トヨタ自動車株式会社":                        "cleanco 2.3 has no Japanese forms",
	"株式会社三菱UFJ銀行":                       "cleanco 2.3 has no Japanese forms and reads none at the start",
	"주식회사 카카오":                          "cleanco 2.3 has no Korean forms",
	"北京字节跳动科技有限公司":                      "cleanco 2.3 has no Chinese forms",
	"深圳市腾讯计算机系统有限公司":                    "cleanco 2.3 has no Chinese forms",
	"华为技术有限公司":                          "cleanco 2.3 has no Chinese forms",
	"小米科技有限责任公司":                        "cleanco 2.3 has no Chinese forms",
	"字节跳动（北京）科技有限公司":                    "cleanco 2.3 has no Chinese forms",
	"中国工商银行股份有限公司北京市分行":                 "cleanco 2.3 has no Chinese forms or branches",
	"广州白云山医药集团股份有限公司":                   "cleanco 2.3 has no Chinese forms",
}

// TestLegalFormsAgainstCleanco compares the base names of parseCompanyNames with cleanco 2.3, the reference, on every
// case of tests/cases/parseCompanyNames.json (bench/native/cleanco_vectors.py writes the vectors).
func TestLegalFormsAgainstCleanco(t *testing.T) {
	compareVectors(t, "cleanco/companies.json", "/companies/parse", cleancoDifferences, func(got, ref map[string]any) bool {
		return str(got, "base_name") == str(ref, "basename")
	})
}

// companynameparserDifferences: where the contract splits a Chinese name otherwise than companynameparser 0.1.8.
var companynameparserDifferences = map[string]string{
	"华为技术有限公司":          "companynameparser 0.1.8 leaves the name whole as its brand; the contract reads 技术 as the industry and 有限公司 as the form",
	"中国工商银行股份有限公司北京市分行": "the contract keeps 北京市 with the branch and reads 银行 as the industry; companynameparser takes 北京市 as the place and 中国工商银行 as the brand",
	"广州白云山医药集团股份有限公司":   "the contract reads 医药 as the industry and 集团 as group; companynameparser puts both in the suffix",
}

// TestChineseCompaniesAgainstCompanynameparser compares the Chinese names of parseCompanyNames with
// companynameparser 0.1.8, the reference, on every CN case (bench/native/companynameparser_vectors.py writes the
// vectors): the region text with its place, the trade name with its brand and the industry with its trade.
func TestChineseCompaniesAgainstCompanynameparser(t *testing.T) {
	compareVectors(t, "companynameparser/cn.json", "/companies/parse", companynameparserDifferences, func(got, ref map[string]any) bool {
		region, _ := got["region"].(map[string]any)
		return str(region, "text") == str(ref, "place") && str(got, "trade_name") == str(ref, "brand") && str(got, "industry") == str(ref, "trade")
	})
}
