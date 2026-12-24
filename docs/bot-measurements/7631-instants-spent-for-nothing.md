# Instants spent for nothing (#7631, S75)

Three switches (a fourth is [below](#a-hit-that-counts-the-graveyard)), all on in `DefaultConfig`, off in `BaselineConfig`, and each a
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
| `judged-854d4654-624-s1` | still missed. Commit is no longer cast, but the bot passes to hold its four mana (+5.59, half its price, `holdRemovalShare`) where the judge cast Cultivate (+2.60); see [below](#why-cultivate-is-still-missed) |
| `judged-83f374c6-1536-s0` | missed in the frozen view only. It was recorded before Black Widow, Daring Operative declared what her drain counts; with that declaration on a copy of the view the bot plays a land and attacks first (`GraveyardDrainFirst`, below) |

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

## A hit that counts the graveyard

A fourth switch, `GraveyardDrainFirst` (`graveyard_drain_first.go`): a cast that
targets a creature card in the bot's own graveyard waits for the second main phase
while an attacker that counts those cards is about to connect. Black Widow's row
declares the count in a new field, `lose_life_each_opponent_counted`
([ADR 0241](../decisions/0241-how-often-a-trigger-fires.md)); Old Stickfingers'
`size_counts` already did. With the declaration on a copy of the judged view the
bot plays Verdant Catacombs and holds Morbid Bloom (+10.85) for 2 more life, one
from each of the two live opponents. With the switch off it still casts the Bloom.

On develop `30cde900da` plus the change, against
`heuristic-without:GraveyardDrainFirst`, seeds 7631500–7631505, `GOMAXPROCS=1`,
lockstep, rotation:

| table | games | result | deals won both seatings |
|---|---:|---|---|
| dsc-endless-punishment, dsc-miracle-worker, dsc-death-toll, dsc-jump-scare | 12 | 6 / 6 | 0 / 0, 6 split |
| dsc-death-toll, golgari-reanimator, m3c-graveyard-overdrive, mono-black-aristocrats | 12 | 6 / 6 | 0 / 0, 6 split |
| dsc-death-toll, lcc-blood-rites, mkc-revenant-recon, selesnya-tokens | 12 | 6 / 6 | 0 / 0, 6 split |

No gain shown, and none could be expected: 18 of 18 deals split between their two
seatings and ended on the same turn both times, which is what two policies that
never choose differently give. Black Widow, Daring Operative is in no arena deck.
Only Death Toll holds a creature that counts the graveyard (Old Stickfingers), and
Find // Finality is the one card seen in that deck that the rule could hold. No
game stalled. The switch is kept for the decision it fixes.

## Why Cultivate is still missed

In `judged-854d4654-624-s1` the bot has five mana. Alone, Cultivate (+2.60) or
Merrow Reejerey (+3.85) is worth less than holding Commit's four mana (+5.59), and
the plan cannot pay for both, because it does not know that Amulet of Vigor untaps
the land Cultivate finds. The judge's line rests on that. On a copy of the view
where Cultivate declares `lands_untapped: 1`, which is what the Amulet makes of it
this turn, the bot picks the judge's move with the hold unchanged:
"Cultivate → Merrow Reejerey (+6.45)", over the +5.59.

So neither the label nor `holdRemovalShare` is at fault. What is missing is a
declaration on the Amulet: its row reaches the bot as the label "Untap it" and
nothing else, which does not say what it untaps. That is a second new card field,
not made here. The frozen view would predate it as well.
