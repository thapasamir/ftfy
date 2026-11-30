# ftfy-go

Fixes broken Unicode text in Go. One call turns `donâ€™t` back into `don't`.

```go
import ftfy "github.com/samirthapa/ftfy-go"

fmt.Println(ftfy.FixText("âœ” No problems"))
// ✔ No problems
```

Text that was saved in one encoding and read in another ends up as mojibake: `cafÃ©` instead of `café`, `â€œquotesâ€` instead of `"quotes"`. It shows up in scraped pages, CSV exports, old databases and logs. `FixText` detects the damage, undoes it when it is confident, and leaves clean text alone.

No dependencies beyond `golang.org/x/text` (for normalization). Safe to call from many goroutines.

## Install

```sh
go get github.com/samirthapa/ftfy-go
go install github.com/samirthapa/ftfy-go/cmd/ftfy@latest
```

Needs Go 1.22 or newer.

## Library

```go
fixed := ftfy.FixText("Ã perturber la rÃ©flexion")
// "à perturber la réflexion"
```

### Configuration

```go
cfg := ftfy.DefaultConfig()
cfg.UncurlQuotes = false          // keep curly quotes
cfg.Normalization = ftfy.NFKC     // NFC (default), NFKC, NFD, NFKD or None
cfg.UnescapeHTML = ftfy.Auto      // Auto (default), Always or Never

fixed := ftfy.FixTextWith(s, cfg)
```

`Auto` decodes HTML entities such as `&lt;3` unless the text contains a `<`, which suggests it is real HTML.

### Explain and replay

```go
fixed, plan := ftfy.FixAndExplain("sÃ³")
// fixed = "só"
// plan  = [encode latin-1, decode utf-8]

other, err := ftfy.ApplyPlan("cafÃ©", plan) // "café"
```

### Other functions

| Function | Purpose |
| --- | --- |
| `FixEncoding(s)` | Mojibake repair only |
| `FixEncodingAndExplain(s)` | Mojibake repair plus the steps taken |
| `IsBad(s)` / `Badness(s)` | Does this look like mojibake, and how much |
| `FixReader(r, w, cfg)` | Stream from an `io.Reader` to an `io.Writer` |
| `fixes.UncurlQuotes(s)` and friends | Each fixer on its own, in the `fixes` package |

## Command line

```sh
ftfy broken.txt -o fixed.txt        # fix a file
cat export.csv | ftfy > clean.csv   # fix stdin
ftfy --explain broken.txt           # show what was done to each line
ftfy -e latin-1 old-file.txt        # read input in a given encoding
ftfy --no-uncurl-quotes -normalization NFKC input.txt
```

## How it works

`FixText` splits the input into lines and runs a pipeline of small fixers on each one, repeating until nothing changes. The central step only rewrites text when the result looks less broken than the input, which keeps false positives low. Plain ASCII skips the pipeline entirely.

## Testing

Output is compared with Python ftfy 6.3.1 on its own test cases, about 3,000 generated mojibake samples in many languages, and several hundred hand-picked inputs across configurations. Fuzz targets check that the output is valid UTF-8 and stable. Known differences are listed in [DEVIATIONS.md](DEVIATIONS.md).

To regenerate the reference data you need a Python ftfy checkout:

```sh
python3 -m venv .venv && .venv/bin/pip install -r scripts/requirements.txt
make reference FTFY_UPSTREAM=/path/to/python-ftfy
```

## License

Apache 2.0, see [LICENSE](LICENSE). Based on [ftfy](https://github.com/rspeer/python-ftfy) by Robyn Speer; see [NOTICE](NOTICE).
