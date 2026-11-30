package bytefix

import (
	"bytes"
	"math/rand"
	"regexp"
	"strings"
	"testing"
)

var (
	oracleAltered = regexp.MustCompile(`[\xc2\xc3\xc5\xce\xd0\xd9][ ]` +
		`|[\xe2\xe3][ ][\x80-\x84\x86-\x9f\xa1-\xbf]` +
		`|[\xe0-\xe3][\x80-\x84\x86-\x9f\xa1-\xbf][ ]` +
		`|\xf0[ ][\x80-\xbf][\x80-\xbf]` +
		`|\xf0[\x80-\xbf][ ][\x80-\xbf]` +
		`|\xf0[\x80-\xbf][\x80-\xbf][ ]`)

	oracleLossy = regexp.MustCompile(`[\xc2-\xdf]\x1a` +
		`|[\xc2-\xc3]\?` +
		`|\xed[\xa0-\xaf][\x1a?]\xed[\xb0-\xbf][\x1a?\x80-\xbf]` +
		`|\xed[\xa0-\xaf][\x1a?\x80-\xbf]\xed[\xb0-\xbf][\x1a?]` +
		`|[\xe0-\xef][\x1a?][\x1a\x80-\xbf]` +
		`|[\xe0-\xef][\x1a\x80-\xbf][\x1a?]` +
		`|[\xf0-\xf4][\x1a?][\x1a\x80-\xbf][\x1a\x80-\xbf]` +
		`|[\xf0-\xf4][\x1a\x80-\xbf][\x1a?][\x1a\x80-\xbf]` +
		`|[\xf0-\xf4][\x1a\x80-\xbf][\x1a\x80-\xbf][\x1a?]` +
		`|\x1a`)
)

func latin1(b []byte) string {
	var sb strings.Builder
	for _, c := range b {
		sb.WriteRune(rune(c))
	}
	return sb.String()
}

func unlatin1(s string) []byte {
	out := make([]byte, 0, len(s))
	for _, r := range s {
		out = append(out, byte(r))
	}
	return out
}

func TestMatchersAgreeWithRegexp(t *testing.T) {
	interesting := []byte{0x20, 0x1a, '?', 0xc2, 0xc3, 0xc5, 0xce, 0xd0, 0xd9, 0xdf, 0xe0, 0xe2, 0xe3, 0xe4, 0xed, 0xef,
		0xf0, 0xf4, 0x80, 0x84, 0x85, 0x86, 0x9f, 0xa0, 0xa1, 0xaf, 0xb0, 0xbf, 'a', 0x00}
	rng := rand.New(rand.NewSource(7))

	n := 300000
	if testing.Short() {
		n = 20000
	}
	for i := 0; i < n; i++ {
		b := make([]byte, 1+rng.Intn(12))
		for j := range b {
			if rng.Intn(4) == 0 {
				b[j] = byte(rng.Intn(256))
			} else {
				b[j] = interesting[rng.Intn(len(interesting))]
			}
		}
		s := latin1(b)

		if got, want := AlteredUTF8(b), oracleAltered.MatchString(s); got != want {
			t.Fatalf("AlteredUTF8(% x) = %v, regexp says %v", b, got, want)
		}

		wantRestore := unlatin1(oracleAltered.ReplaceAllStringFunc(latin1(restoreAGrave(b)), func(m string) string {
			return strings.ReplaceAll(m, " ", " ")
		}))
		if got := RestoreByteA0(b); !bytes.Equal(got, wantRestore) {
			t.Fatalf("RestoreByteA0(% x) = % x, regexp says % x", b, got, wantRestore)
		}

		wantLossy := unlatin1(oracleLossy.ReplaceAllString(s, "ï¿½"))
		if got := ReplaceLossySequences(b); !bytes.Equal(got, wantLossy) {
			t.Fatalf("ReplaceLossySequences(% x) = % x, regexp says % x", b, got, wantLossy)
		}
	}
}
