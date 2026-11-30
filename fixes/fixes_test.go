package fixes

import (
	"bufio"
	"encoding/json"
	"os"
	"testing"
)

var fixers = map[string]func(string) string{
	"uncurl_quotes":           UncurlQuotes,
	"fix_latin_ligatures":     FixLatinLigatures,
	"fix_character_width":     FixCharacterWidth,
	"fix_line_breaks":         FixLineBreaks,
	"remove_terminal_escapes": RemoveTerminalEscapes,
	"remove_control_chars":    RemoveControlChars,
	"remove_bom":              RemoveBOM,
	"fix_c1_controls":         FixC1Controls,
	"unescape_html":           UnescapeHTML,
	"decode_escapes":          DecodeEscapes,
}

func TestAgainstPython(t *testing.T) {
	f, err := os.Open("../testdata/fixers.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<20), 1<<20)
	for sc.Scan() {
		var row struct {
			Fn  string `json:"fn"`
			In  string `json:"in"`
			Out string `json:"out"`
		}
		if err := json.Unmarshal(sc.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		fn, ok := fixers[row.Fn]
		if !ok {
			continue
		}
		if got := fn(row.In); got != row.Out {
			t.Errorf("%s(%q) = %q, want %q", row.Fn, row.In, got, row.Out)
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
}

func TestFixSurrogates(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"valid text", "café 💩", "café 💩"},
		{"pair", "\xed\xa0\xbd\xed\xb2\xa9", "💩"},
		{"reversed", "\xed\xb2\xa9\xed\xa0\xbd", "��"},
		{"lone high", "a\xed\xa0\xbdb", "a�b"},
		{"lone low", "a\xed\xb2\xa9b", "a�b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FixSurrogates(tt.in); got != tt.want {
				t.Errorf("FixSurrogates(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestByteFixWrappers(t *testing.T) {
	if got := string(RestoreByteA0([]byte("voil\xc3 le"))); got != "voil\xc3\xa0 le" {
		t.Errorf("RestoreByteA0 = %q", got)
	}
	if got := string(ReplaceLossySequences([]byte("a\xc3\x1ab"))); got != "a\xef\xbf\xbdb" {
		t.Errorf("ReplaceLossySequences = %q", got)
	}
}
