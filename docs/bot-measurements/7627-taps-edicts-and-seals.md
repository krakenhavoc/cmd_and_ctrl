# Taps, edicts and Seals aimed where they do something (#7627, #7629)

Four switches ([the rules](../bot/7627-a-tap-goes-where-it-stops-something.md)) and
two declared target fields, `taps` and `sacrifices`.

| switch | positions it takes |
|---|---|
| `PriceTapEntries` | `judged-560c3b2e-1817-s2`, `judged-c55f4351-1442-s0`, `judged-bb466bb7-751-s2`, `judged-f5e81586-1154-s2` |
| `PriceEdictEntries` | `judged-d611acb5-1439-s1` |
| `OpenedAttackBeatsOthers` | `judged-f8be8075-1132-s0` |
| `SealsKeepForCreatures` | `judged-eb932d80-102-s3` |

`issue7627_test.go` holds each position with its switch on and off. The frozen views
of the first five predate the declarations, so the test makes them on a copy and the
positions stay known misses. The strength suite is 2647 of 2856 (two more than
without the change), with no new miss.

| table, against `heuristic-without:` all four | seeds | games | result |
|---|---|---:|---|
| lcc-blood-rites, lcc-ahoy-mateys, lcc-explorers-of-the-deep, dsc-miracle-worker | 1000–1005, 2000–2005 | 24 | 13 / 24 |
| dsc-jump-scare, mkc-blame-game, mkc-revenant-recon, m3c-tricky-terrain | 1000–1005, 2000–2005 | 24 | 11 / 24 |
| all | | 48 | 24 / 48, 50.0% (36.4%–63.6%), 22 of 24 pairs split |

Each deck holds one or two of the cards. The games show neither a gain nor a harm,
and would only show a very large change. They did not count how often a switch
changed a move. The evidence is the positions and the tests. The binary carried a
one-line local fix for #8261, without which the two dsc decks don't load.

The first version of `OpenedAttackBeatsOthers` also applied to removal that opens an
attack. That lost three positions and failed eight unit tests, so it covers only taps
and "can't block".

## Still missed

- `judged-0e3d04db-1640-s1`: Nelly Borca suspects a tapped creature over the one
  untapped blocker.
- `judged-64c0fcbe-2989-s2`: Athreos's coin counter on an indestructible creature.
- `judged-304f69a8-1803-s2`: the frozen view is stale. `judged-99a8e13e-1607-s3`: the
  label is doubtful.
