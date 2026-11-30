package ftfy

import (
	"bufio"
	"encoding/json"
	"os"
	"slices"
	"testing"
)

type encRow struct {
	In   string     `json:"in"`
	Out  string     `json:"out"`
	Plan [][]string `json:"plan"`
}

func loadEncodingRows(t *testing.T) []encRow {
	t.Helper()
	f, err := os.Open("testdata/encoding.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	var rows []encRow
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<20), 1<<20)
	for sc.Scan() {
		var r encRow
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		rows = append(rows, r)
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return rows
}

func planToPairs(p Plan) [][]string {
	out := make([][]string, 0, len(p))
	for _, s := range p {
		out = append(out, []string{s.Op, s.Arg})
	}
	return out
}

func TestFixEncodingAgainstPython(t *testing.T) {
	for _, r := range loadEncodingRows(t) {
		got, plan := FixEncodingAndExplain(r.In)
		if got != r.Out {
			t.Errorf("FixEncoding(%q) = %q, want %q", r.In, got, r.Out)
			continue
		}
		if !slices.EqualFunc(planToPairs(plan), r.Plan, slices.Equal[[]string]) {
			t.Errorf("plan for %q = %v, want %v", r.In, planToPairs(plan), r.Plan)
		}
	}
}

func TestApplyPlanAgainstPython(t *testing.T) {
	for _, r := range loadEncodingRows(t) {
		plan := make(Plan, 0, len(r.Plan))
		for _, p := range r.Plan {
			plan = append(plan, Step{Op: p[0], Arg: p[1]})
		}
		got, err := ApplyPlan(r.In, plan)
		if err != nil {
			t.Errorf("ApplyPlan(%q): %v", r.In, err)
			continue
		}
		if got != r.Out {
			t.Errorf("ApplyPlan(%q) = %q, want %q", r.In, got, r.Out)
		}
	}
}

func steps(pairs ...string) Plan {
	var p Plan
	for i := 0; i < len(pairs); i += 2 {
		p = append(p, Step{Op: pairs[i], Arg: pairs[i+1]})
	}
	return p
}

func TestApplyPlanErrors(t *testing.T) {
	tests := []struct {
		name string
		in   string
		plan Plan
	}{
		{"decode text", "x", steps("decode", "utf-8")},
		{"unknown op", "x", steps("shuffle", "x")},
		{"unknown fn", "x", steps("apply", "nope")},
		{"unencodable", "日本", steps("encode", "latin-1", "decode", "utf-8")},
		{"invalid utf-8", "é", steps("encode", "latin-1", "decode", "utf-8")},
		{"ends in bytes", "x", steps("encode", "latin-1")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ApplyPlan(tt.in, tt.plan); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func FuzzFixEncoding(f *testing.F) {
	for _, r := range []string{"cafÃ©", "â€œquoteâ€\u009d", "Ã  Ã¡", "plain", "âœ” ok"} {
		f.Add(r)
	}
	f.Fuzz(func(t *testing.T, s string) {
		once := FixEncoding(s)
		if twice := FixEncoding(once); twice != once {
			t.Errorf("not stable: %q -> %q -> %q", s, once, twice)
		}
	})
}
