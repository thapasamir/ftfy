package ftfy

import "testing"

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
	f.Fuzz(func(t *testing.T, s string) {
		once := FixText(s)
		if twice := FixText(once); twice != once {
			t.Errorf("not stable: %q -> %q -> %q", s, once, twice)
		}
	})
}
