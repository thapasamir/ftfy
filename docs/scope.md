# ftfy-go: Project Documentation & Scope

Nov 30, 2026 · @samir thapa

## Overview

ftfy-go is a zero-dependency Go library and CLI that repairs broken Unicode text, ported from Robyn Speer's Python library ftfy (version 6.3.1). One call fixes text like `donâ€™t` back to `don't`.

**The problem.** When text is saved in one encoding and read in another, it turns into "mojibake": `cafÃ©` instead of `café`, `â€œquotesâ€` instead of `"quotes"`. It appears in scraped web pages, CSV exports, old databases, emails and logs. Fixing it by hand needs knowing exactly which encodings were mixed up, and text is often damaged more than once.

**The pitch.** `ftfy.FixText(s)` detects whether text is broken, undoes the damage when it is confident, and leaves clean text untouched.

**Who it is for:**

- Scraper authors (GoScrapy, Colly, custom crawlers) cleaning page text
- RAG and LLM pipelines that must feed clean text to models
- ETL and data-import jobs reading CSVs and legacy databases
- Any Go backend handling user input or old stored text

**Working name:** ftfy-go, Go package `ftfy`. The name keeps the link to the original for search and credit; see Open questions.

## Prior art and the gap

ftfy has been ported to Elixir and TypeScript, but Go has no general port: only narrow tools that fix one language or only detect the problem.

| Project | Language | What it covers | Full ftfy? |
| --- | --- | --- | --- |
| [ftfy](https://pypi.org/project/ftfy/) (original) | Python | Full fixer pipeline, mojibake heuristic, explanations, CLI; v6.3.1 | Yes (source of truth) |
| [Elixir port](https://hex.pm/packages/ftfy/0.1.0/files) | Elixir | Port of v6.3.1 with explain functions and CLI | Yes |
| [ftfy-js](https://cdn.jsdelivr.net/npm/ftfy-js@6.3.2/README.md) | TypeScript | Port and derived work of python-ftfy | Yes |
| [dolmen-go/mojibake](https://beta.pkg.go.dev/github.com/dolmen-go/mojibake) | Go | Tiny package, last published May 2023 | No |
| [drgolem/cyrillic-encoding](https://pkg.go.dev/github.com/drgolem/cyrillic-encoding) | Go | Cyrillic mojibake only (CP1251, Latin-1) | No |
| [golol-html mojibake example](https://pkg.go.dev/github.com/JakeChampion/golol-html/examples/gip/mojibake) | Go | Example command that reports mojibake in HTML | No (detector) |
| [golang.org/x/text/encoding](https://pkg.go.dev/golang.org/x/text/encoding) | Go | Codecs to convert to and from UTF-8 | No (building block) |

The gap is the automatic part: deciding whether text is broken, which mix-up caused it, and undoing several layers safely. That heuristic is what ftfy-go brings to Go.

Before launch, confirm with a GitHub search (`ftfy language:Go`, `mojibake language:Go`) and a short post on r/golang.

## Goals and non-goals

The goal is a faithful, fast Go port of ftfy 6.3.1 that gives the same output as Python on the upstream test cases.

**Goals**

1. **Same results as Python ftfy 6.3.1** on every upstream test case, so users can trust it as a drop-in.
2. **Very low false positives:** clean text, real accents and real curly quotes stay untouched.
3. **Minimal dependencies:** Go standard library plus `golang.org/x/text` (for Unicode normalization) only.
4. **Explainable:** every fix can report the steps it took (for example, encode as Latin-1, decode as UTF-8).
5. **Idiomatic Go API:** a one-call default, a config struct for control, and an `io.Reader` streaming mode for large files.
6. **Fast and safe for concurrency:** no global mutable state; safe to call from many goroutines.

**Non-goals**

- **Not an encoding detector for raw bytes.** Like the original, it fixes text that was already decoded wrongly; guessing a file's encoding is a different job.
- **No legacy East Asian encodings** (Shift-JIS, GBK mix-ups); the original does not fix these either.
- No spell-checking, translation, HTML sanitising or language detection.
- No behaviour beyond upstream in v1; Go-only extras come after parity.

## v1 scope

v1 (release v0.1.0) ports the whole `fix_text` pipeline, the explain functions and a CLI; byte guessing and Go-only extras wait for later.

| Feature | Release | What it does |
| --- | --- | --- |
| Fix encoding (mojibake) | v0.1 | Detects text decoded with the wrong encoding and undoes it, several layers deep |
| Badness heuristic | v0.1 | Scores how "broken" text looks; drives every encoding decision |
| Sloppy codecs | v0.1 | Windows-1252, 1250, 1251 and Latin-1 variants that real-world software uses |
| Restore byte A0 / lossy sequences | v0.1 | Recovers mojibake where a non-breaking space or bytes were lost |
| Decode inconsistent UTF-8 | v0.1 | Fixes mojibake inside text that is partly fine (configurable, on by default) |
| Fix C1 controls | v0.1 | Replaces stray C1 control characters with their Windows-1252 meaning |
| Unescape HTML | v0.1 | `&lt;3` becomes `<3`, only when the text is not HTML itself |
| Remove terminal escapes | v0.1 | Strips ANSI colour codes |
| Latin ligatures, character width | v0.1 | `ﬁ` becomes `fi`; full-width letters become normal width |
| Uncurl quotes | v0.1 | Curly quotes become straight quotes (optional) |
| Line breaks, surrogates, control chars | v0.1 | Normalises CRLF and friends; repairs surrogate pairs; removes useless controls |
| Unicode normalisation | v0.1 | NFC by default; NFKC or none by choice |
| Explain and apply a plan | v0.1 | Returns the steps taken; replays a saved plan on other text |
| Streaming and CLI | v0.1 | Fix large files or stdin line by line |
| Explain Unicode | v0.2 | Debug view: each character with its code point and name |
| Guess bytes | v0.2 | Best-effort decoding of a byte string in an unknown encoding |
| WASM build and web demo | v0.3 | Same library running in the browser |

Out of scope for all versions: everything under Non-goals.

## Public API

The default is one call; a config struct, an explain mode and a streaming mode cover everything else. Names follow the Python API in Go style (`fix_text` becomes `FixText`).

**Quick start**

```go
import "github.com/<your-username>/ftfy-go"

