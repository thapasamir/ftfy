// Derived from ftfy/fixes.py and ftfy/chardata.py in ftfy 6.3.1 (Apache-2.0).

package bytefix

import "bytes"

type byteSet [256]bool

func bset(spec ...int) *byteSet {
	var s byteSet
	for i := 0; i < len(spec); i += 2 {
		for c := spec[i]; c <= spec[i+1]; c++ {
			s[c] = true
		}
	}
	return &s
}

func one(c int) *byteSet { return bset(c, c) }

var (
	space      = one(' ')
	cont       = bset(0x80, 0xbf)
	contNoA0   = bset(0x80, 0x84, 0x86, 0x9f, 0xa1, 0xbf)
	hiLeadSet  = bset(0xc2, 0xc3, 0xc5, 0xc5, 0xce, 0xce, 0xd0, 0xd0, 0xd9, 0xd9)
	lossyOrQ   = bset(0x1a, 0x1a, '?', '?')
	lossyBoth  = bset(0x1a, 0x1a, '?', '?', 0x80, 0xbf)
	lossyOrCnt = bset(0x1a, 0x1a, 0x80, 0xbf)
)

var alteredAlts = [][]*byteSet{
	{hiLeadSet, space},
	{bset(0xe2, 0xe3), space, contNoA0},
	{bset(0xe0, 0xe3), contNoA0, space},
	{one(0xf0), space, cont, cont},
	{one(0xf0), cont, space, cont},
	{one(0xf0), cont, cont, space},
}

var lossyAlts = [][]*byteSet{
	{bset(0xc2, 0xdf), one(0x1a)},
	{bset(0xc2, 0xc3), one('?')},
	{one(0xed), bset(0xa0, 0xaf), lossyOrQ, one(0xed), bset(0xb0, 0xbf), lossyBoth},
	{one(0xed), bset(0xa0, 0xaf), lossyBoth, one(0xed), bset(0xb0, 0xbf), lossyOrQ},
	{bset(0xe0, 0xef), lossyOrQ, lossyOrCnt},
	{bset(0xe0, 0xef), lossyOrCnt, lossyOrQ},
	{bset(0xf0, 0xf4), lossyOrQ, lossyOrCnt, lossyOrCnt},
	{bset(0xf0, 0xf4), lossyOrCnt, lossyOrQ, lossyOrCnt},
	{bset(0xf0, 0xf4), lossyOrCnt, lossyOrCnt, lossyOrQ},
	{one(0x1a)},
}

func matchAlts(b []byte, pos int, alts [][]*byteSet) int {
	for _, alt := range alts {
		if pos+len(alt) > len(b) {
			continue
		}
		ok := true
		for i, set := range alt {
			if !set[b[pos+i]] {
				ok = false
				break
			}
		}
		if ok {
			return len(alt)
		}
	}
	return 0
}

func replaceAll(b []byte, alts [][]*byteSet, repl func(match []byte, dst []byte) []byte) []byte {
	var out []byte
	last := 0
	for pos := 0; pos < len(b); {
		n := matchAlts(b, pos, alts)
		if n == 0 {
			pos++
			continue
		}
		if out == nil {
			out = make([]byte, 0, len(b)+8)
		}
		out = append(out, b[last:pos]...)
		out = repl(b[pos:pos+n], out)
		pos += n
		last = pos
	}
	if out == nil {
		return b
	}
	return append(out, b[last:]...)
}

var aGraveExceptions = [][]byte{[]byte(" "), []byte("quele"), []byte("quela"), []byte("quilo"), []byte("s ")}

func AlteredUTF8(b []byte) bool {
	for pos := range b {
		if matchAlts(b, pos, alteredAlts) > 0 {
			return true
		}
	}
	return false
}

func RestoreByteA0(b []byte) []byte {
	b = restoreAGrave(b)
	return replaceAll(b, alteredAlts, func(m, dst []byte) []byte {
		for _, c := range m {
			if c == ' ' {
				c = 0xa0
			}
			dst = append(dst, c)
		}
		return dst
	})
}

func ReplaceLossySequences(b []byte) []byte {
	return replaceAll(b, lossyAlts, func(_, dst []byte) []byte {
		return append(dst, 0xef, 0xbf, 0xbd)
	})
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
