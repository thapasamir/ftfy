// Package badness scores how much a piece of text looks like mojibake.
package badness

import (
	"math/bits"
	"sort"
	"sync"
	"unicode/utf8"

	"github.com/thapasamir/ftfy/internal/chardata"
)

const wildLimit = 4096

type class struct {
	ascii  [2]uint64
	ranges []rune
}

func (c *class) has(r rune) bool {
	if r < 128 {
		return c.ascii[r>>6]&(1<<(uint(r)&63)) != 0
	}
	rs := c.ranges
	i := sort.Search(len(rs)/2, func(i int) bool { return rs[2*i+1] >= r })
	return i < len(rs)/2 && rs[2*i] <= r
}

type matcher struct {
	classes   []class
	alts      []chardata.BadnessAlt
	asciiHead [128]uint64
	head      map[rune]uint64
	wild      uint64
	anchored  uint64
}

var load = sync.OnceValue(newMatcher)

func newMatcher() *matcher {
	m := &matcher{
		alts: chardata.BadnessAlts,
		head: make(map[rune]uint64),
	}
	if len(m.alts) > 64 {
		panic("badness: too many alternatives")
	}

	for _, rs := range chardata.BadnessClasses {
		c := class{}
		for i := 0; i < len(rs); i += 2 {
			for r := rs[i]; r <= rs[i+1] && r < 128; r++ {
				c.ascii[r>>6] |= 1 << (uint(r) & 63)
			}
			if rs[i+1] >= 128 {
				lo := max(rs[i], 128)
				c.ranges = append(c.ranges, lo, rs[i+1])
			}
		}
		m.classes = append(m.classes, c)
	}

	for idx, alt := range m.alts {
		bit := uint64(1) << uint(idx)
		if alt.AnchorStart {
			m.anchored |= bit
			continue
		}
		rs := chardata.BadnessClasses[alt.Elems[0].Class]
		size := 0
		for i := 0; i < len(rs); i += 2 {
			size += int(rs[i+1]-rs[i]) + 1
		}
		if size > wildLimit {
			m.wild |= bit
			continue
		}
		for i := 0; i < len(rs); i += 2 {
			for r := rs[i]; r <= rs[i+1]; r++ {
				if r < 128 {
					m.asciiHead[r] |= bit
				} else {
					m.head[r] |= bit
				}
			}
		}
	}
	return m
}

func (m *matcher) candidates(r rune, pos int) uint64 {
	var mask uint64
	if r < 128 {
		mask = m.asciiHead[r]
	} else {
		mask = m.head[r]
	}
	mask |= m.wild
	if pos == 0 {
		mask |= m.anchored
	}
	return mask
}

func (m *matcher) matchAt(s string, pos int) int {
	r, _ := utf8.DecodeRuneInString(s[pos:])
	mask := m.candidates(r, pos)
	for mask != 0 {
		idx := bits.TrailingZeros64(mask)
		mask &= mask - 1
		if end := m.matchElems(m.alts[idx].Elems, s, pos); end >= 0 {
			return end
		}
	}
	return -1
}

func (m *matcher) matchElems(elems []chardata.BadnessElem, s string, pos int) int {
	if len(elems) == 0 {
		return pos
	}
	el := elems[0]
	if pos < len(s) {
		r, size := utf8.DecodeRuneInString(s[pos:])
		if m.classes[el.Class].has(r) {
			if end := m.matchElems(elems[1:], s, pos+size); end >= 0 {
				return end
			}
		}
	}
	if el.Optional {
		return m.matchElems(elems[1:], s, pos)
	}
	return -1
}

func (m *matcher) scan(s string, limit int) int {
	count := 0
	for pos := 0; pos < len(s); {
		if end := m.matchAt(s, pos); end > pos {
			count++
			if limit > 0 && count >= limit {
				return count
			}
			pos = end
			continue
		}
		_, size := utf8.DecodeRuneInString(s[pos:])
		pos += size
	}
	return count
}

func Count(s string) int {
	return load().scan(s, 0)
}

func IsBad(s string) bool {
	return load().scan(s, 1) > 0
}
