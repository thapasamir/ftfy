package ftfy

import "testing"

func TestNormalizationForms(t *testing.T) {
	for _, n := range []Normalization{NFC, NFD, NFKC, NFKD} {
		if _, ok := n.form(); !ok {
			t.Errorf("%q should be a known form", n)
		}
	}
	if _, ok := None.form(); ok {
		t.Error("None should not map to a form")
	}
	if _, ok := Normalization("bogus").form(); ok {
		t.Error("unknown forms should be ignored")
	}
}

func TestNormalizationApplied(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Normalization = NFD
	if got := FixTextWith("é", cfg); got != "é" {
		t.Errorf("NFD gave %q", got)
	}
	cfg.Normalization = Normalization("bogus")
	if got := FixTextWith("é", cfg); got != "é" {
		t.Errorf("unknown normalization should leave text alone, got %q", got)
	}
}
