package ftfy

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"testing/iotest"
)

func TestFixReader(t *testing.T) {
	in := "cafÃ©\nclean line\r\nâ€œquotedâ€\n&lt;3 no newline"
	want := FixText(in)

	var out bytes.Buffer
	if err := FixReader(strings.NewReader(in), &out, DefaultConfig()); err != nil {
		t.Fatal(err)
	}
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

func TestFixReaderSmallReads(t *testing.T) {
	in := strings.Repeat("cafÃ© â€œhiâ€\n", 200)
	var out bytes.Buffer
	if err := FixReader(iotest.OneByteReader(strings.NewReader(in)), &out, DefaultConfig()); err != nil {
		t.Fatal(err)
	}
	if out.String() != FixText(in) {
		t.Error("one-byte reads changed the output")
	}
}

func TestFixReaderLongLine(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxDecodeLength = 64
	in := strings.Repeat("héllo wörld ", 100)

	var out bytes.Buffer
	if err := FixReader(strings.NewReader(in), &out, cfg); err != nil {
		t.Fatal(err)
	}
	if out.String() != in {
		t.Error("clean text changed when split into segments")
	}
}

func TestFixReaderStickyHTML(t *testing.T) {
	in := "&lt;3\n<b>tag</b>\n&lt;3\n"
	var out bytes.Buffer
	if err := FixReader(strings.NewReader(in), &out, DefaultConfig()); err != nil {
		t.Fatal(err)
	}
	if want := "<3\n<b>tag</b>\n&lt;3\n"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

func TestFixReaderInvalidUTF8(t *testing.T) {
	err := FixReader(strings.NewReader("ok\n\xff\xfe\n"), &bytes.Buffer{}, DefaultConfig())
	if !errors.Is(err, ErrInvalidUTF8) {
		t.Errorf("err = %v, want ErrInvalidUTF8", err)
	}
}

func TestFixTextSegmentsLongInput(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxDecodeLength = 10
	in := strings.Repeat("日本語のテキスト", 20)
	if got := FixTextWith(in, cfg); got != in {
		t.Error("clean text changed when split into segments")
	}
}
