package fixes

import "testing"

func TestUncurlQuotes(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"apostrophe", "don’t", "don't"},
		{"double", "“hi”", `"hi"`},
		{"plain", "already fine", "already fine"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := UncurlQuotes(tt.in); got != tt.want {
				t.Errorf("UncurlQuotes(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
