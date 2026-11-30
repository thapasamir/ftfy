package ftfy

import "errors"

type Step struct {
	Action string
	Param  string
}

type Plan []Step

var ErrNotImplemented = errors.New("ftfy: not implemented")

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
	fixed, _ := FixEncodingAndExplain(s)
	return fixed
}

func FixEncodingAndExplain(s string) (string, Plan) {
	return s, nil
}

func ApplyPlan(s string, plan Plan) (string, error) {
	if len(plan) == 0 {
		return s, nil
	}
	return "", ErrNotImplemented
}

func fixAndExplain(s string, cfg Config) (string, Plan) {
	return s, nil
}
