// Command ftfy fixes broken Unicode text in a file or standard input.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/thapasamir/ftfy"
	"github.com/thapasamir/ftfy/internal/codecs"
)

const usage = `usage: ftfy [flags] [file]

Fixes mojibake and other broken Unicode in a file or standard input.

flags:
`

type options struct {
	output           string
	encoding         string
	normalization    string
	preserveEntities bool
	noUncurl         bool
	explain          bool
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stderr, "ftfy:", err)
		}
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) (err error) {
	var opt options
	fs := flag.NewFlagSet("ftfy", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		_, _ = fmt.Fprint(stderr, usage)
		fs.PrintDefaults()
	}
	fs.StringVar(&opt.output, "o", "", "write output to `file` instead of stdout")
	fs.StringVar(&opt.encoding, "e", "utf-8", "`encoding` of the input")
	fs.StringVar(&opt.normalization, "normalization", "NFC", "NFC, NFKC, NFD, NFKD or none")
	fs.BoolVar(&opt.preserveEntities, "preserve-entities", false, "leave HTML entities as they are")
	fs.BoolVar(&opt.noUncurl, "no-uncurl-quotes", false, "keep curly quotes")
	fs.BoolVar(&opt.explain, "explain", false, "print the steps taken for each changed line instead of the fixed text")

	var files []string
	for {
		if err := fs.Parse(args); err != nil {
			return err
		}
		if fs.NArg() == 0 {
			break
		}
		files = append(files, fs.Arg(0))
		args = fs.Args()[1:]
	}
	if len(files) > 1 {
		return errors.New("only one input file is supported")
	}

	cfg, err := buildConfig(opt)
	if err != nil {
		return err
	}

	in := stdin
	input := "-"
	if len(files) == 1 && files[0] != "-" {
		input = files[0]
		f, err := os.Open(input)
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		in = f
	}

	in, err = decodingReader(in, opt.encoding)
	if err != nil {
		return err
	}

	out := stdout
	if opt.output != "" && opt.output != "-" {
		if input != "-" && sameFile(input, opt.output) {
			return errors.New("can't read and write the same file; output to a new file instead")
		}
		f, err := os.Create(opt.output)
		if err != nil {
			return err
		}
		defer func() {
			if cerr := f.Close(); cerr != nil && err == nil {
				err = cerr
			}
		}()
		out = f
	}

	if opt.explain {
		return explain(in, out, cfg)
	}
	return ftfy.FixReader(in, out, cfg)
}

func buildConfig(opt options) (ftfy.Config, error) {
	cfg := ftfy.DefaultConfig()
	cfg.UncurlQuotes = !opt.noUncurl
	if opt.preserveEntities {
		cfg.UnescapeHTML = ftfy.Never
	}
	switch strings.ToLower(opt.normalization) {
	case "none":
		cfg.Normalization = ftfy.None
	case "nfc", "nfkc", "nfd", "nfkd":
		cfg.Normalization = ftfy.Normalization(strings.ToUpper(opt.normalization))
	default:
		return cfg, fmt.Errorf("unknown normalization %q", opt.normalization)
	}
	return cfg, nil
}

func explain(in io.Reader, out io.Writer, cfg ftfy.Config) error {
	br := bufio.NewReader(in)
	bw := bufio.NewWriter(out)
	for n := 1; ; n++ {
		line, err := br.ReadString('\n')
		if line != "" {
			if !utf8.ValidString(line) {
				return fmt.Errorf("line %d: %w", n, ftfy.ErrInvalidUTF8)
			}
			if _, plan := ftfy.FixTextAndExplain(line, cfg); len(plan) > 0 {
				steps := make([]string, len(plan))
				for i, s := range plan {
					steps[i] = s.String()
				}
				_, _ = fmt.Fprintf(bw, "line %d: %s\n", n, strings.Join(steps, ", "))
			}
		}
		if err == io.EOF {
			return bw.Flush()
		}
		if err != nil {
			return err
		}
	}
}

func sameFile(a, b string) bool {
	pa, errA := filepath.EvalSymlinks(a)
	pb, errB := filepath.EvalSymlinks(b)
	if errA != nil || errB != nil {
		return filepath.Clean(a) == filepath.Clean(b)
	}
	return pa == pb
}

func decodingReader(r io.Reader, encoding string) (io.Reader, error) {
	switch strings.ToLower(encoding) {
	case "utf-8", "utf8":
		return r, nil
	}
	cm, ok := codecs.Lookup(encoding)
	if !ok {
		return nil, fmt.Errorf("unknown encoding %q", encoding)
	}
	return &charmapReader{r: r, cm: cm}, nil
}

type charmapReader struct {
	r       io.Reader
	cm      *codecs.Charmap
	pending []byte
}

func (c *charmapReader) Read(p []byte) (int, error) {
	for len(c.pending) == 0 {
		buf := make([]byte, 4096)
		n, err := c.r.Read(buf)
		if n > 0 {
			s, derr := c.cm.DecodeStrict(buf[:n])
			if derr != nil {
				return 0, derr
			}
			c.pending = []byte(s)
		}
		if err != nil {
			if len(c.pending) == 0 {
				return 0, err
			}
			break
		}
	}
	n := copy(p, c.pending)
	c.pending = c.pending[n:]
	return n, nil
}
