// Derived from ftfy/bad_codecs/sloppy.py in ftfy 6.3.1 (Apache-2.0).

package codecs

import (
	"errors"
	"fmt"
	"strings"

	"github.com/samirthapa/ftfy-go/internal/chardata"
)

type Charmap struct {
	name    string
	decode  *[256]rune
	encode  map[rune]byte
	invalid [256]bool
}

var registry = buildRegistry()

func buildRegistry() map[string]*Charmap {
	reg := make(map[string]*Charmap, len(chardata.DecodeTables))
	for name, table := range chardata.DecodeTables {
		enc := make(map[rune]byte, 256)
		for b := 0; b < 256; b++ {
			enc[table[b]] = byte(b)
		}
		reg[name] = &Charmap{name: name, decode: table, encode: enc}
	}
	reg["windows-1252"] = strictWindows1252(reg["sloppy-windows-1252"])
	return reg
}

func strictWindows1252(sloppy *Charmap) *Charmap {
	table := *sloppy.decode
	table[0x1a] = 0x1a
	cm := &Charmap{name: "windows-1252", decode: &table, encode: make(map[rune]byte, 256)}
	for _, b := range []byte{0x81, 0x8d, 0x8f, 0x90, 0x9d} {
		cm.invalid[b] = true
	}
	for b := 0; b < 256; b++ {
		if !cm.invalid[b] {
			cm.encode[table[b]] = byte(b)
		}
	}
	return cm
}

func Lookup(name string) (*Charmap, bool) {
	cm, ok := registry[normalize(name)]
	return cm, ok
}

func normalize(name string) string {
	name = strings.ToLower(strings.ReplaceAll(name, "_", "-"))
	switch name {
	case "latin1", "iso-8859-1", "l1":
		return "latin-1"
	case "sloppy-cp1250", "sloppy-cp1251", "sloppy-cp1252", "sloppy-cp1253", "sloppy-cp1254",
		"sloppy-cp1255", "sloppy-cp1256", "sloppy-cp1257", "sloppy-cp1258":
		return "sloppy-windows-" + name[len("sloppy-cp"):]
	case "mac-roman", "macintosh":
		return "macroman"
	}
	return name
}

func (c *Charmap) Name() string { return c.name }

func (c *Charmap) Decode(b []byte) string {
	var sb strings.Builder
	sb.Grow(len(b))
	for _, x := range b {
		sb.WriteRune(c.decode[x])
	}
	return sb.String()
}

var ErrUndefinedByte = errors.New("byte is not defined in this encoding")

func (c *Charmap) DecodeStrict(b []byte) (string, error) {
	var sb strings.Builder
	sb.Grow(len(b))
	for i, x := range b {
		if c.invalid[x] {
			return "", fmt.Errorf("%s: 0x%02x at byte %d: %w", c.name, x, i, ErrUndefinedByte)
		}
		sb.WriteRune(c.decode[x])
	}
	return sb.String(), nil
}

func (c *Charmap) Encode(s string) ([]byte, error) {
	out := make([]byte, 0, len(s))
	for i, r := range s {
		b, ok := c.encode[r]
		if !ok {
			return nil, fmt.Errorf("%s: cannot encode %U at byte %d", c.name, r, i)
		}
		out = append(out, b)
	}
	return out, nil
}

func (c *Charmap) CanEncode(s string) bool {
	for _, r := range s {
		if _, ok := c.encode[r]; !ok {
			return false
		}
	}
	return true
}
