package ftfy

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/thapasamir/ftfy/fixes"
)

type refCase struct {
	In   string         `json:"in"`
	Cfg  map[string]any `json:"cfg"`
	Text string         `json:"text"`
	Out  string         `json:"out"`
	Plan [][]string     `json:"plan"`
}

func configFromRef(t *testing.T, m map[string]any) Config {
	t.Helper()
	cfg := DefaultConfig()
	for k, v := range m {
		switch k {
		case "uncurl_quotes":
			cfg.UncurlQuotes = v.(bool)
		case "fix_encoding":
			cfg.FixEncoding = v.(bool)
		case "fix_latin_ligatures":
			cfg.FixLatinLigatures = v.(bool)
		case "fix_character_width":
			cfg.FixCharacterWidth = v.(bool)
		case "fix_line_breaks":
			cfg.FixLineBreaks = v.(bool)
		case "remove_control_chars":
			cfg.RemoveControlChars = v.(bool)
		case "remove_terminal_escapes":
			cfg.RemoveTerminalEscapes = v.(bool)
		case "restore_byte_a0":
			cfg.RestoreByteA0 = v.(bool)
		case "replace_lossy_sequences":
			cfg.ReplaceLossySequences = v.(bool)
		case "decode_inconsistent_utf8":
			cfg.DecodeInconsistentUTF8 = v.(bool)
		case "unescape_html":
			if v.(bool) {
				cfg.UnescapeHTML = Always
			} else {
				cfg.UnescapeHTML = Never
			}
		case "normalization":
			if v == nil {
				cfg.Normalization = None
			} else {
				cfg.Normalization = Normalization(v.(string))
			}
		default:
			t.Fatalf("unknown config key %q", k)
		}
	}
	return cfg
}

func TestParity(t *testing.T) {
	f, err := os.Open("testdata/reference.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<20), 1<<20)
	n := 0
	for sc.Scan() {
		var c refCase
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		n++
		cfg := configFromRef(t, c.Cfg)
		label := fmt.Sprintf("%q cfg=%v", c.In, c.Cfg)

		if got := FixTextWith(c.In, cfg); got != c.Text {
			t.Errorf("FixTextWith(%s) = %q, want %q", label, got, c.Text)
		}
		got, plan := FixTextAndExplain(c.In, cfg)
		if got != c.Out {
			t.Errorf("FixTextAndExplain(%s) = %q, want %q", label, got, c.Out)
			continue
		}
		if !slices.EqualFunc(planToPairs(plan), c.Plan, slices.Equal[[]string]) {
			t.Errorf("plan for %s = %v, want %v", label, planToPairs(plan), c.Plan)
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Fatal("no reference rows")
	}
}

type encRow struct {
	In   string     `json:"in"`
	Out  string     `json:"out"`
	Plan [][]string `json:"plan"`
}

func loadEncodingRows(t *testing.T) []encRow {
	t.Helper()
	f, err := os.Open("testdata/encoding.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	var rows []encRow
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<20), 1<<20)
	for sc.Scan() {
		var r encRow
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		rows = append(rows, r)
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return rows
}

func planToPairs(p Plan) [][]string {
	out := make([][]string, 0, len(p))
	for _, s := range p {
		out = append(out, []string{s.Op, s.Arg})
	}
	return out
}

func TestFixEncodingAgainstPython(t *testing.T) {
	for _, r := range loadEncodingRows(t) {
		got, plan := FixEncodingAndExplain(r.In)
		if got != r.Out {
			t.Errorf("FixEncoding(%q) = %q, want %q", r.In, got, r.Out)
			continue
		}
		if !slices.EqualFunc(planToPairs(plan), r.Plan, slices.Equal[[]string]) {
			t.Errorf("plan for %q = %v, want %v", r.In, planToPairs(plan), r.Plan)
		}
	}
}

func TestApplyPlanAgainstPython(t *testing.T) {
	for _, r := range loadEncodingRows(t) {
		plan := make(Plan, 0, len(r.Plan))
		for _, p := range r.Plan {
			plan = append(plan, Step{Op: p[0], Arg: p[1]})
		}
		got, err := ApplyPlan(r.In, plan)
		if err != nil {
			t.Errorf("ApplyPlan(%q): %v", r.In, err)
			continue
		}
		if got != r.Out {
			t.Errorf("ApplyPlan(%q) = %q, want %q", r.In, got, r.Out)
		}
	}
}

func steps(pairs ...string) Plan {
	var p Plan
	for i := 0; i < len(pairs); i += 2 {
		p = append(p, Step{Op: pairs[i], Arg: pairs[i+1]})
	}
	return p
}

func TestApplyPlanErrors(t *testing.T) {
	tests := []struct {
		name string
		in   string
		plan Plan
	}{
		{"decode text", "x", steps("decode", "utf-8")},
		{"unknown op", "x", steps("shuffle", "x")},
		{"unknown fn", "x", steps("apply", "nope")},
		{"unencodable", "日本", steps("encode", "latin-1", "decode", "utf-8")},
		{"invalid utf-8", "é", steps("encode", "latin-1", "decode", "utf-8")},
		{"ends in bytes", "x", steps("encode", "latin-1")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ApplyPlan(tt.in, tt.plan); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func FuzzFixEncoding(f *testing.F) {
	for _, r := range []string{"cafÃ©", "â€œquoteâ€\u009d", "Ã  Ã¡", "plain", "âœ” ok"} {
		f.Add(r)
	}
	f.Fuzz(func(t *testing.T, s string) {
		once := FixEncoding(s)
		if twice := FixEncoding(once); twice != once {
			t.Errorf("not stable: %q -> %q -> %q", s, once, twice)
		}
	})
}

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

type syntheticRow struct {
	Kind string     `json:"kind"`
	In   string     `json:"in"`
	Text string     `json:"text"`
	Out  string     `json:"out"`
	Plan [][]string `json:"plan"`
}

func TestSyntheticAgainstPython(t *testing.T) {
	f, err := os.Open("testdata/synthetic.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<20), 1<<20)
	var total, bad int
	failures := map[string]int{}
	for sc.Scan() {
		var r syntheticRow
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		total++

		ok := true
		if got := FixText(r.In); got != r.Text {
			ok = false
			if bad < 15 {
				t.Errorf("[%s] FixText(%q) = %q, want %q", r.Kind, r.In, got, r.Text)
			}
		}
		out, plan := FixAndExplain(r.In)
		if out != r.Out || !slices.EqualFunc(planToPairs(plan), r.Plan, slices.Equal[[]string]) {
			ok = false
			if bad < 15 {
				t.Errorf("[%s] FixAndExplain(%q) = %q %v, want %q %v", r.Kind, r.In, out, planToPairs(plan), r.Out, r.Plan)
			}
		}
		if !ok {
			bad++
			failures[r.Kind]++
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if total == 0 {
		t.Fatal("no rows")
	}
	if bad > 0 {
		t.Fatalf("%d of %d rows differ from Python; by kind: %v", bad, total, failures)
	}
}

func TestCleanTextUntouched(t *testing.T) {
	data, err := os.ReadFile("testdata/corpus/multilingual.txt")
	if err != nil {
		t.Fatal(err)
	}

	cfg := DefaultConfig()
	cfg.UncurlQuotes = false
	cfg.FixCharacterWidth = false

	for _, line := range strings.Split(string(data), "\n") {
		// a lone leading "Ã " is read as mojibake for "à "
		if line == "" || strings.HasPrefix(line, "Ã is") {
			continue
		}
		if got := FixTextWith(line, cfg); got != line {
			t.Errorf("clean text changed: %q -> %q", line, got)
		}
	}
}
