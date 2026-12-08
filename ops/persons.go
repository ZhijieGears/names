package ops

import (
	"slices"
	"strings"
)

// Person is one name split by the naming custom of its culture (contract/openapi.yaml, PersonName).
type Person struct {
	Language   string
	FamilyLast bool
	Titles     []string
	Given      string
	Middle     string
	Family     string
	Surnames   []string
	Particle   string
	Patronymic string
	Kunya      string
	Suffixes   []string
	Problems   []string
	Reading    *Reading
	read       readKind
}

// Reading is the name in Latin letters, family name first (contract/openapi.yaml).
type Reading struct{ Text, Family, Given string }

type readKind int

const (
	readNone readKind = iota
	readPinyin
	readHangul
	readKana
	readNever
)

// Surname is a Chinese surname of the surnames data package: its reading as a surname with tone marks, syllables
// split by spaces (单 shàn, 尉迟 yù chí), empty when the package has it only without tones; plain is the reading
// without tones and spaces (shan, yuchi) (data/surnames/sources/sources.json).
type Surname struct{ Reading, Plain string }

// SurnameReadings finds a surname of the surnames data package (contract/openapi.yaml).
type SurnameReadings interface {
	Surname(text string) (Surname, bool)
}

// ParsePerson splits one name. language is the request's BCP 47 tag, empty when it gave none (contract/openapi.yaml).
func ParsePerson(value, language string, sn SurnameReadings) Person {
	s := clean(value)
	lang := primary(language)
	script := ScriptOf(s)
	if lang == "" {
		lang = map[Script]string{Han: "zh", Kana: "ja", Hangul: "ko", Cyrillic: "ru", Arabic: "ar", Latin: "und"}[script]
	}
	p := Person{Language: lang}
	if strings.TrimFunc(s, func(r rune) bool { return !isNameRune(r) }) == "" {
		p.Problems = append(p.Problems, ProblemEmpty)
		return p
	}
	switch {
	case script == Han && (lang == "zh" || lang == "ug" || lang == "yue" || lang == "wuu" || hanWithoutFamily(lang)):
		parseHan(&p, s, sn)
	case script == Hangul:
		parseKorean(&p, s)
	case script == Kana || script == Han && lang == "ja":
		parseJapanese(&p, s)
	default:
		parseWords(&p, s)
	}
	return p
}

// primary is the primary language subtag of a BCP 47 tag (RFC 5646 section 2.2.1), lowercased.
func primary(tag string) string {
	p, _, _ := strings.Cut(strings.ReplaceAll(strings.TrimSpace(tag), "_", "-"), "-")
	return strings.ToLower(p)
}

func isNameRune(r rune) bool {
	return !strings.ContainsRune(" ,.;:-'’·・•‧．()[]\"", r)
}

// parseWords splits a name written in words: Latin, Cyrillic and Arabic script, and Han or kana names written
// in Latin letters (contract/openapi.yaml).
func parseWords(p *Person, s string) {
	segments := strings.Split(s, ",")
	head := strings.Fields(segments[0])
	var rest [][]string
	for _, seg := range segments[1:] {
		if w := strings.Fields(seg); len(w) > 0 {
			rest = append(rest, w)
		}
	}
	for len(rest) > 0 && allSuffixes(rest[len(rest)-1]) {
		p.Suffixes = append(slices.Clone(rest[len(rest)-1]), p.Suffixes...)
		rest = rest[:len(rest)-1]
	}
	var given []string
	inverted := false
	if len(rest) > 0 {
		given = slices.Concat(rest...)
		inverted = true
	}
	head, p.Titles = takeTitles(head, p.Language)
	if inverted {
		given, titles := takeTitles(given, p.Language)
		p.Titles = append(p.Titles, titles...)
		given, sfx := takeSuffixes(given, p.Language)
		p.Suffixes = append(sfx, p.Suffixes...)
		p.FamilyLast = true
		switch p.Language {
		case "es", "pt", "gl", "ca":
			iberianSurnames(p, head, 0)
			p.Given = strings.Join(given, " ")
		default:
			setFamily(p, head)
			splitGiven(p, given)
		}
		return
	}
	head, sfx := takeSuffixes(head, p.Language)
	p.Suffixes = append(sfx, p.Suffixes...)
	if len(head) == 0 {
		p.Problems = append(p.Problems, ProblemEmpty)
		return
	}
	switch p.Language {
	case "zh", "yue", "wuu", "ko", "vi":
		parseFamilyFirst(p, head)
	case "hu":
		p.FamilyLast = true
		setFamily(p, head[:1])
		p.Given = strings.Join(head[1:], " ")
	case "ja":
		parseFamilyFirstJapanese(p, head)
	case "ru", "uk", "be":
		parseEastSlavic(p, head)
	case "is":
		parseIcelandic(p, head)
	case "ar":
		parseArabic(p, head)
	case "es", "pt", "gl", "ca":
		parseIberian(p, head)
	default:
		parseWestern(p, head)
	}
}

