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

func UncurlQuotes(s string) string {
	return singleQuoteReplacer.Replace(doubleQuoteReplacer.Replace(s))
}

func FixLatinLigatures(s string) string {
	return mapRunes(s, func(r rune) (string, bool) {
		if r < 0x80 {
			return "", false
		}
		v, ok := chardata.Ligatures[r]
		return v, ok
	})
}

func FixCharacterWidth(s string) string {
	return mapRunes(s, func(r rune) (string, bool) {
		if r != 0x3000 && (r < 0xff01 || r > 0xffef) {
			return "", false
		}
		v, ok := chardata.WidthMap[r]
		return v, ok
	})
}

func FixLineBreaks(s string) string {
	return lineBreakReplacer.Replace(s)
}

func RemoveTerminalEscapes(s string) string {
	if !strings.Contains(s, "\x1b[") {
		return s
	}
	return ansiRE.ReplaceAllString(s, "")
}

func RemoveControlChars(s string) string {
	return strings.Map(func(r rune) rune {
		if isControlChar(r) {
			return -1
		}
		return r
	}, s)
}

func RemoveBOM(s string) string {
	return strings.TrimLeft(s, string(rune(0xfeff)))
}

func FixC1Controls(s string) string {
	table := chardata.DecodeTables["sloppy-windows-1252"]
	return strings.Map(func(r rune) rune {
		if r >= 0x80 && r <= 0x9f {
			return table[r]
		}
		return r
	}, s)
}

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

func RestoreByteA0(b []byte) []byte {
	return bytefix.RestoreByteA0(b)
}

func ReplaceLossySequences(b []byte) []byte {
	return bytefix.ReplaceLossySequences(b)
}
