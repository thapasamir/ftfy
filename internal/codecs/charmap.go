package codecs

import (
	"fmt"
	"strings"

	"github.com/samirthapa/ftfy-go/internal/chardata"
)

type Charmap struct {
	name   string
	decode *[256]rune
	encode map[rune]byte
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
	return reg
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
