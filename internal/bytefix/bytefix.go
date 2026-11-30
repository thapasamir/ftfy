package bytefix

import (
	"bytes"
	"regexp"
	"strings"
)

var (
	alteredRE = regexp.MustCompile(`[\xc2\xc3\xc5\xce\xd0\xd9][ ]` +
		`|[\xe2\xe3][ ][\x80-\x84\x86-\x9f\xa1-\xbf]` +
		`|[\xe0-\xe3][\x80-\x84\x86-\x9f\xa1-\xbf][ ]` +
		`|\xf0[ ][\x80-\xbf][\x80-\xbf]` +
		`|\xf0[\x80-\xbf][ ][\x80-\xbf]` +
		`|\xf0[\x80-\xbf][\x80-\xbf][ ]`)

	lossyRE = regexp.MustCompile(`[\xc2-\xdf]\x1a` +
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

var aGraveExceptions = [][]byte{[]byte(" "), []byte("quele"), []byte("quela"), []byte("quilo"), []byte("s ")}

func AlteredUTF8(b []byte) bool {
	return alteredRE.MatchString(toLatin1(b))
}

func RestoreByteA0(b []byte) []byte {
	b = restoreAGrave(b)
	s := toLatin1(b)
	out := alteredRE.ReplaceAllStringFunc(s, func(m string) string {
		return strings.ReplaceAll(m, " ", " ")
	})
	return fromLatin1(out)
}

func ReplaceLossySequences(b []byte) []byte {
	return fromLatin1(lossyRE.ReplaceAllString(toLatin1(b), "ï¿½"))
}

func restoreAGrave(b []byte) []byte {
	var out []byte
	last := 0
	for i := 0; i+1 < len(b); i++ {
		if b[i] != 0xc3 || b[i+1] != ' ' {
			continue
		}
		rest := b[i+2:]
		skip := false
		for _, ex := range aGraveExceptions {
			if bytes.HasPrefix(rest, ex) {
				skip = true
				break
			}
		}
		if skip {
			continue
		}
		out = append(out, b[last:i]...)
		out = append(out, 0xc3, 0xa0, ' ')
		last = i + 2
		i++
	}
	if out == nil {
		return b
	}
	return append(out, b[last:]...)
}

func toLatin1(b []byte) string {
	var sb strings.Builder
	sb.Grow(len(b) * 2)
	for _, c := range b {
		sb.WriteRune(rune(c))
	}
	return sb.String()
}

func fromLatin1(s string) []byte {
	out := make([]byte, 0, len(s))
	for _, r := range s {
		out = append(out, byte(r))
	}
	return out
}
