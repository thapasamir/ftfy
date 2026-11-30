package ftfy

type Normalization string

const (
	NFC  Normalization = "NFC"
	NFKC Normalization = "NFKC"
	NFD  Normalization = "NFD"
	NFKD Normalization = "NFKD"
	None Normalization = ""
)

type Tristate int

const (
	Auto Tristate = iota
	Always
	Never
)

type Config struct {
	UncurlQuotes           bool
	FixLatinLigatures      bool
	FixCharacterWidth      bool
	FixLineBreaks          bool
	FixSurrogates          bool
	RemoveTerminalEscape   bool
	RemoveControlChars     bool
	FixEncoding            bool
	RestoreByteA0          bool
	ReplaceLossySequences  bool
	DecodeInconsistentUTF8 bool
	FixC1Controls          bool
	Normalization          Normalization
	UnescapeHTML           Tristate
}

func DefaultConfig() Config {
	return Config{
		UncurlQuotes:           true,
		FixLatinLigatures:      true,
		FixCharacterWidth:      true,
		FixLineBreaks:          true,
		FixSurrogates:          true,
		RemoveTerminalEscape:   true,
		RemoveControlChars:     true,
		FixEncoding:            true,
		RestoreByteA0:          true,
		ReplaceLossySequences:  true,
		DecodeInconsistentUTF8: true,
		FixC1Controls:          true,
		Normalization:          NFC,
		UnescapeHTML:           Auto,
	}
}
