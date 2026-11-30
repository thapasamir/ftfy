// Derived from ftfy/bad_codecs/utf8_variants.py in ftfy 6.3.1 (Apache-2.0).

package codecs

import (
	"errors"
	"fmt"
	"unicode/utf8"
)

var ErrInvalidUTF8 = errors.New("invalid utf-8")

func DecodeUTF8Variants(b []byte) (string, error) {
	out := make([]rune, 0, len(b))
	for i := 0; i < len(b); {
		if b[i] == 0xc0 && i+1 < len(b) && b[i+1] == 0x80 {
			out = append(out, 0)
			i += 2
			continue
		}
		if r, ok := cesu8Pair(b[i:]); ok {
			out = append(out, r)
			i += 6
			continue
		}
		r, size := utf8.DecodeRune(b[i:])
		if r == utf8.RuneError && size <= 1 {
			return "", fmt.Errorf("%w at byte %d", ErrInvalidUTF8, i)
		}
		out = append(out, r)
		i += size
	}
	return string(out), nil
}

func cesu8Pair(b []byte) (rune, bool) {
	if len(b) < 6 || b[0] != 0xed || b[3] != 0xed {
		return 0, false
	}
	if b[1] < 0xa0 || b[1] > 0xaf || b[2] < 0x80 || b[2] > 0xbf ||
		b[4] < 0xb0 || b[4] > 0xbf || b[5] < 0x80 || b[5] > 0xbf {
		return 0, false
	}
	r := rune(b[1]&0x0f)<<16 | rune(b[2]&0x3f)<<10 | rune(b[4]&0x0f)<<6 | rune(b[5]&0x3f)
	return r + 0x10000, true
}
