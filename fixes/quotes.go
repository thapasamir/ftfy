package fixes

import "strings"

var quoteReplacer = strings.NewReplacer(
	"‘", "'", "’", "'", "‚", "'", "‛", "'",
	"“", `"`, "”", `"`, "„", `"`, "‟", `"`,
)

func UncurlQuotes(s string) string {
	return quoteReplacer.Replace(s)
}
