package ftfy

import (
	"golang.org/x/text/unicode/norm"

	"github.com/thapasamir/ftfy/internal/mojibake"
)

// Normalization is a Unicode normalization form. None turns normalization off.
type Normalization string

// Supported normalization forms.
const (
	NFC  Normalization = "NFC"
	NFKC Normalization = "NFKC"
	NFD  Normalization = "NFD"
	NFKD Normalization = "NFKD"
	None Normalization = ""
)

func (n Normalization) form() (norm.Form, bool) {
	switch n {
	case NFC:
		return norm.NFC, true
	case NFKC:
		return norm.NFKC, true
	case NFD:
		return norm.NFD, true
	case NFKD:
		return norm.NFKD, true
	}
	return 0, false
}

// Tristate is a setting that can be automatic, always on or always off.
type Tristate int

// Values for Tristate settings.
const (
	Auto Tristate = iota
	Always
	Never
)

// Config selects which fixes FixTextWith applies. Start from DefaultConfig.
type Config struct {
	UnescapeHTML           Tristate
	RemoveTerminalEscapes  bool
	FixEncoding            bool
	RestoreByteA0          bool
	ReplaceLossySequences  bool
	DecodeInconsistentUTF8 bool
	FixC1Controls          bool
	FixLatinLigatures      bool
	FixCharacterWidth      bool
	UncurlQuotes           bool
	FixLineBreaks          bool
	FixSurrogates          bool
	RemoveControlChars     bool
	Normalization          Normalization
	MaxDecodeLength        int
}

// DefaultConfig returns the settings FixText uses.
func DefaultConfig() Config {
	return Config{
		UnescapeHTML:           Auto,
		RemoveTerminalEscapes:  true,
		FixEncoding:            true,
		RestoreByteA0:          true,
		ReplaceLossySequences:  true,
		DecodeInconsistentUTF8: true,
		FixC1Controls:          true,
		FixLatinLigatures:      true,
		FixCharacterWidth:      true,
		UncurlQuotes:           true,
		FixLineBreaks:          true,
		FixSurrogates:          true,
		RemoveControlChars:     true,
		Normalization:          NFC,
		MaxDecodeLength:        1_000_000,
	}
}

func (c Config) mojibakeOptions() mojibake.Options {
	return mojibake.Options{
		RestoreByteA0:          c.RestoreByteA0,
		ReplaceLossySequences:  c.ReplaceLossySequences,
		DecodeInconsistentUTF8: c.DecodeInconsistentUTF8,
		FixC1Controls:          c.FixC1Controls,
	}
}