fixed := ftfy.FixText("âœ” No problems")
// "✔ No problems"
```

**Configuration**

```go
cfg := ftfy.DefaultConfig()
cfg.UncurlQuotes = false          // keep curly quotes
cfg.Normalization = ftfy.NFKC     // NFC (default), NFKC, NFD, NFKD or None
cfg.UnescapeHTML = ftfy.Auto      // Auto (default), Always, Never

fixed := ftfy.FixTextWith(s, cfg)
```

**Explain and replay**

```go
fixed, plan := ftfy.FixAndExplain("sÃ³")
// fixed = "só"
// plan  = [{Encode latin-1} {Decode utf-8}]

other, err := ftfy.ApplyPlan("cafÃ©", plan) // "café"
```

**Lower-level functions**

| Function | Purpose |
| --- | --- |
| `FixEncoding(s)` | Mojibake repair only, no other fixes |
| `FixEncodingAndExplain(s)` | Mojibake repair plus the steps taken |
| `IsBad(s)` / `Badness(s)` | Does this text look like mojibake, and how much |
| `FixReader(r, w, cfg)` | Stream from an `io.Reader` to an `io.Writer`, segment by segment |
| `fixes.UncurlQuotes(s)` etc. | Each fixer on its own, in a `fixes` subpackage |

**Command line**

```sh
go install github.com/<your-username>/ftfy-go/cmd/ftfy@latest

