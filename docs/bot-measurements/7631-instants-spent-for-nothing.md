# Instants spent for nothing (#7631, S75)

Three switches, all on in `DefaultConfig`, off in `BaselineConfig`, and each a
contestant as `heuristic-without:<Switch>`:

- **`KillKeepsSpareInstants`** (`lethal_spare.go`). A kill line with the most
  damage to spare won, so the search added cards the kill did not need. In
  `judged-e96a7ee1-1370-s0` the line was Boros Charm's 4 to the face and then
  Akroma's Will, "12 to spare", where the Will alone kills with 8 to spare. An
  instant the line kills without is now left in hand. A sorcery is not: it has no
  later window in combat.
- **`OwnRemovalKeepsNoProxy`** (`own_removal.go`). Removal at the bot's own
  permanent was charged the permanent but kept the mana-value price of "what the
  spell does". Commit at the bot's own Arcane Signet was +3.80, which won the
  window because picks at opponents are held, and `KeepBestPick` then moved the
  cast to Twilight Prophet at sorcery speed (`judged-854d4654-624-s1`). It is now
  −2.20.
- **`OpensAttackBarExact`** (`hold_removal.go`). Held removal is released when the
  attack it opens gains more than `HoldOpensAttackMin` (1.50). In
  `judged-94db6771-1170-s0` the gain was 1.2 + 1.5 − 1.2 =
  1.5000000000000002, so a rounding error released Beast Within.

## Positions

| position | result |
|---|---|
| `judged-e96a7ee1-1370-s0` | passes: Akroma's Will |
| `judged-94db6771-1170-s0` | passes: Forest, with Beast Within held |
| `judged-f5d4d719-2594-s0` | missed in the frozen view only. It was recorded before Fog declared `prevent` (#7133); with that declaration on a copy of the view the bot passes |
| `judged-854d4654-624-s1` | still missed. Commit is no longer cast, but the bot passes to hold its four mana (+5.59, half its price, `holdRemovalShare`) where the judge cast Cultivate (+2.60) |
| `judged-83f374c6-1536-s0` | still missed. Morbid Bloom is a sorcery, so no instant hold applies, and nothing the heuristic reads from the view prices Black Widow's drain by the graveyard card the Bloom exiles |

## Measured

On develop `cdb6d8717` plus the change, `GOMAXPROCS=1`, lockstep, rotation. The
decks come from a Scryfall dump with the declared cards it lacked added by oracle
ID.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-without:KillKeepsSpareInstants+OwnRemovalKeepsNoProxy+OpensAttackBarExact`, `--tables curated` | 1000–1003 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0 (−136 to +136) | 0 / 0, 12 split |
| strength suite | | 2637 | 2174 (pin 787), 463 known misses, down from 465, none new | |

No game stalled. The games can't show a gain or rule out a small loss: 24 games
leave an interval of 37 points, and every deal split between its two seatings.
They were not searched for windows where a switch fired. The three switches are
kept for the decisions they fix. `issue7631_test.go` in `heuristic/` and `suite/`
fails with each one off.
