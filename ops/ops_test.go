package ops

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

func TestEnumsMatchContract(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "contract", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Components struct {
			Schemas map[string]struct {
				Enum []string `yaml:"x-extensible-enum"`
			}
		}
	}
	if err := yaml.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	for name, values := range Enums() {
		if got := doc.Components.Schemas[name].Enum; !slices.Equal(got, values) {
			t.Errorf("%s: contract %v, code %v", name, got, values)
		}
	}
}

type fakeSurnames map[string]Surname

func (f fakeSurnames) Surname(s string) (Surname, bool) { r, ok := f[s]; return r, ok }

type fakeForms map[string][]FormRow

func (f fakeForms) Find(key string) ([]FormRow, error) { return f[key], nil }

var forms = fakeForms{
	"有限合伙": {{Category: "limited_partnership", Country: "CN", Abbreviation: "有限合伙", Name: "有限合伙企业"}},
	"有限公司": {{Category: "limited_liability", Country: "CN", Abbreviation: "有限公司", Name: "有限责任公司"}},
	"有":    {{Category: "limited_liability", Country: "JP", Abbreviation: "有限会社", Name: "有限会社"}},
}

func TestEdgeCases(t *testing.T) {
	for _, c := range []struct {
		value, lang string
		want        Person
	}{
		{"", "", Person{Language: "und", Problems: []string{ProblemEmpty}}},
		{" · ", "zh", Person{Language: "zh", Problems: []string{ProblemEmpty}}},
		{"Mary", "", Person{Language: "und", Given: "Mary"}},
		{"Ｊｏｈｎ　Ｓｍｉｔｈ", "", Person{Language: "und", Given: "John", Family: "Smith", Surnames: []string{"Smith"}}},
		{"阿依古丽·买买提", "ug", Person{Language: "ug", Given: "阿依古丽", Patronymic: "买买提", read: readNever}},
		{"扎西多吉", "bo", Person{Language: "bo", Given: "扎西多吉", read: readNever}},
		{"张", "", Person{Language: "zh", FamilyLast: true, Given: "张", Problems: []string{ProblemNoSplit}, read: readPinyin}},
		{"Анна Ивановна", "", Person{Language: "ru", Given: "Анна", Patronymic: "Ивановна"}},
		{"Hồ Chí Minh", "vi", Person{Language: "vi", FamilyLast: true, Given: "Minh", Middle: "Chí", Family: "Hồ", Surnames: []string{"Hồ"}}},
	} {
		got := ParsePerson(c.value, c.lang, fakeSurnames{})
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q (%s):\n got  %+v\n want %+v", c.value, c.lang, got, c.want)
		}
	}
}

func TestCompanyEdgeCases(t *testing.T) {
	for _, c := range []struct {
		value     string
		base, txt string
	}{
		{"北京某某投资中心（有限合伙）", "北京某某投资中心", "有限合伙"},
		{"某某有", "某某有", ""},
		{"広告㈲", "広告", "有"},
		{"有限公司", "有限公司", ""},
		{"  ", "", ""},
	} {
		got, err := ParseCompany(c.value, "", forms)
		if err != nil {
			t.Fatal(err)
		}
		txt := ""
		if got.Form != nil {
			txt = got.Form.Text
		}
		if got.BaseName != c.base || txt != c.txt {
			t.Errorf("%q: base %q form %q, want %q %q", c.value, got.BaseName, txt, c.base, c.txt)
		}
	}
}

func TestJoinSyllables(t *testing.T) {
	// Scheme for the Chinese Phonetic Alphabet (1958) section 5: pí'ǎo; no mark before a consonant.
	for in, want := range map[string]string{"pí ǎo": "pí'ǎo", "xī ān": "xī'ān", "zhōng guó": "zhōngguó", "ōu yáng": "ōuyáng"} {
		if got := joinSyllables(strings.Fields(in)); got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
	}
}

func TestAsSurname(t *testing.T) {
	// 单 reads dān in words and shàn as a surname (data/surnames/sources/chinese-surnames.json: Shan).
	got := asSurname([]Syllable{{Pinyin: "dān", Readings: []string{"dān", "chán", "shàn"}}}, "shan")
	if !slices.Equal(got, []string{"shàn"}) {
		t.Errorf("单: %v", got)
	}
	got = asSurname([]Syllable{{Pinyin: "wèi", Readings: []string{"wèi", "yù"}}, {Pinyin: "chí", Readings: []string{"chí"}}}, "yuchi")
	if !slices.Equal(got, []string{"yù", "chí"}) {
		t.Errorf("尉迟: %v", got)
	}
	got = asSurname([]Syllable{{Pinyin: "lǚ", Readings: []string{"lǚ"}}}, "lu")
	if !slices.Equal(got, []string{"lǚ"}) {
		t.Errorf("吕 with u for ü: %v", got)
	}
	got = asSurname([]Syllable{{Pinyin: "zhāng", Readings: []string{"zhāng"}}}, "chang")
	if !slices.Equal(got, []string{"zhāng"}) {
		t.Errorf("no reading spells it: %v", got)
	}
}
