package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	ftfy "github.com/samirthapa/ftfy-go"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "ftfy:", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	fs := flag.NewFlagSet("ftfy", flag.ContinueOnError)
	output := fs.String("o", "", "write output to `file` instead of stdout")
	noUncurl := fs.Bool("no-uncurl-quotes", false, "keep curly quotes")
	norm := fs.String("normalization", "NFC", "NFC, NFKC, NFD, NFKD or none")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg := ftfy.DefaultConfig()
	cfg.UncurlQuotes = !*noUncurl
	if *norm == "none" {
		cfg.Normalization = ftfy.None
	} else {
		cfg.Normalization = ftfy.Normalization(*norm)
	}

	in := stdin
	if fs.NArg() > 0 {
		f, err := os.Open(fs.Arg(0))
		if err != nil {
			return err
		}
		defer f.Close()
		in = f
	}

	out := stdout
	if *output != "" {
		f, err := os.Create(*output)
		if err != nil {
			return err
		}
		defer f.Close()
		out = f
	}

	return ftfy.FixReader(in, out, cfg)
}
