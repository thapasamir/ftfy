package ftfy

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/samirthapa/ftfy-go/fixes"
)

type upstreamCase struct {
	Label         string `json:"label"`
	Original      string `json:"original"`
	Fixed         string `json:"fixed"`
	FixedEncoding string `json:"fixed-encoding"`
	Expect        string `json:"expect"`
}

func (c upstreamCase) encodingWant() string {
	if c.FixedEncoding != "" {
		return c.FixedEncoding
	}
	return c.Fixed
}

func loadUpstreamCases(t *testing.T) []upstreamCase {
	t.Helper()
	data, err := os.ReadFile("testdata/upstream/test_cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []upstreamCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	return cases
}

func encodingOnlyConfig() Config {
	cfg := DefaultConfig()
	cfg.UnescapeHTML = Never
	cfg.RemoveTerminalEscapes = false
	cfg.FixCharacterWidth = false
	cfg.FixLatinLigatures = false
	cfg.UncurlQuotes = false
	cfg.FixLineBreaks = false
	cfg.FixSurrogates = false
	cfg.RemoveControlChars = false
	cfg.Normalization = None
	return cfg
}

func TestUpstreamJSONCases(t *testing.T) {
	for _, c := range loadUpstreamCases(t) {
		if c.Expect != "pass" {
			continue
		}
		t.Run(c.Label, func(t *testing.T) {
			if got := FixText(c.Original); got != c.Fixed {
				t.Errorf("FixText(%q) = %q, want %q", c.Original, got, c.Fixed)
			}

			out, plan := FixAndExplain(c.Original)
			if replayed, err := ApplyPlan(c.Original, plan); err != nil || replayed != out {
				t.Errorf("ApplyPlan(FixAndExplain) = %q, %v; want %q", replayed, err, out)
			}

			encFix, plan := FixEncodingAndExplain(c.Original)
			if replayed, err := ApplyPlan(c.Original, plan); err != nil || replayed != encFix {
				t.Errorf("ApplyPlan(FixEncodingAndExplain) = %q, %v; want %q", replayed, err, encFix)
			}
			if got := FixTextWith(c.Original, encodingOnlyConfig()); got != encFix {
				t.Errorf("encoding-only FixTextWith = %q, want %q", got, encFix)
			}
			if want := c.encodingWant(); encFix != want {
				t.Errorf("FixEncoding(%q) = %q, want %q", c.Original, encFix, want)
			}

			extraBad := latin1String([]byte(c.Original))
			if got := FixText(extraBad); got != c.Fixed {
				t.Errorf("FixText(extra bad %q) = %q, want %q", extraBad, got, c.Fixed)
			}
		})
	}
}

func TestUpstreamKnownFailures(t *testing.T) {
	for _, c := range loadUpstreamCases(t) {
		if c.Expect != "fail" {
			continue
		}
		t.Run(c.Label, func(t *testing.T) {
			if got := FixEncoding(c.Original); got == c.encodingWant() {
				t.Errorf("case now passes, move it to expect=pass: %q", c.Original)
			}
		})
	}
}

func latin1String(b []byte) string {
	var sb strings.Builder
	for _, c := range b {
		sb.WriteRune(rune(c))
	}
	return sb.String()
}

func TestByteOrderMark(t *testing.T) {
	if got := FixEncoding("ï»¿"); got != "\ufeff" {
		t.Errorf("got %q", got)
	}
}

func TestControlChars(t *testing.T) {
	text := "\ufeffSometimes, \ufffcbad ideas \x7f\ufffalike these characters\ufffb \u206aget standardized.\r\n"
	want := "Sometimes, bad ideas like these characters get standardized.\r\n"
	if got := fixes.RemoveControlChars(text); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestFlagEmojiSurvives(t *testing.T) {
	wales := "This flag has a dragon on it 🏴󠁧󠁢󠁷󠁬󠁳󠁿"
	if got := fixes.RemoveControlChars(wales); got != wales {
		t.Errorf("Welsh flag changed: %q", got)
	}
	ohio := "#superman #ohio 🏴\U000e0075\U000e0073\U000e006f\U000e0068\U000e007f #cleveland #usa 🇺🇸"
	if got := FixText(ohio); got != ohio {
		t.Errorf("Ohio flag changed: %q", got)
	}
}

func TestSurrogatePairs(t *testing.T) {
	if got := fixes.FixSurrogates("\xed\xaf\xbf\xed\xbf\xbf"); got != "\U0010ffff" {
		t.Errorf("got %q", got)
	}
	if got := fixes.FixSurrogates("\xed\xa0\x80\xed\xb0\x80"); got != "\U00010000" {
		t.Errorf("got %q", got)
	}
}

func TestColorEscapes(t *testing.T) {
	fixed, plan := FixAndExplain("\x01\x1b[36;44mfoo")
	if fixed != "foo" {
		t.Errorf("fixed = %q", fixed)
	}
	want := [][]string{{"apply", "remove_terminal_escapes"}, {"apply", "remove_control_chars"}}
	if !slices.EqualFunc(planToPairs(plan), want, slices.Equal[[]string]) {
		t.Errorf("plan = %v, want %v", planToPairs(plan), want)
	}
}

func TestEntities(t *testing.T) {
	segment := func(s string, cfg Config) string {
		out, _ := FixTextAndExplain(s, cfg)
		return out
	}
	with := func(h Tristate, n Normalization) Config {
		cfg := DefaultConfig()
		cfg.UnescapeHTML = h
		if n != "" {
			cfg.Normalization = n
		}
		return cfg
	}
	example := "&amp;\n<html>\n&amp;"

	tests := []struct {
		name, got, want string
	}{
		{"text auto", FixText(example), "&\n<html>\n&amp;"},
		{"segment auto", segment(example, DefaultConfig()), "&amp;\n<html>\n&amp;"},
		{"text always", FixTextWith(example, with(Always, "")), "&\n<html>\n&"},
		{"segment always", segment(example, with(Always, "")), "&\n<html>\n&"},
		{"text never", FixTextWith(example, with(Never, "")), "&amp;\n<html>\n&amp;"},
		{"segment never", segment(example, with(Never, "")), "&amp;\n<html>\n&amp;"},
		{"never lt gt", segment("&lt;&gt;", with(Never, "")), "&lt;&gt;"},
		{"always lt gt", segment("&lt;&gt;", with(Always, "")), "<>"},
		{"default lt gt", segment("&lt;&gt;", DefaultConfig()), "<>"},
		{"polish", segment("jednocze&sacute;nie", DefaultConfig()), "jednocześnie"},
		{"polish caps", segment("JEDNOCZE&Sacute;NIE", DefaultConfig()), "JEDNOCZEŚNIE"},
		{"ellipsis dec", segment("ellipsis&#133;", with(Auto, NFKC)), "ellipsis..."},
		{"ellipsis hex", segment("ellipsis&#x85;", with(Auto, NFKC)), "ellipsis..."},
		{"c1 ref", segment("broken&#x81;", DefaultConfig()), "broken\u0081"},
		{"double escape", segment("&amp;amp;amp;", DefaultConfig()), "&"},
		{"euro", fixes.UnescapeHTML("euro &#x80;"), "euro €"},
		{"euro caps", fixes.UnescapeHTML("EURO &EURO;"), "EURO €"},
		{"not entity", fixes.UnescapeHTML("not an entity &#20x6;"), "not an entity &#20x6;"},
		{"sacute caps", fixes.UnescapeHTML("JEDNOCZE&SACUTE;NIE"), "JEDNOCZEŚNIE"},
		{"scaron caps", fixes.UnescapeHTML("V&SCARON;ICHNI"), "VŠICHNI"},
		{"noncharacter", fixes.UnescapeHTML("&#xffff;"), ""},
		{"too big", fixes.UnescapeHTML("&#xffffffff;"), "�"},
		{"informal", segment("this is just informal english &not html", DefaultConfig()), "this is just informal english &not html"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("got %q, want %q", tt.got, tt.want)
			}
		})
	}
}

func TestRussianBytesDoNotCrash(t *testing.T) {
	raw := "\xe8\xed\xe2\xe5\xed\xf2\xe0\xf0\xe8\xe7\xe0\xf6\xe8\xff "
	out := FixText(raw)
	if !utf8.ValidString(out) {
		t.Errorf("output is not valid UTF-8: %q", out)
	}
}
