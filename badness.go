package ftfy

import "github.com/samirthapa/ftfy-go/internal/badness"

func Badness(s string) int {
	return badness.Count(s)
}

func IsBad(s string) bool {
	return badness.IsBad(s)
}
