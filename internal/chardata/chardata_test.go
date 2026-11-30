package chardata

import (
	"strings"
	"testing"
)

func TestCharmapEncodingsHaveTables(t *testing.T) {
	for _, name := range CharmapEncodings {
		if DecodeTables[name] == nil {
			t.Errorf("no decode table for %q", name)
		}
	}
}

func TestKnownEntries(t *testing.T) {
	if got := DecodeTables["sloppy-windows-1252"][0x93]; got != 0x201c {
		t.Errorf("windows-1252 0x93 = %U, want U+201C", got)
	}
	if got := Ligatures[0xfb01]; got != "fi" {
		t.Errorf("ligature U+FB01 = %q, want fi", got)
	}
	if got := WidthMap[0xff21]; got != "A" {
		t.Errorf("width U+FF21 = %q, want A", got)
	}
	if got := WidthMap[0x3000]; got != " " {
		t.Errorf("width U+3000 = %q, want space", got)
	}
	if got := HTMLEntities["&lt;"]; got != "<" {
		t.Errorf("&lt; = %q, want <", got)
	}
	if got := HTMLEntities["&NTILDE;"]; got != "Ñ" {
		t.Errorf("&NTILDE; = %q, want Ñ", got)
	}
}

func TestClues(t *testing.T) {
	for name, s := range map[string]string{
		"first2": Utf8FirstOf2, "first3": Utf8FirstOf3, "first4": Utf8FirstOf4,
		"cont": Utf8Continuation, "strict": Utf8ContinuationStrict,
	} {
		if strings.TrimSpace(s) == "" {
			t.Errorf("clue set %s is empty", name)
		}
	}
	if !strings.ContainsRune(Utf8FirstOf2, 'Ã') {
		t.Error("Ã should start a two-byte sequence")
	}
}
