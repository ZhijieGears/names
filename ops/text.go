// Package ops holds the rules of the operations; the Gear's root package wires them to the contract and data.
// (contract/openapi.yaml).
package ops

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
	"golang.org/x/text/width"
)

// Script is the writing system that decides a name's culture when the request names none (contract/openapi.yaml).
type Script int

const (
	Latin Script = iota
	Han
	Kana
	Hangul
	Cyrillic
	Arabic
)

// ScriptOf reads the script of a name: kana anywhere makes it Japanese (kanji and kana mix), else the first
// letter's script decides (contract/openapi.yaml).
func ScriptOf(s string) Script {
	first := Latin
	seen := false
	for _, r := range s {
		switch {
		case unicode.In(r, unicode.Hiragana, unicode.Katakana):
			return Kana
		case !seen && unicode.Is(unicode.Han, r):
			first, seen = Han, true
		case !seen && unicode.Is(unicode.Hangul, r):
			first, seen = Hangul, true
		case !seen && unicode.Is(unicode.Cyrillic, r):
			first, seen = Cyrillic, true
		case !seen && unicode.Is(unicode.Arabic, r):
			first, seen = Arabic, true
		case !seen && unicode.IsLetter(r):
			seen = true
		}
	}
	return first
}

// clean applies Unicode NFC, folds full-width Latin letters, digits and punctuation to their half-width forms
// (UAX #11) and the enclosed CJK abbreviations to their compatibility forms (㈱ to (株), Unicode block Enclosed
// CJK Letters and Months, U+3200–U+32FF), and collapses whitespace (contract/openapi.yaml).
func clean(s string) string {
	var b strings.Builder
	for _, r := range norm.NFC.String(s) {
		switch {
		case r >= 0xFF01 && r <= 0xFF5E || r == 0x3000:
			b.WriteString(width.Narrow.String(string(r)))
		case r >= 0x3200 && r <= 0x32FF:
			b.WriteString(norm.NFKC.String(string(r)))
		default:
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// Fold is the form two spellings of a legal form are compared in: NFKC, lowercase, without diacritics and
// without anything but letters, digits and &, so that S.L., SL, S. L. and s.l. are one key (contract/openapi.yaml).
func Fold(s string) string {
	var b strings.Builder
	for _, r := range norm.NFKD.String(s) {
		switch {
		case unicode.Is(unicode.Mn, r):
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '&':
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return norm.NFC.String(b.String())
}

// stripMarks removes the tone marks of pinyin and keeps ü (GB/T 28039-2011 5.1.5: tone marks may be left out).
func stripMarks(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(s) {
		if r == 0x0300 || r == 0x0301 || r == 0x0304 || r == 0x030C {
			continue
		}
		b.WriteRune(r)
	}
	return norm.NFC.String(b.String())
}

func capitalize(s string) string {
	for i, r := range s {
		return string(unicode.ToUpper(r)) + s[i+len(string(r)):]
	}
	return s
}

func isUpperWord(w string) bool {
	letters := 0
	for _, r := range w {
		if unicode.IsLetter(r) {
			if !unicode.IsUpper(r) {
				return false
			}
			letters++
		}
	}
	return letters > 1
}

func hasLower(s string) bool {
	for _, r := range s {
		if unicode.IsLower(r) {
			return true
		}
	}
	return false
}
