# Deviations from Python ftfy 6.3.1

Every known difference in behaviour and every skipped upstream test goes here, with the reason.

## decode_escapes

`\N{NAME}` escapes are left untouched. Resolving them needs the full Unicode name table, which is not worth shipping for a fixer that is off by default.
Escapes that name a surrogate (for example `\ud800`) are also left untouched, since Go strings cannot hold lone surrogates.

## Invalid UTF-8 input

Go strings can hold invalid UTF-8, which Python strings cannot. `FixEncoding` returns such input unchanged.
