package badness

import (
	"regexp"
	"sync"

	"github.com/samirthapa/ftfy-go/internal/chardata"
)

var pattern = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(chardata.BadnessPattern)
})

func Count(s string) int {
	return len(pattern().FindAllStringIndex(s, -1))
}

func IsBad(s string) bool {
	return pattern().MatchString(s)
}
