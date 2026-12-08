# names

人名与企业名称：按文化把人名拆成名、姓、父名等部分并读成拉丁字母，在企业名称里找出组织形式（大类与国家）并拆出中国名称的地区、字号、行业。每个操作收一批值（最多 1000 个），按顺序给出每个值的结果；拆不开、读不出是正常的结果（`problems`），不是错误。不记录请求的内容（人名是个人信息）。

- 契约：[`contract/openapi.yaml`](contract/openapi.yaml)；清单：[`gear.yaml`](gear.yaml)。改了契约后跑 `go generate ./gen/...`，再 `go mod tidy`。
- 各语言的实现都要通过的用例：`tests/cases/<操作>.json`，一个操作一个文件（`operation`、`cases`）。每个用例是一批里的一项：`params` 是整批共用的参数，`gear_test.go` 的 `batch` 写明哪几个字段组成请求里的一项（`a_text:a` 把用例的 `a_text` 放进那一项的 `a`；只写一个不带 `:` 的字段时，那一项就是这个字段的值本身），其余字段是这一项的结果；`batch` 的字段为空时，用例的 `request` 是整个请求，其余字段是整个响应。`note` 是用例的说明，不参与比较。用例里的数读成 `json.Number`，保留原文（`1.10` 不变成 `1.1`）原样发出；结果与用例按数值精确比、不按写法（`1.1` 等于 `1.10`，超出 float64 精度的整数也分得开）——读与比只在 `internal/casejson`，`gear_test.go` 与 `bench/` 都用它。同一组 `params` 的用例合成一批发出，超过契约里那个字段的 `maxItems` 时分成几批。
- Go：`github.com/ZhijieGears/names`；`names.New(数据目录, 配置)` 实现生成的 `gen.Handler`，`Open`、`Handler`、`Manifest` 与 `New` 的签名每个 Gear 都一样（没有数据的也收数据目录、不用它；gearcheck 核对），launchpad 在进程内直接调，远程调用用 `gen.Client`，签名相同。操作的错误响应引用契约里的 `#/components/responses/Problem`，`Gear.NewError` 用 `gearkit.ProblemFor` 填它。
- 单独运行：`gear-names serve --socket PATH` 或 `--port N`，有数据时加 `--data DIR`，有模型时加 `--models DIR`，配置用 `--config FILE`；`/healthz`、`/manifest` 与 `Gear-Timeout` 头来自 [gearkit](https://github.com/ZhijieGears/gearkit)。
- 每个期望值写明出处（launchpad `docs/platform/gears.md` 2.4 节）：每个用例的 `source` 是外部出处的网址（`https://…`：法规或官方的例题、官方计算器的输出、标准的测试向量），或 `reference`（`tests/make/` 的参照实现算出、或 `tests/sources/` 下存的参照输出，两者至少有一个）；实现回显的字段（例如所用规则的版本）列在文件的 `echo` 里，不参与比较；结果里嵌套的字段写成路径（`symbols.position`，经过列表时对每一项）。`TestCaseSources` 查每个用例都写了。
- 要靠构建标签才编进来的部分（默认不该编进来的：要专利许可的编解码，例如 image 的 `heic`；要 C 库的）：标签写进 `gear.yaml` 的 `build_tags`。用例里写 `without: {<标签>: {<字段>: <没编进它时的期望值>, …}}`，值为 `null` 的字段那时不出现；带这个标签编译的测试文件里写 `func init() { casejson.Built["<标签>"] = true }`。`gear_test.go` 与 `bench/cases` 读用例时按这次编进了哪些换上对应的期望值。gearcheck 核对代码里用到的标签（`//go:build` 与 `casejson.Built` 的键）正是 `build_tags` 声明的，并对每个标签多跑一轮 lint 与测试（devkit 的 README），Gear 自己不写再跑一遍测试的代码；标签要 C 库时，`ci.yml` 给 `go-gear.yml` 加 `apt-packages: <Ubuntu 包名>`。
- `tests/make/`：程序生成的用例的生成器与参照实现，一个 Go 的 `main` 包：`go run ./tests/make <目录>` 把它生成的文件按在 `tests/` 下的相对路径（`cases/<操作>.json`、`sources/…`）写进那个目录；`TestGeneratedCasesAreCurrent` 重新生成、逐字节比提交的文件，CI 里随测试一起跑；它不能导入被测的实现（模块里只许 `internal/casejson`），否则写进去的是实现回显。改了生成器后跑 `go run ./tests/make tests` 再提交。没有 `tests/make/` 时这项不跑。
- 加载单位（数据包、原始文件、模型与从代码或数据建出来的东西）在 `New` 里登记进 `gearkit.Units`，默认启动时加载，配置的 `lazy` 改成第一次用到时（只由项目选）。测试在启动时加载的方式下跑全部用例；懒加载只验证两件事（launchpad `docs/platform/performance.md` 第 2 节）：`gear_test.go` 的 `unitCase` 给每个单位指定一条用到它的用例（文件与 `note`），`TestLazyUnitsLoadOnFirstUse` 在全懒的 Gear 上跑它，再让 8 个请求同时第一次用到它；CI 带 `-race`（`ci.yml` 的 `race: true`）。数据包与原始文件的构建程序在 `data/`：`go run ./data/build`（用法见 gearkit 的 README）。
- 测试用发布了的数据包，不在每次运行时重建数据或重新生成表：要从代码或来源建出来的，缓存在临时目录之外、以输入的哈希为键；生成的文件是不是最新的，只在 `TestGeneratedCasesAreCurrent` 里比一次（calendar 的整套测试由此从 28.9 s 降到 1.8 s）。
- 比较分配次数的测试在 `-race` 下数不准（竞态检测时 `sync.Pool` 随机丢掉放回的对象）：这项比较放进一对文件，`//go:build !race` 的那份比，`//go:build race` 的那份只跳过这一项，其余照常跑。

- 参照的输出存在 `tests/sources/`（launchpad `docs/platform/gears.md` 2.4 节），由 `bench/native/` 的程序写出（运行方法写在程序开头），`sources_test.go` 逐条与 Gear 比；契约有意不同的逐条写明原因，列出的不同已不存在、或没列出的不同都报错：
  - [`nameparser/persons.json`](tests/sources/nameparser/persons.json)：nameparser 3.2.1 按用例的语言包拆的名、中间名与姓（`nameparser_vectors.py`）。
  - [`pinyin-pro/readings.json`](tests/sources/pinyin-pro/readings.json)：pinyin-pro 3.29.5 姓氏模式的中文人名拼音（`pinyin-pro/vectors.mjs`，先在那个目录 `npm ci`）。
  - [`icu/readings.json`](tests/sources/icu/readings.json)：ICU4J 77.1 的 CLDR 转写 Han-Latin/Names 给的中文人名拼音（`icu/IcuNamesVectors.java`，要 Java 与 icu4j-77.1.jar）。
  - [`cleanco/companies.json`](tests/sources/cleanco/companies.json)：cleanco 2.3 去掉组织形式后的名称（`cleanco_vectors.py`）。
  - [`companynameparser/cn.json`](tests/sources/companynameparser/cn.json)：companynameparser 0.1.8 拆出的中国名称的地点、品牌、行业（`companynameparser_vectors.py`）。

## 调用的 Gear 与数据

- `needs`：[lexical](https://github.com/ZhijieGears/lexical)（主版本 0）读人名：中文名的拼音（`toPinyin`）、韩文与日文假名的罗马字（`romanize`）；[address](https://github.com/ZhijieGears/address)（主版本 0，它再 `needs` identifier）把中国企业名称开头或括号里的地名读成行政区划（`parseAddresses`）。中间结果离开姓名与企业名称就没有意义，所以由 Gear 调，不由 launchpad 组合；拼音词典与区划表都只在各自的 Gear 里，这里不另带一份（launchpad `docs/platform/gears.md` 2.2 节）。只在要读音时才用到 lexical、只在中国名称里才用到 address，两者都是加载单位，可以配成懒加载。加载的读数（`candidates.yaml` 的 `load`，装上全部数据）：全部在启动时加载 2.17 s、126.5 MB，其中 lexical 2.16 s、124 MB，address 14.6 ms、2.5 MB，legalforms 与 surnames 各约 0.1 ms、11 KB。这笔成本几乎都是 names 用不到的 lexical 单位：names 只用 lexical 的 `pinyin` 与 `romanize`，项目在配置的 `needs.lexical.lazy` 里列出 lexical 的其余单位（例如 `["lingua", "ipadic-lang-ja", "jieba-lang-zh", "opencc", "collation", "dates"]`，名字见 lexical 的 README），它们就推迟到第一次用到时才加载，启动时只剩 pinyin（约 0.04 s、3.3 MB）与代码里建的小表（各不到 2 ms）；不要读音的项目把 `lexical` 整个配进 `lazy`。address 有它自己读人名的规则，不调 names：依赖的方向是 names 调 address。
- 数据包（`go run ./data/build`，用法见 gearkit 的 README；来源的存档在 `data/<表>/sources`）：
  - `surnames`：中文姓氏（单姓与复姓，简体与繁体）与它们作为姓的读音，55 KB，整包。两个来源：pinyin-pro 3.29.5 的姓氏表（MIT，约 490 个，带声调，如单 shàn、尉迟 yù chí）与 Chinese Surnames Dataset（CC BY 4.0，1024 个，不带声调）；两边都有的用 pinyin-pro 的读音（不带声调的拼写只在折、召、六上不同，CLDR 的 Han-Latin/Names 与 pinyin-pro 一致）。只有不带声调的读音时，从 lexical 给的这个字的各个读音里挑拼写相同的那个（单读 shàn 而不是 dān）。用来认复姓与双姓、读多音字姓氏。
  - `legalforms`：组织形式的写法（大小写、变音符、点与空格不算）与它们代表的组织形式（大类、国家、通常的缩写、当地语言的名称），约 31 KB，整包。以 tradename v0.1.3 的组织形式表（MIT，约 60 个国家的约 80 种组织形式）为底，加上按各国公司法整理的写法，每条在 `data/legalforms.go` 里写明法条：CN、ES、JP、KR、PT、BR、MX、AR、CL、CO、PE。一国的法律给出的写法替换 tradename 在同一写法下的这国的组织形式。不用 GLEIF 的 ELF 代码表，也不用由它派生的数据（rigour、fingerprints、corp-names 等），所以结果没有 ELF 代码；不在这些国家里的组织形式只认得各国通用的写法（Ltd、Co、JSC……）。

功能目录分给这个 Gear 的功能：

- 姓名处理：按文化拆分与读音（名与姓的顺序、复合姓、父名、中文复姓与多音字姓氏、间隔号）
- 企业名称解析：组织形式（Ltd、GmbH、有限公司……）、字号、行业、地区

每个功能做到了哪一步、依据哪些标准与法规、五类候选找到了什么、比过哪些、选了哪个：[`candidates.yaml`](candidates.yaml)（写法见 devkit 的 README）。

## 候选与选择

四个部分都只有自己写的用例全过，所以都“适配已定，不测”，只量加载的读数（每个部分的候选与理由见 [`candidates.yaml`](candidates.yaml)）：

- 人名拆分：nameparser 3.2.1 最全（各语言包、昵称、婚前姓），用例 21/27，是差分参照；不认空格隔开的双姓、pt 的两个姓、阿拉伯的 kunya 与 nasab、匈牙利语的姓在前、大写写的姓，且是 LGPL。别的候选只做英语姓名。
- 人名读音：pinyin-pro 3.29.5 的姓氏模式与 ICU 的 Han-Latin/Names 读对了全部中文用例的音节，两者都是参照（pinyin-pro 也是 `surnames` 数据包的来源之一）；都没有 GB/T 28039 的写法、韩文名的规则与日文，要 Node.js 或 JVM/ICU。python-pinyin 没有姓氏读音（曾读成 céng）；韩文的几个库都把名的音节之间的音变写出来（한복남 hanbongnam）。
- 组织形式：cleanco 2.3 是参照（只比去掉组织形式后的名称，8/14）；tradename 的表是数据的底（11/14，没有日文与韩文）。不用 GLEIF 的 ELF 代码表与由它派生的数据。
- 中文企业名称拆分：companynameparser 0.1.8 是参照，4/7，2022 年后没有更新。

该复查的时候：tradename 的组织形式表更新、或要加一个国家时重建 `legalforms`；nameparser 加了按文化的规则（双姓、两个姓、父名）时再比人名拆分；lexical 改了拼音词典时重跑读音的参照。

`bench/` 的分工（devkit 的 README）：`bench/cases` 按部分从 `tests/cases/` 挑用例，`bench/adapt/owngear` 调自己的实现，`bench/compare/parts.go` 列每个部分的候选（都只有自己写的，不计时），`bench/load` 量加载（装上已发布的数据包与 `needs` 的 Gear 的数据）。

## 版本

Go 1.27.4。

## 许可证

Apache-2.0。
