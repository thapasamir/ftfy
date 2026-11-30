package ftfy

import (
	"bufio"
	"encoding/json"
	"os"
	"testing"
)

func TestBadnessAgainstPython(t *testing.T) {
	f, err := os.Open("testdata/fixers.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<20), 1<<20)
	checked := 0
	for sc.Scan() {
		var row struct {
			Fn string `json:"fn"`
			In string `json:"in"`
			N  int    `json:"n"`
		}
		if err := json.Unmarshal(sc.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		if row.Fn != "badness" {
			continue
		}
		checked++
		if got := Badness(row.In); got != row.N {
			t.Errorf("Badness(%q) = %d, want %d", row.In, got, row.N)
		}
		if got := IsBad(row.In); got != (row.N > 0) {
			t.Errorf("IsBad(%q) = %v, want %v", row.In, got, row.N > 0)
		}
	}
	if checked == 0 {
		t.Fatal("no badness rows found")
	}
}
