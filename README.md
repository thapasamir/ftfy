<p align="center">
  <img src="docs/gopher.svg" alt="ftfy gopher" width="180">
</p>

<h1 align="center">ftfy</h1>

<p align="center">
  <a href="https://pkg.go.dev/github.com/thapasamir/ftfy"><img src="https://pkg.go.dev/badge/github.com/thapasamir/ftfy.svg" alt="Go Reference"></a>
  <a href="https://github.com/thapasamir/ftfy/actions/workflows/ci.yml"><img src="https://github.com/thapasamir/ftfy/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-blue.svg" alt="License"></a>
</p>

<p align="center">Fixes broken Unicode text in Go. One call turns <code>donâ€™t</code> back into <code>don't</code>.</p>

```go
fmt.Println(ftfy.FixText("âœ” No problems"))
// ✔ No problems
```

When text is saved in one encoding and read in another, you get mojibake: `cafÃ©` instead of `café`. It turns up in scraped pages, CSV exports, old databases and logs. Fixing it by hand means knowing which encodings were mixed up, and text is often damaged more than once.

`FixText` checks whether text looks broken, undoes the damage when it is confident, and leaves clean text alone.

| Before | After |
| --- | --- |
| `donâ€™t` | `don't` |
| `cafÃ©` | `café` |
| `â€œquotesâ€` | `"quotes"` |
| `Ã perturber la rÃ©flexion` | `à perturber la réflexion` |
| `Ð¿Ñ€Ð¸Ð²ÐµÑ‚` | `привет` |
| `&lt;3` | `<3` |
| `ＬＯＵＤ　ＮＯＩＳＥＳ` | `LOUD NOISES` |
| `ﬁne` | `fine` |

It repairs text that was already decoded wrongly. It does not guess the encoding of raw bytes.

## Install

```sh
go get github.com/thapasamir/ftfy
```

For the command line tool:

```sh
go install github.com/thapasamir/ftfy/cmd/ftfy@latest
```

Needs Go 1.22 or newer. The only dependency is `golang.org/x/text`, used for normalization.

## Usage

```go
package main

import (
	"fmt"

	"github.com/thapasamir/ftfy"
)

func main() {
	fmt.Println(ftfy.FixText("Ã perturber la rÃ©flexion"))
	// à perturber la réflexion
}
```

### Configuration

Every fix can be switched on or off.

```go
cfg := ftfy.DefaultConfig()
cfg.UncurlQuotes = false       // keep curly quotes
cfg.Normalization = ftfy.NFKC  // NFC (default), NFKC, NFD, NFKD or None
cfg.UnescapeHTML = ftfy.Auto   // Auto (default), Always or Never

fixed := ftfy.FixTextWith(s, cfg)
```

With `Auto`, HTML entities such as `&lt;3` are decoded unless the text contains a `<`, which usually means it is real HTML.

### Explain and replay

`FixAndExplain` returns the steps it took. You can replay them on other text that was broken the same way, which is much faster than detecting the damage again.

```go
fixed, plan := ftfy.FixAndExplain("sÃ³")
// fixed = "só"
// plan  = [encode latin-1, decode utf-8]

other, err := ftfy.ApplyPlan("cafÃ©", plan)
// other = "café"
```

### Large inputs

`FixReader` streams from any `io.Reader` and keeps memory bounded.

```go
err := ftfy.FixReader(in, out, ftfy.DefaultConfig())
```

### Functions

| Function | Purpose |
| --- | --- |
| `FixText(s)` | Fix text with the default settings |
| `FixTextWith(s, cfg)` | Fix text with your own settings |
| `FixAndExplain(s)` | Fix a single segment and return the steps taken |
| `FixEncoding(s)` | Mojibake repair only, no other fixes |
| `ApplyPlan(s, plan)` | Replay a plan on other text |
| `IsBad(s)` / `Badness(s)` | Does this look like mojibake, and how much |
| `FixReader(r, w, cfg)` | Stream from a reader to a writer |

The `fixes` package exposes each fixer on its own, for example `fixes.UncurlQuotes`, `fixes.UnescapeHTML` and `fixes.FixSurrogates`.

## Command line

```sh
ftfy broken.txt -o fixed.txt          # fix a file
cat export.csv | ftfy > clean.csv     # fix stdin
ftfy --explain broken.txt             # show what was done to each line
ftfy -e latin-1 old-file.txt          # read input in a given encoding
ftfy --no-uncurl-quotes -normalization NFKC input.txt
ftfy --preserve-entities page.html    # leave &amp; and friends alone
```

## How it works

`FixText` splits the input into lines and runs a pipeline of small fixers on each one: HTML entities, mojibake, C1 controls, ligatures, character width, curly quotes, line breaks, surrogates, terminal escapes, control characters and normalization. It repeats until a pass changes nothing, so fixing already fixed text returns it unchanged.

The mojibake step tries to re-encode the text in each single-byte encoding that real software confuses with UTF-8, then decodes the bytes as UTF-8. It keeps the result only when the text looked broken to start with. Plain ASCII skips the pipeline entirely.

## Performance

Measured on a laptop with `go test -bench`:

| Input | Time |
| --- | --- |
| ASCII line | 30 ns |
| Clean accented line | about 4 µs |
| Line with mojibake | about 6 µs |
| 4 MB file, mostly broken | about 700 ms |

There is no global mutable state, so it is safe to call from many goroutines.

## Accuracy

Output is compared with Python ftfy 6.3.1 on all of its own test cases, about 3,000 generated mojibake samples in many languages, and several hundred hand-picked inputs across different settings. Clean text in many languages and scripts must come out unchanged. Fuzz targets check that the output is valid UTF-8 and stable.

The known differences are listed in [DEVIATIONS.md](docs/DEVIATIONS.md).

## Development

```sh
make test      # tests
make race      # tests with the race detector and coverage
make fuzz      # fuzz targets, 30 seconds each
make bench     # benchmarks
make lint      # golangci-lint
```

The tables in `internal/chardata` and the reference data in `testdata` are generated from Python ftfy. To regenerate them, set up the Python environment and point at a checkout of python-ftfy at tag v6.3.1:

```sh
python3 -m venv .venv && .venv/bin/pip install -r scripts/requirements.txt
make generate FTFY_UPSTREAM=/path/to/python-ftfy
make reference FTFY_UPSTREAM=/path/to/python-ftfy
```

## License

Apache 2.0, see [LICENSE](LICENSE). Based on [ftfy](https://github.com/rspeer/python-ftfy) by Robyn Speer, see [NOTICE](NOTICE). Gopher artwork by [Egon Elbre](https://github.com/egonelbre/gophers), CC0.
