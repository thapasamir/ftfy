package ftfy

import (
	"bufio"
	"encoding/json"
	"os"
	"testing"
)

type refCase struct {
	Src  string     `json:"src"`
	In   string     `json:"in"`
	Out  string     `json:"out"`
	Plan [][]string `json:"plan"`
}

func TestParity(t *testing.T) {
	if os.Getenv("FTFY_PARITY") == "" {
		t.Skip("set FTFY_PARITY=1 to compare against Python ftfy output")
	}

	f, err := os.Open("testdata/reference.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<20), 1<<20)
	for sc.Scan() {
		var c refCase
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		t.Run(c.Src+"/"+c.In, func(t *testing.T) {
			if got := FixText(c.In); got != c.Out {
				t.Errorf("FixText(%q) = %q, want %q", c.In, got, c.Out)
			}
		})
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
}
