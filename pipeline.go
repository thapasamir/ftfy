// Derived from ftfy/__init__.py in ftfy 6.3.1 (Apache-2.0).

package ftfy

import (
	"strings"
	"unicode/utf8"

	"github.com/samirthapa/ftfy-go/fixes"
	"github.com/samirthapa/ftfy-go/internal/mojibake"
)

type textFixer struct {
	name    string
	enabled func(Config) bool
	fn      func(string) string
}

var textFixers = []textFixer{
	{"fix_c1_controls", func(c Config) bool { return c.FixC1Controls }, fixes.FixC1Controls},
	{"fix_latin_ligatures", func(c Config) bool { return c.FixLatinLigatures }, fixes.FixLatinLigatures},
	{"fix_character_width", func(c Config) bool { return c.FixCharacterWidth }, fixes.FixCharacterWidth},
	{"uncurl_quotes", func(c Config) bool { return c.UncurlQuotes }, fixes.UncurlQuotes},
	{"fix_line_breaks", func(c Config) bool { return c.FixLineBreaks }, fixes.FixLineBreaks},
	{"fix_surrogates", func(c Config) bool { return c.FixSurrogates }, fixes.FixSurrogates},
	{"remove_terminal_escapes", func(c Config) bool { return c.RemoveTerminalEscapes }, fixes.RemoveTerminalEscapes},
	{"remove_control_chars", func(c Config) bool { return c.RemoveControlChars }, fixes.RemoveControlChars},
}

// FixText fixes mojibake and other broken Unicode using the default config.
func FixText(s string) string {
	return FixTextWith(s, DefaultConfig())
}

// FixTextWith is FixText with a custom config. Input is fixed line by line.
func FixTextWith(s string, cfg Config) string {
	maxLen := cfg.MaxDecodeLength
	if maxLen <= 0 {
		maxLen = DefaultConfig().MaxDecodeLength
	}

	var sb strings.Builder
	sb.Grow(len(s))
	for pos := 0; pos < len(s); {
		end := len(s)
		if i := strings.IndexByte(s[pos:], '\n'); i >= 0 {
			end = pos + i + 1
		}
		if end-pos > maxLen {
			end = pos + runeOffset(s[pos:end], maxLen)
		}
		segment := s[pos:end]
		if cfg.UnescapeHTML == Auto && strings.Contains(segment, "<") {
			cfg.UnescapeHTML = Never
		}
		fixed, _ := fixSegment(segment, cfg, false)
		sb.WriteString(fixed)
		pos = end
	}
	return sb.String()
}

// FixTextAndExplain fixes s as a single segment and returns the steps taken.
func FixTextAndExplain(s string, cfg Config) (string, Plan) {
	if cfg.UnescapeHTML == Auto && strings.Contains(s, "<") {
		cfg.UnescapeHTML = Never
	}
	return fixSegment(s, cfg, true)
}

// FixAndExplain is FixTextAndExplain with the default config.
func FixAndExplain(s string) (string, Plan) {
	return FixTextAndExplain(s, DefaultConfig())
}

func fixSegment(text string, cfg Config, explain bool) (string, Plan) {
	var plan Plan
	record := func(op, arg string) {
		if explain {
			plan = append(plan, Step{Op: op, Arg: arg})
		}
	}
	if plainASCII(text) {
		return text, nil
	}
	opts := cfg.mojibakeOptions()

	if !utf8.ValidString(text) {
		text = scrubInvalidUTF8(text, cfg.FixSurrogates)
	}

	for {
		orig := text

		if cfg.UnescapeHTML != Never {
			if fixed := fixes.UnescapeHTML(text); fixed != text {
				record("apply", "unescape_html")
				text = fixed
			}
		}

		if cfg.FixEncoding {
			if explain {
				var steps Plan
				text, steps = mojibake.FixEncodingAndExplain(text, opts)
				plan = append(plan, steps...)
			} else {
				text = mojibake.FixEncoding(text, opts)
			}
		}

		for _, f := range textFixers {
			if !f.enabled(cfg) {
				continue
			}
			if fixed := f.fn(text); fixed != text {
				record("apply", f.name)
				text = fixed
			}
		}

		if form, ok := cfg.Normalization.form(); ok {
			if fixed := form.String(text); fixed != text {
				record("normalize", string(cfg.Normalization))
				text = fixed
			}
		}

		if text == orig {
			return text, plan
		}
	}
}

func runeOffset(s string, n int) int {
	off := 0
	for i := 0; i < n && off < len(s); i++ {
		_, size := utf8.DecodeRuneInString(s[off:])
		off += size
	}
	return off
}

func scrubInvalidUTF8(s string, pairSurrogates bool) string {
	if pairSurrogates {
		s = fixes.FixSurrogates(s)
	}
	return strings.ToValidUTF8(s, "\ufffd")
}

func plainASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 0x20 && c < 0x7f && c != '&':
		case c == '\t' || c == '\n' || c == '\f':
		default:
			return false
		}
	}
	return true
}
