package utils

import (
	"strings"
	"unicode"
)

// Clean a string to only use alpha numeric
// invalid characters are replaced with _
// if toLower is true the characters are all lower case
func CleanString(str string, tolower bool) string {
	if tolower {
		str = strings.ToLower(str)
	}

	var b strings.Builder
	// Pre-allocate memory to avoid resizing overhead
	b.Grow(len(str))

	for _, r := range str {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == '.' || r == ':' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteRune('_')
		}
	}
	return b.String()
}
