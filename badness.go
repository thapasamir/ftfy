package ftfy

import "github.com/samirthapa/ftfy-go/internal/badness"

// Badness counts the unlikely character sequences in s. Zero means it looks clean.
func Badness(s string) int {
	return badness.Count(s)
}

// IsBad reports whether s looks like it contains mojibake.
func IsBad(s string) bool {
	return badness.IsBad(s)
}
