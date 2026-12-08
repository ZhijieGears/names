package data

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"
	"golang.org/x/text/unicode/norm"
)

// pinyinProVersion pins the release of https://github.com/zh-lx/pinyin-pro whose surname readings are read.
const pinyinProVersion = "3.29.5"

// surnamesDatasetCommit pins the commit of https://github.com/liziqing/chinese-surnames-dataset (2026-08-02)
// whose surnames.json is read.
const surnamesDatasetCommit = "77a880c488fb334e5b8d77306d0112a8c57eba87"

// SurnameColumns: a row per Chinese surname, single or compound, in simplified and in traditional characters
// (surname); reading is its reading as a surname in Hanyu Pinyin with tone marks, syllables split by spaces (单
// shàn, 尉迟 yù chí), where data/surnames/sources/pinyin-pro-surname.txt gives one, else empty; plain is the
// reading without tones and spaces, lowercase, ü kept (shan, yuchi), as data/surnames/sources/chinese-surnames.json
// writes it, or from reading.
var SurnameColumns = []string{"surname", "reading", "plain"}

// surnameLine is one entry of data/surnames/sources/pinyin-pro-surname.txt: `  欧阳: 'ōu yáng', // comment`.
var surnameLine = regexp.MustCompile(`^\s*(\p{Han}+):\s*'([^']+)',`)

// plainPinyin drops tone marks and spaces and lowercases; ü stays (GB/T 28039-2011 5.1.1: Lǚ Lüè).
func plainPinyin(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(strings.ToLower(s)) {
		if r == 0x0300 || r == 0x0301 || r == 0x0304 || r == 0x030C || r == ' ' || r == '\'' {
			continue
		}
		b.WriteRune(r)
	}
	return norm.NFC.String(b.String())
}

// sameSurname compares two plain readings, taking u for ü as data/surnames/sources/chinese-surnames.json writes
// it (Lu for 吕).
func sameSurname(a, b string) bool {
	return strings.ReplaceAll(a, "ü", "u") == strings.ReplaceAll(b, "ü", "u")
}

// surnames joins two sources: the surname dictionary of pinyin-pro 3.29.5 (MIT License; about 490 surnames, with
// their readings as surnames, tone marks included) and the Chinese Surnames Dataset (CC BY 4.0; 1024 surnames with
// their traditional forms and readings without tones). Where both give a surname, pinyin-pro's reading is kept;
// they differ in tone-less spelling only for 折, 召 and 六 (dataset Zhe, Zhao, Liu; pinyin-pro shé, shào, lù, the
// readings the CLDR Han-Latin/Names transform also gives). Surnames do not change by date, so the package is a
// snapshot.
var surnames = build.Recipe{
	License: "MIT AND CC-BY-4.0",
	Attribution: "Surname readings of pinyin-pro (https://github.com/zh-lx/pinyin-pro), MIT License, Copyright (c) 2022-present zh-lx; " +
		"Chinese Surnames Dataset, maintained by liziqing and contributors (https://github.com/liziqing/chinese-surnames-dataset), " +
		"licensed under CC BY 4.0; surnames and readings only, joined with pinyin-pro's",
	Snapshot: true,
	Sources: func(time.Time) map[string]string {
		return map[string]string{
			"pinyin-pro-surname.txt": "https://raw.githubusercontent.com/zh-lx/pinyin-pro/" + pinyinProVersion + "/packages/pinyin-pro/lib/data/surname.ts",
			"chinese-surnames.json":  "https://raw.githubusercontent.com/liziqing/chinese-surnames-dataset/" + surnamesDatasetCommit + "/surnames.json",
		}
	},
	Build: func(sources *os.Root, _ []datapack.Source) (datapack.Meta, []datapack.Row, error) {
		meta := datapack.Meta{Columns: SurnameColumns, Keys: map[string][]string{"surname": {"surname"}}}
		b, err := sources.ReadFile("pinyin-pro-surname.txt")
		if err != nil {
			return meta, nil, err
		}
		readings := map[string]string{}
		for _, line := range strings.Split(string(b), "\n") {
			m := surnameLine.FindStringSubmatch(line)
			if m == nil || readings[m[1]] != "" {
				continue
			}
			if n := len(strings.Fields(m[2])); n != len([]rune(m[1])) {
				return meta, nil, fmt.Errorf("pinyin-pro-surname.txt: %s has %d syllables", m[1], n)
			}
			readings[m[1]] = m[2]
		}
		if len(readings) < 400 {
			return meta, nil, fmt.Errorf("pinyin-pro-surname.txt: only %d surnames read", len(readings))
		}
		b, err = sources.ReadFile("chinese-surnames.json")
		if err != nil {
			return meta, nil, err
		}
		var dataset []struct{ Hanzi, Pinyin, Traditional string }
		if err := json.Unmarshal(b, &dataset); err != nil {
			return meta, nil, fmt.Errorf("chinese-surnames.json: %w", err)
		}
		if len(dataset) < 1000 {
			return meta, nil, fmt.Errorf("chinese-surnames.json: only %d surnames read", len(dataset))
		}
		type entry struct{ reading, plain string }
		out := map[string]entry{}
		add := func(surname string, e entry) error {
			if old, ok := out[surname]; ok && old != e {
				if old.reading != "" && e.reading == "" && sameSurname(old.plain, e.plain) {
					return nil
				}
				if e.reading != "" && old.reading == "" && sameSurname(old.plain, e.plain) {
					out[surname] = e
					return nil
				}
				return fmt.Errorf("surname %s read %q and %q", surname, old.plain, e.plain)
			}
			out[surname] = e
			return nil
		}
		for s, r := range readings {
			if err := add(s, entry{r, plainPinyin(r)}); err != nil {
				return meta, nil, err
			}
		}
		for _, d := range dataset {
			if d.Hanzi == "" || d.Pinyin == "" {
				continue
			}
			if _, ok := readings[d.Hanzi]; !ok {
				if err := add(d.Hanzi, entry{plain: plainPinyin(d.Pinyin)}); err != nil {
					return meta, nil, err
				}
			}
		}
		// A traditional form that is a surname of its own (於 beside 于, data/surnames/sources/chinese-surnames.json)
		// keeps its own reading.
		for _, d := range dataset {
			e, ok := out[d.Hanzi]
			if !ok {
				continue
			}
			for _, t := range strings.FieldsFunc(d.Traditional, func(r rune) bool { return r == ',' || r == '/' || r == ' ' || r == '、' }) {
				if _, own := out[t]; !own && len([]rune(t)) == len([]rune(d.Hanzi)) {
					out[t] = e
				}
			}
		}
		var rows []datapack.Row
		for _, s := range slices.Sorted(maps.Keys(out)) {
			rows = append(rows, datapack.Row{From: datapack.OpenFrom, To: datapack.OpenTo, Values: map[string]string{
				"surname": s, "reading": out[s].reading, "plain": out[s].plain,
			}})
		}
		return meta, rows, nil
	},
}