ftfy broken.txt -o fixed.txt        # fix a file
cat export.csv | ftfy > clean.csv   # fix stdin
ftfy --explain broken.txt           # show what was done
ftfy -e latin-1 old-file.txt        # read input in a given encoding
ftfy --no-uncurl-quotes --normalization NFKC input.txt
```

## Architecture

ftfy-go is a pipeline of small fixers; the encoding fixer at its centre only changes text when the result looks less broken than the input.

&#91;embedded content: fix\_text pipeline · 5 stages, repeated until stable\]

The pipeline repeats until a full pass changes nothing, so the output is stable: fixing it again returns the same text.

**Package layout**

```
ftfy-go/
├── ftfy.go          FixText, FixTextWith, FixAndExplain, ApplyPlan
├── config.go        Config struct and defaults
├── badness.go       the "does this look broken" heuristic
├── stream.go        FixReader for large files and stdin
├── fixes/           each fixer as its own exported function
├── codecs/          sloppy Windows codecs and UTF-8 variants
├── chardata/        generated character tables (do not edit)
├── internal/gen/    script that generates chardata from upstream
├── cmd/ftfy/        command-line tool
├── testdata/        upstream test cases, clean and broken corpora
├── DEVIATIONS.md    every known difference from Python ftfy
├── LICENSE          Apache 2.0
└── NOTICE           credit to ftfy and Robyn Speer
```

## Testing and quality

Correctness is measured against Python ftfy itself: a release ships only when every upstream test case gives the same output.

1. **Ported upstream tests.** Convert ftfy's own test cases to Go table-driven tests, unchanged. Any case we skip is listed in a `DEVIATIONS.md` file with the reason.
2. **Differential testing.** A script runs a large text corpus through Python ftfy and ftfy-go and diffs the results. Sources: scraped pages, CSV exports, known mojibake samples. Every difference becomes a new test.
3. **Clean-text guard.** A corpus of correct text in many languages (accents, Cyrillic, Greek, CJK, emoji, curly quotes) must come out byte for byte unchanged. This protects the low-false-positive promise.
4. **Properties and fuzzing.** Go's built-in fuzzer checks that `FixText` never panics, always returns valid UTF-8, and is stable: fixing fixed text changes nothing.
5. **Benchmarks.** `go test -bench` on short strings and a large file, tracked between releases.
6. **CI.** GitHub Actions runs tests, race detector, `go vet` and golangci-lint on Linux, macOS and Windows for the two latest Go versions. Target: 90% or more line coverage.

## Roadmap

v0.1.0 is planned for about six weeks of part-time work, released only once every upstream test case passes.

&#91;embedded content: roadmap to v0.1.0 · 5 phases, 1 gate\]

The week counts are estimates for one person working part time; the mojibake engine is the largest and least predictable phase. After v0.1.0: v0.2 adds Explain Unicode and Guess bytes, and v0.3 adds a WASM build with a browser demo.

## License and attribution

ftfy-go is released under the Apache License 2.0, the same license as ftfy, with clear credit to Robyn Speer.

The original's PyPI page states that anyone who uses or distributes ftfy must follow the Apache license, including attributing its author correctly ([PyPI](https://pypi.org/project/ftfy/)). Because ftfy-go is a derived work, the repository will:

- [ ] Include the Apache 2.0 `LICENSE` file
- [ ] Add a `NOTICE` file: "ftfy-go is a Go port of ftfy by Robyn Speer, https://github.com/rspeer/python-ftfy"
- [ ] Open the README with the same credit and a link to the original
- [ ] Mark ported files with a header naming the upstream file and version (6.3.1)
- [ ] Add the upstream citation (Zenodo record) for users who publish research

## Risks and open questions

The biggest risk is small output differences from Python, caused by Unicode data tables rather than by our code.

| Risk | Impact | Mitigation |
| --- | --- | --- |
| Go and Python use different Unicode versions | Character categories and normalisation differ on rare characters | Pin versions in tests; log differences in `DEVIATIONS.md` |
| Data tables copied wrongly | Wrong fixes or missed mojibake | Generate tables with a script from the upstream source, never by hand |
| Surrogate handling | Go strings cannot hold lone surrogates the way Python can | Treat surrogate escapes at the byte level; dedicated tests |
| Upstream releases a new version | ftfy-go falls behind | Track upstream releases; port the diff, bump the target version |
| Low discoverability | Few users find it | Clear name and README, a post on r/golang, a PR to the awesome-go list |

**Open questions**

- [ ] Final name: keep "ftfy-go", or a Go-style name such as "fixtext"?
- [ ] Minimum Go version: 1.22 or newer?
- [ ] Keep `golang.org/x/text` for normalisation, or vendor only what is needed for zero dependencies?
- [ ] Contact Robyn Speer before launch to share the port and ask about linking from the original docs?

## Sources

- [ftfy on PyPI](https://pypi.org/project/ftfy/) and [documentation](https://ftfy.readthedocs.io/)
- [Elixir port on Hex](https://hex.pm/packages/ftfy/0.1.0/files)
- [ftfy-js (TypeScript port)](https://cdn.jsdelivr.net/npm/ftfy-js@6.3.2/README.md)
- Go packages: [dolmen-go/mojibake](https://beta.pkg.go.dev/github.com/dolmen-go/mojibake), [drgolem/cyrillic-encoding](https://pkg.go.dev/github.com/drgolem/cyrillic-encoding), [golol-html mojibake example](https://pkg.go.dev/github.com/JakeChampion/golol-html/examples/gip/mojibake), [golang.org/x/text/encoding](https://pkg.go.dev/golang.org/x/text/encoding)
