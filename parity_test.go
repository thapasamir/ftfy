package ftfy

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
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
	defer f.Close()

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
