package ftfy

import "github.com/samirthapa/ftfy-go/internal/mojibake"

// Step is one action in a Plan: an encode, decode, transcode, apply or normalize.
type Step = mojibake.Step

// Plan lists the steps taken to fix a piece of text.
type Plan = mojibake.Plan

// FixEncoding repairs mojibake and applies no other fix.
func FixEncoding(s string) string {
	return mojibake.FixEncoding(s, mojibake.DefaultOptions())
}

// FixEncodingAndExplain is FixEncoding that also returns the steps it took.
func FixEncodingAndExplain(s string) (string, Plan) {
	return mojibake.FixEncodingAndExplain(s, mojibake.DefaultOptions())
}

// ApplyPlan replays a plan from FixAndExplain on other text.
func ApplyPlan(s string, plan Plan) (string, error) {
	return mojibake.ApplyPlan(s, plan)
}
