package ftfy

import "github.com/samirthapa/ftfy-go/internal/mojibake"

type Step = mojibake.Step

type Plan = mojibake.Plan

func FixEncoding(s string) string {
	return mojibake.FixEncoding(s, mojibake.DefaultOptions())
}

func FixEncodingAndExplain(s string) (string, Plan) {
	return mojibake.FixEncodingAndExplain(s, mojibake.DefaultOptions())
}

func ApplyPlan(s string, plan Plan) (string, error) {
	return mojibake.ApplyPlan(s, plan)
}
