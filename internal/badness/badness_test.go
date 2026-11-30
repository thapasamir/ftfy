package badness

import (
	"math/rand"
	"regexp"
	"testing"

	"github.com/samirthapa/ftfy-go/internal/chardata"
)

func alphabet() []rune {
	seen := map[rune]bool{}
	for r := rune(0x20); r < 0x7f; r++ {
		seen[r] = true
	}
	for _, r := range "\t\n\r  　_\x00" {
		seen[r] = true
	}
	for _, rs := range chardata.BadnessClasses {
		size := 0
		for i := 0; i < len(rs); i += 2 {
			size += int(rs[i+1]-rs[i]) + 1
		}
		if size > 2000 {
			continue
		}
		for i := 0; i < len(rs); i += 2 {
			for r := rs[i]; r <= rs[i+1]; r++ {
				seen[r] = true
			}
		}
	}
	for _, r := range "日本語ёжАБВ٣௧" {
		seen[r] = true
	}
	out := make([]rune, 0, len(seen))
	for r := range seen {
		out = append(out, r)
	}
	return out
}

func TestMatcherAgreesWithRegexp(t *testing.T) {
	re := regexp.MustCompile(chardata.BadnessPattern)
	letters := alphabet()
	rng := rand.New(rand.NewSource(1))

	n := 400000
	if testing.Short() {
		n = 20000
	}
	buf := make([]rune, 0, 12)
	for i := 0; i < n; i++ {
		buf = buf[:0]
		for k, l := 0, 1+rng.Intn(10); k < l; k++ {
			if rng.Intn(3) == 0 {
				buf = append(buf, rune('a'+rng.Intn(26)))
			} else {
				buf = append(buf, letters[rng.Intn(len(letters))])
			}
		}
		s := string(buf)
		want := len(re.FindAllStringIndex(s, -1))
		if got := Count(s); got != want {
			t.Fatalf("Count(%q) = %d, regexp says %d", s, got, want)
		}
		if got := IsBad(s); got != (want > 0) {
			t.Fatalf("IsBad(%q) = %v, regexp says %v", s, got, want > 0)
		}
	}
}

func TestInvalidUTF8(t *testing.T) {
	re := regexp.MustCompile(chardata.BadnessPattern)
	for _, s := range []string{"\xff", "a\xffb", "Ã\xff", "\xc3", "ok\x80\x80"} {
		if got, want := Count(s), len(re.FindAllStringIndex(s, -1)); got != want {
			t.Errorf("Count(%q) = %d, regexp says %d", s, got, want)
		}
	}
}
