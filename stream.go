// Derived from ftfy/__init__.py in ftfy 6.3.1 (Apache-2.0).

package ftfy

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// ErrInvalidUTF8 is returned by FixReader when its input is not valid UTF-8.
var ErrInvalidUTF8 = errors.New("ftfy: input is not valid UTF-8")

// FixReader fixes text from r and writes it to w, one segment at a time.
func FixReader(r io.Reader, w io.Writer, cfg Config) error {
	maxLen := cfg.MaxDecodeLength
	if maxLen <= 0 {
		maxLen = DefaultConfig().MaxDecodeLength
	}

	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64<<10), maxLen+utf8.UTFMax+1)
	sc.Split(splitSegments(maxLen))

	bw := bufio.NewWriter(w)
	offset := 0
	for sc.Scan() {
		seg := sc.Bytes()
		if !utf8.Valid(seg) {
			return fmt.Errorf("%w (segment starting at byte %d)", ErrInvalidUTF8, offset)
		}
		offset += len(seg)

		text := string(seg)
		if cfg.UnescapeHTML == Auto && strings.Contains(text, "<") {
			cfg.UnescapeHTML = Never
		}
		fixed, _ := fixSegment(text, cfg, false)
		if _, err := bw.WriteString(fixed); err != nil {
			return err
		}
	}
	if err := sc.Err(); err != nil {
		return err
	}
	return bw.Flush()
}

func splitSegments(maxLen int) bufio.SplitFunc {
	return func(data []byte, atEOF bool) (int, []byte, error) {
		if atEOF && len(data) == 0 {
			return 0, nil, nil
		}
		if i := bytes.IndexByte(data, '\n'); i >= 0 && i < maxLen {
			return i + 1, data[:i+1], nil
		}
		if len(data) > maxLen {
			cut := maxLen
			for cut > 0 && !utf8.RuneStart(data[cut]) {
				cut--
			}
			if cut == 0 {
				cut = maxLen
			}
			return cut, data[:cut], nil
		}
		if atEOF {
			return len(data), data, nil
		}
		return 0, nil, nil
	}
}
