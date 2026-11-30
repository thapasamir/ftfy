// Derived from ftfy/fixes.py in ftfy 6.3.1 (Apache-2.0).

package fixes

import (
	"regexp"
	"strconv"
	"unicode/utf8"
)

var escapeRE = regexp.MustCompile(`\\U[0-9A-Fa-f]{8}|\\u[0-9A-Fa-f]{4}|\\x[0-9A-Fa-f]{2}|\\[0-7]{1,3}|\\[\\'"abfnrtv]`)

var simpleEscapes = map[byte]string{
	'\\': "\\", '\'': "'", '"': `"`, 'a': "\a", 'b': "\b",
	'f': "\f", 'n': "\n", 'r': "\r", 't': "\t", 'v': "\v",
}

// DecodeEscapes decodes backslash escapes such as \\x41 and \\u20a1.
func DecodeEscapes(s string) string {
	return escapeRE.ReplaceAllStringFunc(s, func(m string) string {
		switch m[1] {
		case 'U', 'u', 'x':
			n, err := strconv.ParseUint(m[2:], 16, 32)
			if err != nil || !utf8.ValidRune(rune(n)) {
				return m
			}
			return string(rune(n))
		}
		if v, ok := simpleEscapes[m[1]]; ok {
			return v
		}
		n, err := strconv.ParseUint(m[1:], 8, 32)
		if err != nil {
			return m
		}
		return string(rune(n))
	})
}
