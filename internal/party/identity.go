package party

import (
	"strings"
	"unicode"
)

// Annotations the owner can put on workloads (or on the namespace, when the
// namespace is the character) to override what is derived automatically.
const (
	AnnotationDisplayName = "druzyna/display-name"
	AnnotationColor       = "druzyna/color"
)

// portraitPalette lists the eight portrait colors from DESIGN.md in the
// same order as --color-portrait-1..8 in web/src/styles/tokens.css.
var portraitPalette = []string{
	"7cc4ff", "ff7a6e", "6cf0a4", "ffc25c", "c9a6ff", "8fe3e0", "ffa8d8", "9aa6ff",
}

// firstAnnotation returns the first non-empty value of key across sources.
func firstAnnotation(key string, sources []map[string]string) string {
	for _, s := range sources {
		if v := strings.TrimSpace(s[key]); v != "" {
			return v
		}
	}
	return ""
}

// DisplayName returns the druzyna/display-name annotation, or the key.
func DisplayName(key string, sources ...map[string]string) string {
	if v := firstAnnotation(AnnotationDisplayName, sources); v != "" {
		return v
	}
	return key
}

// ColorIndex returns the palette index named by the druzyna/color
// annotation ("#FF7A6E", "ff7a6e", any case), or nil when the annotation is
// missing or names a color outside the palette.
func ColorIndex(sources ...map[string]string) *int {
	v := strings.ToLower(strings.TrimPrefix(firstAnnotation(AnnotationColor, sources), "#"))
	for i, c := range portraitPalette {
		if v == c {
			return &i
		}
	}
	return nil
}

// Initials returns two upper-case letters for a portrait.
//
// It collects the start of every word and every capital that follows a
// lower-case letter ("MyMind" -> M, M; "AdGuard Home" -> A, G, H) and takes
// the first two. A single short word falls back to its first two letters
// ("mymind" -> "MY").
func Initials(name string) string {
	var marks []rune
	var letters []rune
	prevLower := false
	wordStart := true

	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			wordStart = true
			prevLower = false
			continue
		}
		letters = append(letters, r)
		if wordStart || (prevLower && unicode.IsUpper(r)) {
			marks = append(marks, r)
		}
		wordStart = false
		prevLower = unicode.IsLower(r)
	}

	pick := marks
	if len(pick) < 2 {
		pick = letters
	}
	if len(pick) > 2 {
		pick = pick[:2]
	}
	return strings.ToUpper(string(pick))
}
