// Derived from ftfy/__init__.py in ftfy 6.3.1 (Apache-2.0).

package mojibake

import (
	"errors"
	"fmt"

	"github.com/samirthapa/ftfy-go/fixes"
	"github.com/samirthapa/ftfy-go/internal/bytefix"
	"github.com/samirthapa/ftfy-go/internal/codecs"
)

var ErrBadPlan = errors.New("invalid plan")

func ApplyPlan(text string, plan Plan) (string, error) {
	var (
		str     = text
		raw     []byte
		isBytes bool
	)
	for _, step := range plan {
		switch step.Op {
		case "encode":
			if isBytes {
				return "", fmt.Errorf("%w: encode applied to bytes", ErrBadPlan)
			}
			if step.Arg == "utf-8" {
				raw = []byte(str)
			} else {
				cm, ok := codecs.Lookup(step.Arg)
				if !ok {
					return "", &UnknownEncodingError{Name: step.Arg}
				}
				b, err := cm.Encode(str)
				if err != nil {
					return "", err
				}
				raw = b
			}
			isBytes = true
		case "decode":
			if !isBytes {
				return "", fmt.Errorf("%w: decode applied to text", ErrBadPlan)
			}
			s, err := decodeBytes(raw, step.Arg)
			if err != nil {
				return "", err
			}
			str, raw, isBytes = s, nil, false
		case "transcode", "apply":
			switch step.Arg {
			case "restore_byte_a0":
				if !isBytes {
					return "", fmt.Errorf("%w: %s needs bytes", ErrBadPlan, step.Arg)
				}
				raw = bytefix.RestoreByteA0(raw)
			case "replace_lossy_sequences":
				if !isBytes {
					return "", fmt.Errorf("%w: %s needs bytes", ErrBadPlan, step.Arg)
				}
				raw = bytefix.ReplaceLossySequences(raw)
			default:
				fn, ok := textFixer(step.Arg)
				if !ok {
					return "", fmt.Errorf("%w: unknown function %q", ErrBadPlan, step.Arg)
				}
				if isBytes {
					return "", fmt.Errorf("%w: %s needs text", ErrBadPlan, step.Arg)
				}
				str = fn(str)
			}
		default:
			return "", fmt.Errorf("%w: unknown step %q", ErrBadPlan, step.Op)
		}
	}
	if isBytes {
		return "", fmt.Errorf("%w: plan ends with bytes", ErrBadPlan)
	}
	return str, nil
}

func textFixer(name string) (func(string) string, bool) {
	switch name {
	case "decode_inconsistent_utf8":
		return func(s string) string { return DecodeInconsistentUTF8(s, DefaultOptions()) }, true
	case "unescape_html":
		return fixes.UnescapeHTML, true
	case "remove_terminal_escapes":
		return fixes.RemoveTerminalEscapes, true
	case "fix_c1_controls":
		return fixes.FixC1Controls, true
	case "fix_latin_ligatures":
		return fixes.FixLatinLigatures, true
	case "fix_character_width":
		return fixes.FixCharacterWidth, true
	case "uncurl_quotes":
		return fixes.UncurlQuotes, true
	case "fix_line_breaks":
		return fixes.FixLineBreaks, true
	case "fix_surrogates":
		return fixes.FixSurrogates, true
	case "remove_control_chars":
		return fixes.RemoveControlChars, true
	}
	return nil, false
}
