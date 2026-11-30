package ftfy_test

import (
	"fmt"

	ftfy "github.com/samirthapa/ftfy-go"
)

func ExampleFixText() {
	fmt.Println(ftfy.FixText("hello"))
	// Output: hello
}