// parseWestern reads given names first and the family name last, with its particles; a family name in capitals
// marks itself wherever it stands (contract/openapi.yaml).
func parseWestern(p *Person, w []string) {
	if caps, ok := capitalFamily(w); ok {
		p.FamilyLast = caps[0] == 0
		setFamily(p, w[caps[0]:caps[1]])
		splitGiven(p, slices.Concat(w[:caps[0]], w[caps[1]:]))
		return
	}
	if len(w) == 1 {
		p.Given = w[0]
		return
	}
	start := unitStart(w, len(w)-1)
	setFamily(p, w[start:])
	splitGiven(p, w[:start])
}

// capitalFamily finds the one run of words written in capitals in a name that also has words in mixed case
// (DUPONT Jean, Jean DUPONT), the family name in many forms and passports (contract/openapi.yaml).
func capitalFamily(w []string) ([2]int, bool) {
	from, to := -1, -1
	for i, x := range w {
		if isUpperWord(x) {
			if from < 0 {
				from = i
			} else if to != i {
				return [2]int{}, false
			}
			to = i + 1
		}
	}
	if from < 0 || from > 0 && to < len(w) || to-from == len(w) {
		return [2]int{}, false
	}
	for _, x := range slices.Concat(w[:from], w[to:]) {
		if !hasLower(x) {
			return [2]int{}, false
		}
	}
	return [2]int{from, to}, true
}

// unitStart is where the surname ending at word i starts: the particles before it belong to it, but never the
// first word of the name (contract/openapi.yaml).
func unitStart(w []string, i int) int {
	for i > 1 && isParticle(w[i-1]) {
		i--
	}
	return i
}

func splitGiven(p *Person, given []string) {
	if len(given) == 0 {
		return
	}
	p.Given = given[0]
	p.Middle = strings.Join(given[1:], " ")
}

func setFamily(p *Person, words []string) {
	p.Family = strings.Join(words, " ")
	var particles []string
	for _, x := range words[:len(words)-1] {
		if !isParticle(x) {
			break
		}
		particles = append(particles, x)
	}
	p.Particle = strings.Join(particles, " ")
	p.Surnames = []string{p.Family}
}

// parseIberian reads the two surnames of Spanish and Portuguese names (Ley 20/2011 article 49: a Spanish national
// has the first surname of each parent).
func parseIberian(p *Person, w []string) {
	if caps, ok := capitalFamily(w); ok {
		p.FamilyLast = caps[0] == 0
		iberianSurnames(p, w[caps[0]:caps[1]], 0)
		p.Given = strings.Join(slices.Concat(w[:caps[0]], w[caps[1]:]), " ")
		return
	}
	if len(w) == 1 {
		p.Given = w[0]
		return
	}
	start := iberianSurnames(p, w, 1)
	p.Given = strings.Join(w[:start], " ")
	if len(w) == 3 && p.Particle == "" && len(p.Surnames) == 2 && !strings.Contains(p.Family, " y ") && !strings.Contains(p.Family, " e ") {
		p.Problems = append(p.Problems, ProblemAmbiguousSplit)
	}
}

// iberianSurnames takes up to two surnames from the end of w, keeping keep words for the given name, and gives
// where they start (contract/openapi.yaml).
func iberianSurnames(p *Person, w []string, keep int) int {
	last := unitStart(w, len(w)-1)
	start := last
	surnames := []string{strings.Join(w[last:], " ")}
	i := last - 1
	if i >= keep+1 && (strings.EqualFold(w[i], "y") || strings.EqualFold(w[i], "e") || strings.EqualFold(w[i], "i")) {
		i--
	}
	if i >= keep {
		s := unitStart(w, i)
		if s < keep {
			s = keep
		}
		surnames = append([]string{strings.Join(w[s:i+1], " ")}, surnames...)
		start = s
	}
	p.Family = strings.Join(w[start:], " ")
	p.Surnames = surnames
	var particles []string
	for _, x := range w[start : len(w)-1] {
		if !isParticle(x) {
			break
		}
		particles = append(particles, x)
	}
	p.Particle = strings.Join(particles, " ")
	return start
}

