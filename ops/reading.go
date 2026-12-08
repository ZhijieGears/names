package ops

import (
	"slices"
	"strings"
)

// Reader reads text in Latin letters: the lexical Gear's toPinyin (one reading per character, in its phrase) and
// romanize (kana by modified Hepburn, hangul by the Revised Romanization) (contract/openapi.yaml).
type Reader interface {
	Pinyin(texts []string) ([][]Syllable, error)
	Romanize(texts []string) ([]string, error)
}

// Syllable is one character's reading as toPinyin chooses it in its phrase, and all its readings (lexical v0.2.1
// contract/openapi.yaml, PinyinSyllable).
type Syllable struct {
	Pinyin   string
	Readings []string
}

// Read fills the reading of every name that has one, asking r once for pinyin and once for romanizations.
// (contract/openapi.yaml).
func Read(persons []Person, sn SurnameReadings, r Reader, tones bool) error {
	var pinyin, roman []string
	for _, p := range persons {
		switch p.read {
		case readPinyin:
			for _, s := range p.Surnames {
				if x, ok := sn.Surname(s); !ok || x.Reading == "" {
					pinyin = append(pinyin, s)
				}
			}
			pinyin = append(pinyin, p.Given)
		case readHangul:
			roman = append(roman, p.Family)
			for _, c := range p.Given {
				roman = append(roman, string(c))
			}
		case readKana:
			if allKana(p.Family + p.Given) {
				roman = append(roman, p.Family, p.Given)
			}
		case readNone, readNever:
		}
	}
	var py [][]Syllable
	var ro []string
	var err error
	if len(pinyin) > 0 {
		if py, err = r.Pinyin(pinyin); err != nil {
			return err
		}
	}
	if len(roman) > 0 {
		if ro, err = r.Romanize(roman); err != nil {
			return err
		}
	}
	next := func() []Syllable { v := py[0]; py = py[1:]; return v }
	nextR := func() string { v := ro[0]; ro = ro[1:]; return v }
	for i := range persons {
		p := &persons[i]
		switch p.read {
		case readPinyin:
			var fam []string
			for _, s := range p.Surnames {
				x, ok := sn.Surname(s)
				switch {
				case ok && x.Reading != "":
					fam = append(fam, capitalize(joinSyllables(strings.Fields(x.Reading))))
				case ok:
					fam = append(fam, capitalize(joinSyllables(asSurname(next(), x.Plain))))
				default:
					fam = append(fam, capitalize(joinSyllables(chosen(next()))))
				}
			}
			given := capitalize(joinSyllables(chosen(next())))
			family := strings.Join(fam, "-")
			if !tones {
				family, given = stripMarks(family), stripMarks(given)
			}
			p.Reading = reading(family, given)
		case readHangul:
			family := capitalize(nextR())
			var given strings.Builder
			for range p.Given {
				given.WriteString(nextR())
			}
			p.Reading = reading(family, capitalize(given.String()))
		case readKana:
			if allKana(p.Family + p.Given) {
				p.Reading = reading(capitalize(nextR()), capitalize(nextR()))
			} else {
				p.Problems = append(p.Problems, ProblemNoReading)
			}
		case readNever:
			p.Problems = append(p.Problems, ProblemNoReading)
		case readNone:
		}
	}
	return nil
}

func reading(family, given string) *Reading {
	text := strings.TrimSpace(family + " " + given)
	return &Reading{Text: text, Family: family, Given: given}
}

// joinSyllables writes pinyin syllables as one word, with the syllable-dividing mark ' before a syllable that
// starts with a, o or e (Scheme for the Chinese Phonetic Alphabet (1958), section 5; GB/T 28039-2011 5.1.1:
// Zhào Píng'ān).
func joinSyllables(syllables []string) string {
	var b strings.Builder
	for i, s := range syllables {
		if i > 0 && s != "" && strings.ContainsRune("aāáǎàoōóǒòeēéěè", []rune(s)[0]) {
			b.WriteByte('\'')
		}
		b.WriteString(s)
	}
	return b.String()
}

func chosen(syllables []Syllable) []string {
	out := make([]string, len(syllables))
	for i, s := range syllables {
		out[i] = s.Pinyin
	}
	return out
}

// asSurname picks, among the readings of each character, the ones whose tone-less spelling is the surname's plain
// reading (data/surnames/sources/chinese-surnames.json: Shan for 单, read dān in most words), ü matching u; when
// none spell it, the readings toPinyin chose.
func asSurname(syllables []Syllable, plain string) []string {
	out := make([]string, len(syllables))
	var pick func(i int, rest string) bool
	pick = func(i int, rest string) bool {
		if i == len(syllables) {
			return rest == ""
		}
		for _, r := range slices.Concat([]string{syllables[i].Pinyin}, syllables[i].Readings) {
			p := strings.ReplaceAll(stripMarks(r), "ü", "u")
			if after, ok := strings.CutPrefix(rest, p); ok && pick(i+1, after) {
				out[i] = r
				return true
			}
		}
		return false
	}
	if !pick(0, strings.ReplaceAll(plain, "ü", "u")) {
		return chosen(syllables)
	}
	return out
}
