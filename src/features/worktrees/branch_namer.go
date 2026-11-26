package worktrees

import (
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

const (
	maximumSlugLength = 48
	fallbackSlug      = "task"
)

// Slugify turns a task title into a name usable for a branch and a
// directory: lower case ASCII letters, digits and dashes.
func Slugify(title string) string {
	withoutAccents, _, _ := transform.String(transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC), title)

	var builder strings.Builder
	previousWasDash := true
	for _, character := range strings.ToLower(withoutAccents) {
		switch {
		case character >= 'a' && character <= 'z', character >= '0' && character <= '9':
			builder.WriteRune(character)
			previousWasDash = false
		case !previousWasDash:
			builder.WriteRune('-')
			previousWasDash = true
		}
	}

	slug := strings.Trim(builder.String(), "-")
	if len(slug) > maximumSlugLength {
		slug = strings.Trim(slug[:maximumSlugLength], "-")
	}
	if slug == "" {
		return fallbackSlug
	}
	return slug
}

// uniqueName returns the name, or the name followed by the first free number,
// so that taken reports false.
func uniqueName(name string, taken func(candidate string) bool) string {
	if !taken(name) {
		return name
	}
	for suffix := 2; ; suffix++ {
		candidate := name + "-" + strconv.Itoa(suffix)
		if !taken(candidate) {
			return candidate
		}
	}
}
