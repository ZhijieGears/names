package ops

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
)

// FormRow is one legal form of the legalforms data package (contract/openapi.yaml, FormMatch): its category, the country it
// belongs to (empty for a form used in many countries), its abbreviation and its name in the local language
// (empty when the source gives none).
type FormRow struct{ Category, Country, Abbreviation, Name string }

// LegalForms finds the forms whose folded spelling (Fold) is key (contract/openapi.yaml).
type LegalForms interface {
	Find(key string) ([]FormRow, error)
}

// Form is the legal form found in a name (contract/openapi.yaml).
type Form struct {
	Text   string
	Prefix bool
	Forms  []FormRow
}

// Company is one company name read (contract/openapi.yaml, CompanyName).
type Company struct {
	BaseName  string
	Form      *Form
	Branch    string
	Region    *Region
	TradeName string
	Industry  string
	Group     string
	Problems  []string
	cn        *cnName
}

// prefixCountries write the legal form before the name as well: JP 株式会社ソニー, KR 주식회사 카카오 (상법 article 19
// leaves the place open), ID PT, VN Công ty TNHH, TH บริษัท, RU and its neighbours ООО Ромашка (tradename v0.1.3
// src/tradename/legal.py reads these at the start).
var prefixCountries = []string{"BY", "ID", "JP", "KR", "KZ", "RU", "TH", "UA", "VN"}

// ParseCompany reads one company name; country is the request's (ISO 3166-1 alpha-2), empty when it gave none.
// A Chinese name keeps its region to be read by the address Gear (CompanyRegionTexts, FinishCompanies).
func ParseCompany(value, country string, lf LegalForms) (Company, error) {
	s := clean(value)
	var c Company
	if strings.TrimFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) == "" {
		c.Problems = []string{ProblemEmpty}
		return c, nil
	}
	han := ScriptOf(s) == Han
	if han && (country == "" || country == "CN") {
		if w, ok := branchWord(s); ok {
			pre := strings.TrimSuffix(s, w)
			at, ok, err := cnFormEnd(pre, lf)
			if err != nil {
				return c, err
			}
			if ok {
				c.Branch = pre[at:] + w
				s = pre[:at]
			} else {
				c.Branch = w
				s = pre
			}
		}
	}
	base, form, err := findForm(s, country, lf)
	if err != nil {
		return c, err
	}
	c.Form = form
	c.BaseName = base
	if form == nil {
		c.Problems = append(c.Problems, ProblemNoLegalForm)
	}
	cn := country == "CN" || country == "" && han && (form == nil || slices.ContainsFunc(form.Forms, func(m FormRow) bool { return m.Country == "CN" }))
	if cn && han {
		c.cn = newCNName(base)
	}
	return c, nil
}

// branchWords end the name of a branch (企业名称登记管理规定实施办法 (2023) article 13: the enterprise's name
// followed by 分公司, 分厂, 分店; banks name theirs 分行 and 支行).
var branchWords = []string{"分公司", "分行", "支行", "分店", "分厂"}

func branchWord(s string) (string, bool) {
	for _, w := range branchWords {
		if strings.HasSuffix(s, w) && len([]rune(s)) > len([]rune(w))+2 {
			return w, true
		}
	}
	return "", false
}

// cnFormEnd finds where the last Chinese legal form in s ends, so that what follows it is the branch's region.
// (contract/openapi.yaml).
func cnFormEnd(s string, lf LegalForms) (int, bool, error) {
	idx := runeStarts(s)
	for e := len(idx) - 1; e >= 2; e-- {
		end := idx[e]
		for n := 2; n <= 8 && e-n >= 1; n++ {
			rows, err := lf.Find(Fold(s[idx[e-n]:end]))
			if err != nil {
				return 0, false, err
			}
			if slices.ContainsFunc(rows, func(r FormRow) bool { return r.Country == "CN" }) {
				return end, true, nil
			}
		}
	}
	return 0, false, nil
}

func runeStarts(s string) []int {
	var out []int
	for i := range s {
		out = append(out, i)
	}
	return append(out, len(s))
}

func isCJK(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul)
}

