package ftfy

import (
	"testing"
	"unicode/utf8"
)

func TestFixText(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"clean ascii", "hello", "hello"},
		{"clean accents", "café", "café"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FixText(tt.in); got != tt.want {
				t.Errorf("FixText(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func FuzzFixText(f *testing.F) {
	f.Add("hello")
	f.Add("cafÃ©")
	f.Add("â€œquoteâ€\u009d &lt;3 ﬁ ＬＯＵＤ")
	f.Fuzz(func(t *testing.T, s string) {
		if out := FixText(s); !utf8.ValidString(out) {
			t.Fatalf("FixText(%q) = %q is not valid UTF-8", s, out)
		}

		once, _ := FixTextAndExplain(s, DefaultConfig())
		twice, _ := FixTextAndExplain(once, DefaultConfig())
		if once != twice {
			t.Errorf("single segment not stable: %q -> %q -> %q", s, once, twice)
		}
	})
}
