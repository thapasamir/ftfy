package ftfy

import (
	"bufio"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

type syntheticRow struct {
	Kind string     `json:"kind"`
	In   string     `json:"in"`
	Text string     `json:"text"`
	Out  string     `json:"out"`
	Plan [][]string `json:"plan"`
}

func TestSyntheticAgainstPython(t *testing.T) {
	f, err := os.Open("testdata/synthetic.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<20), 1<<20)
	var total, bad int
	failures := map[string]int{}
	for sc.Scan() {
		var r syntheticRow
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		total++

		ok := true
		if got := FixText(r.In); got != r.Text {
			ok = false
			if bad < 15 {
				t.Errorf("[%s] FixText(%q) = %q, want %q", r.Kind, r.In, got, r.Text)
			}
		}
		out, plan := FixAndExplain(r.In)
		if out != r.Out || !slices.EqualFunc(planToPairs(plan), r.Plan, slices.Equal[[]string]) {
			ok = false
			if bad < 15 {
				t.Errorf("[%s] FixAndExplain(%q) = %q %v, want %q %v", r.Kind, r.In, out, planToPairs(plan), r.Out, r.Plan)
			}
		}
		if !ok {
			bad++
			failures[r.Kind]++
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if total == 0 {
		t.Fatal("no rows")
	}
	if bad > 0 {
		t.Fatalf("%d of %d rows differ from Python; by kind: %v", bad, total, failures)
	}
}

func TestCleanTextUntouched(t *testing.T) {
	data, err := os.ReadFile("testdata/corpus/multilingual.txt")
	if err != nil {
		t.Fatal(err)
	}

	cfg := DefaultConfig()
	cfg.UncurlQuotes = false
	cfg.FixCharacterWidth = false

	for _, line := range strings.Split(string(data), "\n") {
		// Python ftfy also reads a lone leading "Ã " as mojibake for "à "
		if line == "" || strings.HasPrefix(line, "Ã is") {
			continue
		}
		if got := FixTextWith(line, cfg); got != line {
			t.Errorf("clean text changed: %q -> %q", line, got)
		}
	}
}
