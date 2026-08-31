package law

import (
	"strings"
	"unicode"
)

const maxSlug = 64

// Slug converts a designator or heading into a file-name component: lower case,
// ASCII, with runs of punctuation collapsed to a single hyphen. Dots are kept
// because they are significant in construction-code cites such as "28-1101.1".
func Slug(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '.':
			b.WriteRune(r)
			dash = false
		case r == '§':
			continue
		case unicode.IsSpace(r) || unicode.IsPunct(r) || unicode.IsSymbol(r):
			if !dash && b.Len() > 0 {
				b.WriteByte('-')
				dash = true
			}
		}
		if b.Len() >= maxSlug {
			break
		}
	}
	return strings.Trim(b.String(), "-.")
}

// LevelSlug names a directory for a level of the code, e.g. "chapter-4-g".
func LevelSlug(level, designator, heading string) string {
	if designator != "" {
		return Slug(level + "-" + designator)
	}
	if s := Slug(heading); s != "" {
		return s
	}
	return Slug(level)
}
