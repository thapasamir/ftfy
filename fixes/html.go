// Derived from ftfy/fixes.py in ftfy 6.3.1 (Apache-2.0).

package fixes

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/samirthapa/ftfy-go/internal/chardata"
)

var (
	entityRE     = regexp.MustCompile(`&#?[0-9A-Za-z]{1,24};`)
	numericRefRE = regexp.MustCompile(`&(#[0-9]+;?|#[xX][0-9a-fA-F]+;?)`)
)

// UnescapeHTML decodes unambiguous HTML entities, including some written in capitals.
func UnescapeHTML(s string) string {
	if !strings.Contains(s, "&") {
		return s
	}
	return entityRE.ReplaceAllStringFunc(s, func(m string) string {
		if v, ok := chardata.HTMLEntities[m]; ok {
			return v
		}
		if strings.HasPrefix(m, "&#") {
			out := numericRefRE.ReplaceAllStringFunc(m, decodeNumericRef)
			if strings.Contains(out, ";") {
				return m
			}
			return out
		}
		return m
	})
}

func decodeNumericRef(m string) string {
	digits := strings.TrimSuffix(m[2:], ";")
	base := 10
	if digits[0] == 'x' || digits[0] == 'X' {
		digits, base = digits[1:], 16
	}
	n, err := strconv.ParseUint(digits, base, 32)
	if err != nil {
		return "�"
	}
	return codepoint(rune(min(n, 0x7fffffff)))
}

func codepoint(n rune) string {
	if n == 0 {
		return "�"
	}
	if n == 0x0d {
		return "\r"
	}
	if n >= 0x80 && n <= 0x9f {
		return string(chardata.DecodeTables["sloppy-windows-1252"][n])
	}
	if (n >= 0xd800 && n <= 0xdfff) || n > 0x10ffff {
		return "�"
	}
	if invalidCodepoint(n) {
		return ""
	}
	return string(n)
}

func invalidCodepoint(n rune) bool {
	switch {
	case n >= 0x1 && n <= 0x8, n == 0xb, n >= 0xe && n <= 0x1f, n >= 0x7f && n <= 0x9f:
		return true
	case n >= 0xfdd0 && n <= 0xfdef:
		return true
	}
	return n&0xfffe == 0xfffe
}
