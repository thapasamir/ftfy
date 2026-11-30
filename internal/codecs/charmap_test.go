package codecs

import (
	"bytes"
	"testing"

	"github.com/samirthapa/ftfy-go/internal/chardata"
)

func TestRoundTripAllBytes(t *testing.T) {
	all := make([]byte, 256)
	for i := range all {
		all[i] = byte(i)
	}
	for name := range chardata.DecodeTables {
		t.Run(name, func(t *testing.T) {
			cm, ok := Lookup(name)
			if !ok {
				t.Fatalf("Lookup(%q) failed", name)
			}
			got, err := cm.Encode(cm.Decode(all))
			if err != nil {
				t.Fatal(err)
			}
			want := bytes.Clone(all)
			if name == "sloppy-iso-8859-8" {
				// 0xaa and 0xd7 both decode to U+00D7; the later byte wins
				want[0xaa] = 0xd7
			}
			if !bytes.Equal(got, want) {
				t.Error("decode then encode did not return the original bytes")
			}
		})
	}
}

func TestDecode(t *testing.T) {
	tests := []struct {
		enc  string
		in   []byte
		want string
	}{
		{"latin-1", []byte{0xe9}, "é"},
		{"sloppy-windows-1252", []byte{0x80, 0x81, 0x82}, "€\u0081‚"},
		{"sloppy-windows-1252", []byte{0x1a}, "�"},
		{"sloppy-cp1252", []byte{0x93}, "“"},
		{"sloppy-windows-1251", []byte{0xcf, 0xf0}, "Пр"},
		{"macroman", []byte{0x8e}, "é"},
		{"cp437", []byte{0x82}, "é"},
		{"iso-8859-2", []byte{0xb1}, "ą"},
	}
	for _, tt := range tests {
		t.Run(tt.enc, func(t *testing.T) {
			cm, ok := Lookup(tt.enc)
			if !ok {
				t.Fatalf("Lookup(%q) failed", tt.enc)
			}
			if got := cm.Decode(tt.in); got != tt.want {
				t.Errorf("Decode(% x) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestEncodeUnencodable(t *testing.T) {
	cm, _ := Lookup("latin-1")
	if _, err := cm.Encode("日本"); err == nil {
		t.Error("expected an error for characters outside latin-1")
	}
	if cm.CanEncode("日本") || !cm.CanEncode("café") {
		t.Error("CanEncode gave the wrong answer")
	}
}

func TestLookupUnknown(t *testing.T) {
	if _, ok := Lookup("nope"); ok {
		t.Error("Lookup(nope) should fail")
	}
}
