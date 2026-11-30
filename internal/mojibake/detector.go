// Package mojibake finds and repairs text that was decoded in the wrong encoding.
package mojibake

import (
	"strings"
	"unicode/utf8"

	"github.com/thapasamir/ftfy/internal/chardata"
)

type runeSet map[rune]struct{}

func newRuneSet(s string) runeSet {
	set := make(runeSet, len(s))
	for _, r := range s {
		set[r] = struct{}{}
	}
	return set
}

func (s runeSet) has(r rune) bool {
	_, ok := s[r]
	return ok
}

var (
	first2     = newRuneSet(chardata.Utf8FirstOf2)
	first3     = newRuneSet(chardata.Utf8FirstOf3)
	first4     = newRuneSet(chardata.Utf8FirstOf4)
	continuing = newRuneSet(chardata.Utf8Continuation)
	strict     = newRuneSet(chardata.Utf8ContinuationStrict)
)

func detectorFind(text string) bool {
	_, _, ok := detectorNext(text, 0)
	return ok
}

func detectorReplace(text string, f func(string) string) string {
	var sb strings.Builder
	pos := 0
	for {
		start, end, ok := detectorNext(text, pos)
		if !ok {
			break
		}
		sb.WriteString(text[pos:start])
		sb.WriteString(f(text[start:end]))
		pos = end
	}
	if pos == 0 {
		return text
	}
	sb.WriteString(text[pos:])
	return sb.String()
}

func detectorNext(text string, from int) (start, end int, ok bool) {
	for i := from; i < len(text); {
		_, size := utf8.DecodeRuneInString(text[i:])
		if !followsStrict(text, i) {
			if n := matchGroups(text, i); n > 0 {
				return i, i + n, true
			}
		}
		i += size
	}
	return 0, 0, false
}

func followsStrict(text string, i int) bool {
	if i == 0 {
		return false
	}
	r, _ := utf8.DecodeLastRuneInString(text[:i])
	return strict.has(r)
}

func matchGroups(text string, i int) int {
	total := 0
	for {
		n := matchGroup(text[i+total:])
		if n == 0 {
			return total
		}
		total += n
	}
}

func matchGroup(s string) int {
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		return 0
	}
	for _, alt := range []struct {
		first runeSet
		conts int
	}{{first2, 1}, {first3, 2}, {first4, 3}} {
		if !alt.first.has(r) {
			continue
		}
		pos := size
		matched := true
		for k := 0; k < alt.conts; k++ {
			c, cs := utf8.DecodeRuneInString(s[pos:])
			if cs == 0 || !continuing.has(c) {
				matched = false
				break
			}
			pos += cs
		}
		if matched {
			return pos
		}
	}
	return 0
}
