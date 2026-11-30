package ftfy_test

import (
	"fmt"
	"strings"

	ftfy "github.com/samirthapa/ftfy-go"
)

func ExampleFixText() {
	fmt.Println(ftfy.FixText("âœ” No problems"))
	fmt.Println(ftfy.FixText("Ã perturber la rÃ©flexion"))
	fmt.Println(ftfy.FixText("&lt;3"))
	// Output:
	// ✔ No problems
	// à perturber la réflexion
	// <3
}

func ExampleFixTextWith() {
	cfg := ftfy.DefaultConfig()
	cfg.UncurlQuotes = false
	cfg.Normalization = ftfy.NFKC
	fmt.Println(ftfy.FixTextWith("“ﬁne” ＬＯＵＤ", cfg))
	// Output: “fine” LOUD
}

func ExampleFixAndExplain() {
	fixed, plan := ftfy.FixAndExplain("sÃ³")
	fmt.Println(fixed, plan)

	other, err := ftfy.ApplyPlan("cafÃ©", plan)
	fmt.Println(other, err)
	// Output:
	// só [encode latin-1 decode utf-8]
	// café <nil>
}

func ExampleIsBad() {
	fmt.Println(ftfy.IsBad("donâ€™t"), ftfy.IsBad("don't"))
	// Output: true false
}

func ExampleFixReader() {
	var sb strings.Builder
	err := ftfy.FixReader(strings.NewReader("cafÃ©\nok\n"), &sb, ftfy.DefaultConfig())
	fmt.Print(sb.String(), err)
	// Output:
	// café
	// ok
	// <nil>
}
