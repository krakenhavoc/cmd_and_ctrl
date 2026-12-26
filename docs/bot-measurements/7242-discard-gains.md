# A discard sees what it gets the bot (#7242)

`Config.DiscardSeesGains` (`discard_gains.go`; off =
`heuristic-without:DiscardSeesGains`): the extra card Lord Windgrace's +2 draws for
a land, a land still playable or returnable from the graveyard, and the
creature a payable reanimation returns. `judged-7effab8e-569-s1`,
`judged-14a6038e-1834-s1` and `judged-935cfff3-971-s3` stay in
`known-misses.txt`: their frozen views predate `hand_from_graveyard` and the
cards' declarations. `TestDiscardSeesGainsOnItsWindows` adds those fields:
all three then agree, and none does with the switch off.
`hand_from_graveyard_test.go` builds the fields from the engine.

**Stamped (bot186).** `judged-7effab8e-569-s1` and `judged-935cfff3-971-s3`
now carry the fields on their frozen files, added (nothing renamed or
removed): the `hand_from_graveyard` set the engine builds for their hand
and board (the Forest returned by Lord Windgrace's −3; Overseer of the
Damned and Hedron Crab by Persist; nothing else on either board declares a
reanimation), Windgrace's `discard_payoff` and −3 `reanimates`, and
Currency Converter's live row purposes (`exiles_discard: may` and the rest).
Both pass and left `known-misses/`. `judged-14a6038e-1834-s1` passes through
#7615's `DiscardKeepsScarceColor`.

| measurement | seeds | games | result |
|---|---|---:|---|
| `boteval strength --seeds 4` against the pin | 1000–1003 | 24 | 13 / 24 (4, 4, 5 of 8 by table); the base `0c8044e8a`, rerun on the second table, plays the same eight games |
| the same tables against `heuristic-without:DiscardSeesGains` | 1000–1003 | 24 | 12 / 24, all 12 pairs split |

The games are a smoke test, not evidence of a gain.
