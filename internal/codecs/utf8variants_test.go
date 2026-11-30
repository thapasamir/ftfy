package codecs

import "testing"

func TestDecodeUTF8Variants(t *testing.T) {
	tests := []struct {
		name string
		in   []byte
		want string
		err  bool
	}{
		{"plain", []byte("café"), "café", false},
		{"java null", []byte("a\xc0\x80b"), "a\x00b", false},
		{"cesu-8 pair", []byte{0xed, 0xa0, 0xbd, 0xed, 0xb8, 0x8d}, "😍", false},
		{"mixed", []byte("x\xed\xa0\xbd\xed\xb8\x8dy😍"), "x😍y😍", false},
		{"lone surrogate", []byte{0xed, 0xa0, 0xbd}, "", true},
		{"truncated null", []byte{0xc0}, "", true},
		{"bad byte", []byte{0xff}, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DecodeUTF8Variants(tt.in)
			if (err != nil) != tt.err {
				t.Fatalf("err = %v, want error: %v", err, tt.err)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
