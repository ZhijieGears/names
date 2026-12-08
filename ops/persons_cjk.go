package ops

import (
	"strings"
	"unicode"
)

// middleDots are the 间隔号 of GB/T 15834-2011 4.15 (U+00B7) and the look-alikes typed for it.
const middleDots = "·・•‧．∙⋅"

// hanWithoutFamily tells the cultures written in Han script whose names have no family name (Tibetan, Mongolian,
// Yi names in Chinese characters; GB/T 28039-2011 4.1: minority names follow their own language).
func hanWithoutFamily(lang string) bool {
	switch lang {
	case "bo", "mn", "ii", "za", "dz":
		return true
	}
	return false
}

func parseHan(p *Person, s string, sn SurnameReadings) {
	p.FamilyLast = true
	s, title := takeHanTitle(s)
	if title != "" {
		p.Titles = []string{title}
	}
	if strings.ContainsAny(s, middleDots) {
		parts := strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune(middleDots, r) || unicode.IsSpace(r) })
		p.FamilyLast = false
		p.read = readNever
		switch {
		case len(parts) == 1:
			p.Given = parts[0]
		case p.Language == "ug":
			p.Given, p.Patronymic = parts[0], strings.Join(parts[1:], "·")
		default:
			p.Given = parts[0]
			p.Middle = strings.Join(parts[1:len(parts)-1], "·")
			p.Family = parts[len(parts)-1]
			p.Surnames = []string{p.Family}
		}
		return
	}
	if hanWithoutFamily(p.Language) {
		p.Given = strings.ReplaceAll(s, " ", "")
		p.FamilyLast = false
		p.read = readNever
		return
	}
	p.read = readPinyin
	if family, given, ok := strings.Cut(s, " "); ok {
		p.Family = family
		p.Given = strings.ReplaceAll(given, " ", "")
		p.Surnames = splitSurnames(family, sn)
		return
	}
	r := []rune(s)
	switch {
	case len(r) == 1 && title != "":
		p.Family = s
		p.Surnames = []string{s}
		return
	case len(r) == 1:
		p.Given = s
		p.Problems = append(p.Problems, ProblemNoSplit)
		return
	case len(r) >= 3 && compound(string(r[:2]), sn):
		p.Family = string(r[:2])
		p.Surnames = []string{p.Family}
	case len(r) == 4 && surname(string(r[:1]), sn) && surname(string(r[1:2]), sn):
		p.Family = string(r[:2])
		p.Surnames = []string{string(r[:1]), string(r[1:2])}
		p.Problems = append(p.Problems, ProblemAmbiguousSplit)
	default:
		p.Family = string(r[:1])
		p.Surnames = []string{p.Family}
	}
	p.Given = string(r[len([]rune(p.Family)):])
}

func surname(s string, sn SurnameReadings) bool {
	_, ok := sn.Surname(s)
	return ok
}

func compound(s string, sn SurnameReadings) bool {
	return len([]rune(s)) == 2 && surname(s, sn)
}

// splitSurnames reads a family name given apart (by a space) as one surname, or as the surnames of a double
// surname (双姓, GB/T 28039-2011 3.3: 郑李, 欧阳陈, 周东方), compound surnames first.
func splitSurnames(family string, sn SurnameReadings) []string {
	r := []rune(family)
	if len(r) <= 1 || surname(family, sn) {
		return []string{family}
	}
	var out []string
	for i := 0; i < len(r); {
		n := 1
		if i+2 <= len(r) && compound(string(r[i:i+2]), sn) {
			n = 2
		}
		out = append(out, string(r[i:i+n]))
		i += n
	}
	for _, s := range out {
		if !surname(s, sn) {
			return []string{family}
		}
	}
	return out
}

// koreanCompound are the Korean surnames of two syllables (Wikipedia, List of Korean surnames
// https://en.wikipedia.org/wiki/List_of_Korean_surnames).
var koreanCompound = []string{"남궁", "황보", "제갈", "선우", "독고", "사공", "서문", "동방", "어금", "망절", "소봉"}

func parseKorean(p *Person, s string) {
	p.FamilyLast = true
	s, title := takeHanTitle(s)
	if title != "" {
		p.Titles = []string{title}
	}
	p.read = readHangul
	if family, given, ok := strings.Cut(s, " "); ok {
		p.Family, p.Given = family, strings.ReplaceAll(given, " ", "")
		p.Surnames = []string{family}
		return
	}
	r := []rune(s)
	n := 1
	if len(r) >= 3 {
		for _, c := range koreanCompound {
			if string(r[:2]) == c {
				n = 2
			}
		}
	}
	if len(r) == 1 {
		p.Given = s
		p.Problems = append(p.Problems, ProblemNoSplit)
		return
	}
	p.Family, p.Given = string(r[:n]), string(r[n:])
	p.Surnames = []string{p.Family}
}

func parseJapanese(p *Person, s string) {
	p.FamilyLast = true
	s, title := takeHanTitle(s)
	if title != "" {
		p.Titles = []string{title}
	}
	p.read = readKana
	if family, given, ok := strings.Cut(s, " "); ok {
		p.Family, p.Given = family, strings.ReplaceAll(given, " ", "")
		p.Surnames = []string{family}
		return
	}
	p.Given = s
	p.Problems = append(p.Problems, ProblemNoSplit)
}

func allKana(s string) bool {
	for _, r := range s {
		if !unicode.In(r, unicode.Hiragana, unicode.Katakana) && r != 'ー' {
			return false
		}
	}
	return s != ""
}
