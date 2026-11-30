package ftfy

import "github.com/samirthapa/ftfy-go/internal/mojibake"

type Step = mojibake.Step

type Plan = mojibake.Plan

func FixText(s string) string {
	return FixTextWith(s, DefaultConfig())
}

func FixTextWith(s string, cfg Config) string {
	fixed, _ := fixAndExplain(s, cfg)
	return fixed
}

func FixAndExplain(s string) (string, Plan) {
	return fixAndExplain(s, DefaultConfig())
}

func FixEncoding(s string) string {
	return mojibake.FixEncoding(s, mojibake.DefaultOptions())
}

func FixEncodingAndExplain(s string) (string, Plan) {
	return mojibake.FixEncodingAndExplain(s, mojibake.DefaultOptions())
}

func ApplyPlan(s string, plan Plan) (string, error) {
	return mojibake.ApplyPlan(s, plan)
}

func fixAndExplain(s string, cfg Config) (string, Plan) {
	return s, nil
}