// parseFamilyFirst reads names written family name first in Latin letters (zh, ko, vi): vi takes the last word as
// the given name and the words between as the middle name (tên đệm) (contract/openapi.yaml).
func parseFamilyFirst(p *Person, w []string) {
	p.FamilyLast = true
	if len(w) == 1 {
		p.Given = w[0]
		return
	}
	setFamily(p, w[:1])
	if p.Language == "vi" {
		p.Given = w[len(w)-1]
		p.Middle = strings.Join(w[1:len(w)-1], " ")
		return
	}
	p.Given = strings.Join(w[1:], " ")
}

func parseFamilyFirstJapanese(p *Person, w []string) {
	if len(w) == 1 {
		p.Given = w[0]
		p.Problems = append(p.Problems, ProblemNoSplit)
		return
	}
	parseFamilyFirst(p, w)
}

// eastSlavicPatronymic tells whether a word ends as an East Slavic patronymic, in Cyrillic or in Latin letters.
// (contract/openapi.yaml).
func eastSlavicPatronymic(w string) bool {
	l := strings.ToLower(w)
	if len([]rune(l)) < 5 {
		return false
	}
	for _, end := range []string{"ович", "евич", "ьич", "ич", "овна", "евна", "ична", "івна", "ївна", "ovich", "evich", "ovych", "ovna", "evna", "ichna", "ivna", "yich", "ich"} {
		if strings.HasSuffix(l, end) {
			return true
		}
	}
	return false
}

func parseEastSlavic(p *Person, w []string) {
	switch {
	case len(w) == 3 && eastSlavicPatronymic(w[1]):
		p.Given, p.Patronymic = w[0], w[1]
		setFamily(p, w[2:])
	case len(w) == 3 && eastSlavicPatronymic(w[2]):
		p.FamilyLast = true
		setFamily(p, w[:1])
		p.Given, p.Patronymic = w[1], w[2]
	case len(w) == 2 && eastSlavicPatronymic(w[1]):
		p.Given, p.Patronymic = w[0], w[1]
	default:
		parseWestern(p, w)
	}
}

func parseIcelandic(p *Person, w []string) {
	last := strings.ToLower(w[len(w)-1])
	if len(w) > 1 && (strings.HasSuffix(last, "son") || strings.HasSuffix(last, "dóttir") || strings.HasSuffix(last, "dottir") || strings.HasSuffix(last, "bur")) {
		p.Patronymic = w[len(w)-1]
		splitGiven(p, w[:len(w)-1])
		return
	}
	parseWestern(p, w)
}

func parseArabic(p *Person, w []string) {
	i := 0
	if len(w) > 2 && isOneOf(w[0], kunyaWords) {
		p.Kunya = w[0] + " " + w[1]
		i = 2
	}
	g := i + 1
	if g < len(w) && isOneOf(w[i], abdWords) {
		g++
	}
	p.Given = strings.Join(w[i:min(g, len(w))], " ")
	rest := w[min(g, len(w)):]
	if len(rest) == 0 {
		return
	}
	fam := len(rest)
	switch last := rest[len(rest)-1]; {
	case len(rest) >= 2 && isOneOf(rest[len(rest)-2], []string{"al", "āl", "آل"}):
		fam = len(rest) - 2
	case hasArticle(last):
		fam = len(rest) - 1
	case !slices.ContainsFunc(rest, func(x string) bool { return isOneOf(x, nasabWords) }):
		fam = len(rest) - 1
	}
	if fam < len(rest) {
		p.Family = strings.Join(rest[fam:], " ")
		p.Surnames = []string{p.Family}
	}
	p.Patronymic = strings.Join(rest[:fam], " ")
}

func hasArticle(w string) bool {
	l := strings.ToLower(w)
	return strings.HasPrefix(l, "al-") || strings.HasPrefix(l, "el-") || strings.HasPrefix(l, "ad-") || strings.HasPrefix(l, "as-") ||
		strings.HasPrefix(l, "an-") || strings.HasPrefix(l, "ar-") || strings.HasPrefix(l, "at-") || strings.HasPrefix(l, "az-") ||
		strings.HasPrefix(w, "ال")
}

func isOneOf(w string, list []string) bool {
	return slices.Contains(list, strings.ToLower(w))
}

// kunyaWords open a kunya, abdWords a theophoric given name of two words, nasabWords a link of the nasab
// (Wikipedia, Arabic name: https://en.wikipedia.org/wiki/Arabic_name).
var (
	kunyaWords = []string{"abu", "abū", "abou", "umm", "um", "أبو", "ابو", "أم", "ام"}
	abdWords   = []string{"abd", "ʿabd", "abdul", "abdel", "abdal", "abdur", "abdu", "عبد"}
	nasabWords = []string{"ibn", "bin", "bint", "ben", "ابن", "بن", "بنت"}
)
