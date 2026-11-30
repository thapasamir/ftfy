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
			case "decode_inconsistent_utf8", "unescape_html", "remove_terminal_escapes", "fix_c1_controls":
				if isBytes {
					return "", fmt.Errorf("%w: %s needs text", ErrBadPlan, step.Arg)
				}
				str = applyTextFixer(step.Arg, str)
			default:
				return "", fmt.Errorf("%w: unknown function %q", ErrBadPlan, step.Arg)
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

func applyTextFixer(name, s string) string {
	switch name {
	case "decode_inconsistent_utf8":
		return DecodeInconsistentUTF8(s, DefaultOptions())
	case "unescape_html":
		return fixes.UnescapeHTML(s)
	case "remove_terminal_escapes":
		return fixes.RemoveTerminalEscapes(s)
	default:
		return fixes.FixC1Controls(s)
	}
}
