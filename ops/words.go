package ops

import (
	"slices"
	"strings"
)

// titles are honorifics written before a name, compared folded (Fold: Dr. and dr are one); a title needs a word
// after it. The forms are the usual abbreviations of the languages (Wikipedia, English honorifics
// https://en.wikipedia.org/wiki/English_honorifics; Spanish Don and Doña, D. and D.ª
// https://www.rae.es/dpd/don; German Herr, Frau; French M., Mme, Mlle; Dutch dhr., mevr.; Italian sig., dott.).
var titles = []string{
	"dame", "dhr", "dr", "dra", "fr", "lady", "lord", "miss", "mr", "mrs", "ms", "mx", "prof", "rev", "sir",
}

// titlesOf gives the titles of one language, kept apart because they are also words of other languages' names
// (M is an initial in English, D a given name's initial) (contract/openapi.yaml).
func titlesOf(lang string) []string {
	switch lang {
	case "es", "gl", "ca":
		return []string{"d", "da", "dna", "don", "dona", "doña", "dña", "ing", "lic", "sr", "sra", "srta"}
	case "pt":
		return []string{"d", "dona", "eng", "sr", "sra", "srta"}
	case "de":
		return []string{"frau", "herr", "ing", "dipling", "mag"}
	case "fr":
		return []string{"m", "me", "mlle", "mme"}
	case "nl":
		return []string{"dhr", "drs", "ir", "mevr", "mr"}
	case "it":
		return []string{"avv", "dott", "dottssa", "ing", "sig", "sigra", "sigrina"}
	case "ru", "uk", "be":
		return []string{"г", "гн", "гжа"}
	}
	return nil
}

// takeTitles takes the titles off the front of a name, leaving at least one word (contract/openapi.yaml).
func takeTitles(w []string, lang string) (rest, taken []string) {
	for len(w) > 1 {
		f := Fold(w[0])
		if !slices.Contains(titles, f) && !slices.Contains(titlesOf(lang), f) {
			break
		}
		taken = append(taken, w[0])
		w = w[1:]
	}
	return w, taken
}

// suffixes are generational suffixes and post-nominal letters written after a name (Wikipedia, Suffix (name)
// https://en.wikipedia.org/wiki/Suffix_(name); Post-nominal letters https://en.wikipedia.org/wiki/Post-nominal_letters).
var suffixes = []string{
	"cbe", "dds", "esq", "ii", "iii", "iv", "jr", "jnr", "kbe", "mba", "md", "mbe", "obe", "phd", "snr", "sr",
}

func isSuffix(w string) bool { return slices.Contains(suffixes, Fold(w)) }

func allSuffixes(w []string) bool {
	return len(w) > 0 && !slices.ContainsFunc(w, func(x string) bool { return !isSuffix(x) })
}

// takeSuffixes takes the suffixes off the end of a name, leaving at least two words; Sr. stays a title in the
// languages where it comes first (es, pt) (contract/openapi.yaml).
func takeSuffixes(w []string, lang string) (rest, taken []string) {
	for len(w) > 2 && isSuffix(w[len(w)-1]) {
		taken = append([]string{w[len(w)-1]}, taken...)
		w = w[:len(w)-1]
	}
	return w, taken
}

// particles are the lowercase words that belong to the family name after them (Wikipedia, Nobiliary particle
// https://en.wikipedia.org/wiki/Nobiliary_particle; Tussenvoegsel https://en.wikipedia.org/wiki/Tussenvoegsel;
// Spanish naming customs https://en.wikipedia.org/wiki/Spanish_naming_customs).
var particles = []string{
	"af", "al", "av", "d'", "da", "dal", "dalla", "das", "de", "dei", "degli", "del", "della", "delle", "den", "der",
	"des", "di", "do", "dos", "du", "het", "la", "las", "le", "lo", "los", "op", "san", "st", "ten", "ter", "van",
	"vande", "vom", "von", "zu", "zum", "zur", "'t",
}

func isParticle(w string) bool { return slices.Contains(particles, strings.ToLower(w)) }

// hanTitles follow a Han name (王先生, 李女士); they are taken off when a name is left (contract/openapi.yaml).
var hanTitles = []string{"先生", "女士", "小姐", "太太", "夫人", "博士", "教授", "老师", "同志", "様", "さん", "殿", "님", "씨"}

func takeHanTitle(s string) (string, string) {
	for _, t := range hanTitles {
		if rest, ok := strings.CutSuffix(s, t); ok && strings.TrimSpace(rest) != "" {
			return strings.TrimSpace(rest), t
		}
	}
	return s, ""
}
