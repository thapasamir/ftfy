// Derived from ftfy/fixes.py in ftfy 6.3.1 (Apache-2.0).

// Package fixes exposes each ftfy fixer as a standalone function.
package fixes

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/samirthapa/ftfy-go/internal/bytefix"
	"github.com/samirthapa/ftfy-go/internal/chardata"
)

var (
	singleQuoteReplacer = strings.NewReplacer(
		"ʼ", "'", "‘", "'", "’", "'", "‚", "'", "‛", "'",
	)
	doubleQuoteReplacer = strings.NewReplacer(
		"“", `"`, "”", `"`, "„", `"`, "‟", `"`,
	)
	lineBreakReplacer = strings.NewReplacer(
		"\r\n", "\n", "\r", "\n", " ", "\n", " ", "\n", "\u0085", "\n",
	)
	ansiRE = regexp.MustCompile("\x1b\\[[0-9;]*[a-zA-Z]")
)

// UncurlQuotes replaces curly quotation marks with straight ones.
func UncurlQuotes(s string) string {
	return singleQuoteReplacer.Replace(doubleQuoteReplacer.Replace(s))
}

// FixLatinLigatures splits ligatures of Latin letters, such as "ﬁ" into "fi".
func FixLatinLigatures(s string) string {
	return mapRunes(s, func(r rune) (string, bool) {
		if r < 0x80 {
			return "", false
		}
		v, ok := chardata.Ligatures[r]
		return v, ok
	})
}

// FixCharacterWidth replaces fullwidth and halfwidth forms with standard width.
func FixCharacterWidth(s string) string {
	return mapRunes(s, func(r rune) (string, bool) {
		if r != 0x3000 && (r < 0xff01 || r > 0xffef) {
			return "", false
		}
		v, ok := chardata.WidthMap[r]
		return v, ok
	})
}

// FixLineBreaks converts CRLF, CR, U+2028, U+2029 and U+0085 to "\n".
func FixLineBreaks(s string) string {
	return lineBreakReplacer.Replace(s)
}

// RemoveTerminalEscapes strips ANSI escape sequences.
func RemoveTerminalEscapes(s string) string {
	if !strings.Contains(s, "\x1b[") {
		return s
	}
	return ansiRE.ReplaceAllString(s, "")
}

// RemoveControlChars removes control characters that are almost never intended.
func RemoveControlChars(s string) string {
	return strings.Map(func(r rune) rune {
		if isControlChar(r) {
			return -1
		}
		return r
	}, s)
}

// RemoveBOM removes leading byte order marks.
func RemoveBOM(s string) string {
	return strings.TrimLeft(s, string(rune(0xfeff)))
}

// FixC1Controls reads C1 control characters as their Windows-1252 meaning.
func FixC1Controls(s string) string {
	table := chardata.DecodeTables["sloppy-windows-1252"]
	return strings.Map(func(r rune) rune {
		if r >= 0x80 && r <= 0x9f {
			return table[r]
		}
		return r
	}, s)
}

// FixSurrogates joins surrogate pairs and replaces lone surrogates with U+FFFD.
func FixSurrogates(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var sb strings.Builder
	sb.Grow(len(s))
	for i := 0; i < len(s); {
		if hi, ok := surrogateAt(s, i); ok {
			if hi < 0xdc00 {
				if lo, ok := surrogateAt(s, i+3); ok && lo >= 0xdc00 {
					sb.WriteRune(0x10000 + (hi-0xd800)<<10 + (lo - 0xdc00))
					i += 6
					continue
				}
			}
			sb.WriteRune(utf8.RuneError)
			i += 3
			continue
		}
		sb.WriteByte(s[i])
		i++
	}
	return sb.String()
}

func surrogateAt(s string, i int) (rune, bool) {
	if i+2 >= len(s) || s[i] != 0xed || s[i+1] < 0xa0 || s[i+1] > 0xbf || s[i+2] < 0x80 || s[i+2] > 0xbf {
		return 0, false
	}
	return 0xd000 | rune(s[i+1]&0x3f)<<6 | rune(s[i+2]&0x3f), true
}

func isControlChar(r rune) bool {
	for _, rg := range chardata.ControlCharRanges {
		if r >= rg[0] && r <= rg[1] {
			return true
		}
	}
	return false
}

func mapRunes(s string, f func(rune) (string, bool)) string {
	var sb strings.Builder
	start := 0
	for i, r := range s {
		repl, ok := f(r)
		if !ok {
			continue
		}
		if sb.Len() == 0 {
			sb.Grow(len(s))
		}
		sb.WriteString(s[start:i])
		sb.WriteString(repl)
		start = i + utf8.RuneLen(r)
	}
	if start == 0 && sb.Len() == 0 {
		return s
	}
	sb.WriteString(s[start:])
	return sb.String()
}

// RestoreByteA0 puts back 0xA0 bytes that were replaced by plain spaces.
func RestoreByteA0(b []byte) []byte {
	return bytefix.RestoreByteA0(b)
}

// ReplaceLossySequences turns UTF-8 sequences with lost bytes into U+FFFD.
func ReplaceLossySequences(b []byte) []byte {
	return bytefix.ReplaceLossySequences(b)
}
