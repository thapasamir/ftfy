# Deviations from Python ftfy 6.3.1

Every known difference in behaviour and every skipped upstream test goes here, with the reason.

## decode_escapes

`\N{NAME}` escapes are left untouched. Resolving them needs the full Unicode name table, which is not worth shipping for a fixer that is off by default.
Escapes that name a surrogate (for example `\ud800`) are also left untouched, since Go strings cannot hold lone surrogates.

## Invalid UTF-8 input

Go strings can hold invalid UTF-8, which Python strings cannot. `FixEncoding` returns such input unchanged.

## Invalid UTF-8 in FixText

Python strings cannot contain invalid UTF-8, but Go strings can. `FixText` first pairs CESU-8 style surrogate bytes (when `FixSurrogates` is on) and then replaces any remaining invalid bytes with U+FFFD, so the rest of the pipeline only sees valid text. `FixReader` returns `ErrInvalidUTF8` instead, matching the Python CLI, which refuses undecodable input.

## Unicode version

Normalization uses golang.org/x/text, whose tables can be one Unicode version behind Python's `unicodedata`. Characters added in the newest version may normalize differently.

## Long lines in FixReader

Python's `fix_file` reads whole lines. `FixReader` also splits lines longer than `MaxDecodeLength` at a rune boundary so memory stays bounded.

## Stability across lines

`FixText` splits input at `\n` before fixing, and later turns `\r` into `\n`. Text with bare carriage returns can therefore give a different result when fixed a second time. Python ftfy behaves the same way; fixing a single segment with `FixTextAndExplain` is stable.