// findForm finds the legal form at the end of s, or at its start for the prefixCountries, and gives the name
// without it (contract/openapi.yaml).
func findForm(s, country string, lf LegalForms) (string, *Form, error) {
	starts := suffixStarts(s)
	for _, at := range starts {
		text := strings.TrimRight(s[at:], " ")
		inner := text
		if strings.HasPrefix(text, "(") && strings.HasSuffix(text, ")") {
			inner = text[1 : len(text)-1]
		}
		base := strings.TrimRight(s[:at], " ,(")
		if base == "" || !okKey(inner, text) {
			continue
		}
		rows, err := lf.Find(Fold(inner))
		if err != nil {
			return "", nil, err
		}
		if len(rows) > 0 {
			return base, &Form{Text: inner, Forms: matches(rows, country)}, nil
		}
	}
	for _, at := range prefixEnds(s) {
		text := strings.TrimSpace(s[:at])
		base := strings.TrimLeft(s[at:], " ,)")
		if base == "" || !okKey(text, text) {
			continue
		}
		inner := strings.TrimSuffix(strings.TrimPrefix(text, "("), ")")
		rows, err := lf.Find(Fold(inner))
		if err != nil {
			return "", nil, err
		}
		if slices.ContainsFunc(rows, func(r FormRow) bool { return slices.Contains(prefixCountries, r.Country) }) {
			return base, &Form{Text: inner, Prefix: true, Forms: matches(rows, country)}, nil
		}
	}
	return s, nil, nil
}

// okKey keeps a one-character form in Chinese, Japanese or Korean (株, 有, 合 of the code list's abbreviations)
// to a bracketed form ((株), ㈱): bare, it is the last character of too many names (contract/openapi.yaml).
func okKey(inner, text string) bool {
	r := []rune(inner)
	return len(r) > 1 || !isCJK(r[0]) || text != inner
}

// suffixStarts are where a legal form at the end of s may start, the longest first: after a space, comma or
// opening bracket, and at every character of a trailing run of CJK characters and brackets, within the last 40
// characters; a start right after an opening bracket moves to the bracket, so that a bracketed form is read whole.
// (contract/openapi.yaml).
func suffixStarts(s string) []int {
	rs := []rune(s)
	idx := runeStarts(s)
	cjk := len(rs)
	for cjk > 0 && (isCJK(rs[cjk-1]) || rs[cjk-1] == '(' || rs[cjk-1] == ')') {
		cjk--
	}
	var out []int
	for i := max(1, len(rs)-40); i < len(rs); i++ {
		switch {
		case rs[i-1] == '(':
			out = append(out, idx[i-1])
		case i >= cjk && rs[i] != ')', strings.ContainsRune(" ,", rs[i-1]) && !strings.ContainsRune(" ,", rs[i]):
			out = append(out, idx[i])
		}
	}
	return slices.Compact(out)
}

// prefixEnds are where a legal form at the start of s may end, the longest first (contract/openapi.yaml).
func prefixEnds(s string) []int {
	var out []int
	rs := []rune(s)
	idx := runeStarts(s)
	words := 0
	for i := 1; i < len(rs) && words < 6 && i < 24; i++ {
		switch {
		case isCJK(rs[i-1]) || rs[i-1] == ')':
			out = append(out, idx[i])
		case rs[i] == ' ' || rs[i] == ',':
			words++
			out = append(out, idx[i])
		}
	}
	slices.Reverse(out)
	return slices.Compact(out)
}

// matches lists the forms of the rows once each: the request's country's only, when it has any, else all of them,
// generic forms (no country) last (contract/openapi.yaml).
func matches(rows []FormRow, country string) []FormRow {
	if slices.ContainsFunc(rows, func(r FormRow) bool { return r.Country == country && country != "" }) {
		rows = slices.DeleteFunc(slices.Clone(rows), func(r FormRow) bool { return r.Country != country })
	}
	out := slices.Clone(rows)
	slices.SortFunc(out, func(a, b FormRow) int {
		return cmp.Or(compareBool(a.Country == "", b.Country == ""), cmp.Compare(a.Country, b.Country), cmp.Compare(a.Category, b.Category), cmp.Compare(a.Abbreviation, b.Abbreviation))
	})
	return slices.Compact(out)
}

func compareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	}
	return -1
}
