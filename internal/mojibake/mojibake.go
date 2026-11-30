// Derived from ftfy/__init__.py in ftfy 6.3.1 (Apache-2.0).

package mojibake

import (
	"bytes"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/samirthapa/ftfy-go/fixes"
	"github.com/samirthapa/ftfy-go/internal/badness"
	"github.com/samirthapa/ftfy-go/internal/bytefix"
	"github.com/samirthapa/ftfy-go/internal/chardata"
	"github.com/samirthapa/ftfy-go/internal/codecs"
)

type Step struct {
	Op  string
	Arg string
}

func (s Step) String() string { return s.Op + " " + s.Arg }

type Plan []Step

type Options struct {
	RestoreByteA0          bool
	ReplaceLossySequences  bool
	DecodeInconsistentUTF8 bool
	FixC1Controls          bool
}

func DefaultOptions() Options {
	return Options{
		RestoreByteA0:          true,
		ReplaceLossySequences:  true,
		DecodeInconsistentUTF8: true,
		FixC1Controls:          true,
	}
}

var charmaps = sync.OnceValue(func() []*codecs.Charmap {
	out := make([]*codecs.Charmap, 0, len(chardata.CharmapEncodings))
	for _, name := range chardata.CharmapEncodings {
		cm, ok := codecs.Lookup(name)
		if !ok {
			panic("mojibake: missing codec " + name)
		}
		out = append(out, cm)
	}
	return out
})

func FixEncoding(text string, opt Options) string {
	fixed, _ := FixEncodingAndExplain(text, opt)
	return fixed
}

func FixEncodingAndExplain(text string, opt Options) (string, Plan) {
	if !utf8.ValidString(text) {
		return text, nil
	}
	var plan Plan
	for {
		next, steps := fixOneStep(text, opt)
		plan = append(plan, steps...)
		if next == text {
			return text, plan
		}
		text = next
	}
}

func fixOneStep(text string, opt Options) (string, Plan) {
	if text == "" || isASCII(text) || !badness.IsBad(text) {
		return text, nil
	}

	latin1Possible := false
	for _, cm := range charmaps() {
		if !cm.CanEncode(text) {
			continue
		}
		if cm.Name() == "latin-1" {
			latin1Possible = true
		}
		encoded, err := cm.Encode(text)
		if err != nil {
			continue
		}
		steps := Plan{{"encode", cm.Name()}}

		if opt.RestoreByteA0 && cm.Name() != "macroman" && bytefix.AlteredUTF8(encoded) {
			if replaced := bytefix.RestoreByteA0(encoded); !bytes.Equal(replaced, encoded) {
				steps = append(steps, Step{"transcode", "restore_byte_a0"})
				encoded = replaced
			}
		}
		if opt.ReplaceLossySequences && strings.HasPrefix(cm.Name(), "sloppy") {
			if replaced := bytefix.ReplaceLossySequences(encoded); !bytes.Equal(replaced, encoded) {
				steps = append(steps, Step{"transcode", "replace_lossy_sequences"})
				encoded = replaced
			}
		}

		decoding := "utf-8"
		if bytes.IndexByte(encoded, 0xed) >= 0 || bytes.IndexByte(encoded, 0xc0) >= 0 {
			decoding = "utf-8-variants"
		}
		fixed, err := decodeBytes(encoded, decoding)
		if err != nil {
			continue
		}
		return fixed, append(steps, Step{"decode", decoding})
	}

	if opt.DecodeInconsistentUTF8 && detectorFind(text) {
		if fixed := DecodeInconsistentUTF8(text, opt); fixed != text {
			return fixed, Plan{{"apply", "decode_inconsistent_utf8"}}
		}
	}

	if latin1Possible {
		if fixed, err := latin1AsWindows1252(text); err == nil && fixed != text {
			return fixed, Plan{{"encode", "latin-1"}, {"decode", "windows-1252"}}
		}
	}

	if opt.FixC1Controls && hasC1(text) {
		return fixes.FixC1Controls(text), Plan{{"transcode", "fix_c1_controls"}}
	}
	return text, nil
}

func DecodeInconsistentUTF8(text string, opt Options) string {
	return detectorReplace(text, func(sub string) string {
		if len(sub) < len(text) && badness.IsBad(sub) {
			return FixEncoding(sub, opt)
		}
		return sub
	})
}

func latin1AsWindows1252(text string) (string, error) {
	cm, _ := codecs.Lookup("latin-1")
	b, err := cm.Encode(text)
	if err != nil {
		return "", err
	}
	return decodeBytes(b, "windows-1252")
}

func decodeBytes(b []byte, encoding string) (string, error) {
	switch encoding {
	case "utf-8":
		if !utf8.Valid(b) {
			return "", codecs.ErrInvalidUTF8
		}
		return string(b), nil
	case "utf-8-variants":
		return codecs.DecodeUTF8Variants(b)
	}
	cm, ok := codecs.Lookup(encoding)
	if !ok {
		return "", &UnknownEncodingError{Name: encoding}
	}
	return cm.DecodeStrict(b)
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

func hasC1(s string) bool {
	for _, r := range s {
		if r >= 0x80 && r <= 0x9f {
			return true
		}
	}
	return false
}

type UnknownEncodingError struct{ Name string }

func (e *UnknownEncodingError) Error() string { return "unknown encoding: " + e.Name }
