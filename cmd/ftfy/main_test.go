package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runCLI(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	var out, errBuf bytes.Buffer
	err := run(args, strings.NewReader(stdin), &out, &errBuf)
	return out.String(), err
}

func TestStdin(t *testing.T) {
	got, err := runCLI(t, "cafÃ©\n&lt;3\n")
	if err != nil {
		t.Fatal(err)
	}
	if want := "café\n<3\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestFileAndOutputFlags(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "broken.txt")
	out := filepath.Join(dir, "fixed.txt")
	if err := os.WriteFile(in, []byte("â€œhiâ€\u009d\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := runCLI(t, "", in, "-o", out); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(out)
	if want := "\"hi\"\n"; string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSameFileRefused(t *testing.T) {
	in := filepath.Join(t.TempDir(), "a.txt")
	if err := os.WriteFile(in, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := runCLI(t, "", in, "-o", in); err == nil {
		t.Error("expected an error when input and output are the same file")
	}
}

func TestNoUncurlAndNormalization(t *testing.T) {
	got, err := runCLI(t, "“q” ﬁ\n", "--no-uncurl-quotes", "-normalization", "NFKC")
	if err != nil {
		t.Fatal(err)
	}
	if want := "“q” fi\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPreserveEntities(t *testing.T) {
	got, err := runCLI(t, "&lt;3\n", "-preserve-entities")
	if err != nil {
		t.Fatal(err)
	}
	if got != "&lt;3\n" {
		t.Errorf("got %q", got)
	}
}

func TestInputEncoding(t *testing.T) {
	got, err := runCLI(t, "caf\xe9\n", "-e", "latin-1")
	if err != nil {
		t.Fatal(err)
	}
	if want := "café\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestExplain(t *testing.T) {
	got, err := runCLI(t, "fine\nsÃ³\n", "--explain")
	if err != nil {
		t.Fatal(err)
	}
	if want := "line 2: encode latin-1, decode utf-8\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestFileBeforeFlags(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in.txt")
	if err := os.WriteFile(in, []byte("cafÃ©\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := runCLI(t, "", in, "-normalization", "none")
	if err != nil {
		t.Fatal(err)
	}
	if got != "café\n" {
		t.Errorf("got %q", got)
	}
}

func TestBadArguments(t *testing.T) {
	for _, args := range [][]string{
		{"-normalization", "bogus"},
		{"-e", "nope"},
		{"a.txt", "b.txt"},
	} {
		if _, err := runCLI(t, "x", args...); err == nil {
			t.Errorf("run(%v) should fail", args)
		}
	}
}

func TestUpstreamFaceFile(t *testing.T) {
	const face = "../../testdata/upstream/face.txt"
	const want = "┒(⌣˛⌣)┎\n"

	got, err := runCLI(t, "", face)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("default: got %q, want %q", got, want)
	}

	got, err = runCLI(t, "", "-e", "sloppy-windows-1252", face)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("sloppy-windows-1252: got %q, want %q", got, want)
	}

	if _, err := runCLI(t, "", "-e", "windows-1252", face); err == nil {
		t.Error("strict windows-1252 should fail on byte 0x9d")
	}
}
