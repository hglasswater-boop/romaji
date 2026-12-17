# romaji: the Pykakasi Hepburn path BackupManager uses, as a Go package

Two questions, answered the way the pinned production library answers them (`Safe` builds the GitHub-safe
folder token `manifest-<name>.jsonl` is named after; `Segments` returns the per-token readings restore
matches on):

| file | the question | what it follows |
| --- | --- | --- |
| `romaji.go` | kanji/kana/symbols -> Hepburn, and the same folding the app does (`\s+`->`-`, `[^a-z0-9-]` removal, `-` runs collapsed, edge hyphens trimmed) | A port of Pykakasi 2.3.0 (copyright 2011-2021 Hiroshi Miura), modified 2026-12-02. The quirks stay: the supplementary variation-plane predicate keeps the source's off-by-region spelling, the greece_Rho region stays broad, an empty kanji translation raises rather than returning nothing. |
| `data.json.gz` | the dictionaries behind it | exported from the four pickled `.db` assets of the **installed** pinned library plus the symbol table the source computes at import time, through the application's container (`evidence/export_kakasi.py`). `evidence/pykakasi/data-meta.json` carries the library version and one sha256 per asset; `TestPinnedDictionaryExport` keeps the embedded bytes equal to its recorded `export_sha256`. |

License: GPL-3.0-or-later, exactly like the original - `COPYING` is the license text, `NOTICE` names the
provenance. This is a modified version of the original work.

## What "parity" rests on here

Not a prose promise - a chain with no link inside another repository:

1. `testdata/golden/romaji.json`: 5,811 cases produced by `evidence/gen_romaji.py` against the pinned
   library (seeded `random.Random(20261202)`, so regeneration reproduces the same inputs): hand-picked
   folder names, code-point range walks (Latin/Greek/CJK/symbols/halfwidth/Kana Supplement), kanwa words
   sampled out of the dictionary itself, conditional readings, kana randoms, whole-space code points, and
   a variation-selector matrix (`\uFE00`, `\U000E0100`, repeated selectors). Exception rows record the
   Python exception **name** and are replayed as errors here.
2. The fixture's `references` block pins sha256 of the four installed modules it was generated against
   (`kakasi.py`, `kanji.py`, `scripts.py`, `properties.py`); `TestPinnedProductionRomaji` refuses to run
   its 5,811 replays unless the files in `evidence/pykakasi/` hash exactly to those - so a bumped library
   or an edited reference tree stops the parity test instead of quietly passing against stale answers.
3. `TestSupplementaryVariationPredicateKeepsSourceQuirk` is the one unit-level promise worth naming: the
   source's variation check admits U+FE00.. but not the private-use supplement planes, and porting it from
   the prose rather than the code is where that flips.

The application this exists for is [github_backup-go](https://github.com/hglasswater-boop/github_backup-go);
its `internal/backup`, `internal/restore` and `internal/storage` name folders through `Safe`.

## Regenerating after a library change

```
# dictionaries (talks to the app container over ssh, where Pykakasi 2.3.0 is installed):
python evidence/export_kakasi.py
# case fixture (any interpreter carrying the pinned version, run from this checkout):
python evidence/gen_romaji.py
```
Refresh `evidence/pykakasi/` from the new installed package if anything moved - the hash pins are what make
"green here" mean "green against the production library", and they fail loudly when it does not match.

## Gates

CI runs ubuntu + windows (`go vet`, tests, `-race` where a C toolchain exists): the conversion is one
answer on every host, but the embedded dictionary decode and the full replay must hold on every OS the
consumer builds for. The extraction itself was also checked against Go on WSL2 (vet, tests twice,
`-race`): clean, 2026-12-17.
