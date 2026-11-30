package bytefix

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

func TestAgainstPython(t *testing.T) {
	f, err := os.Open("../../testdata/bytefix.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	fns := map[string]func([]byte) []byte{
		"restore_byte_a0":         RestoreByteA0,
		"replace_lossy_sequences": ReplaceLossySequences,
	}
	sc := bufio.NewScanner(f)
	rows := 0
	for sc.Scan() {
		var row struct{ Fn, In, Out string }
		if err := json.Unmarshal(sc.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		in, _ := hex.DecodeString(row.In)
		want, _ := hex.DecodeString(row.Out)
		if got := fns[row.Fn](in); !bytes.Equal(got, want) {
			t.Errorf("%s(%q) = %q, want %q", row.Fn, in, got, want)
		}
		rows++
	}
	if rows == 0 {
		t.Fatal("no rows")
	}
}
