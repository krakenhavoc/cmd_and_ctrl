# #9041: a landfall payoff and the land drop, measured

`Config.LandfallPayoffKeepsBestCast` and `Config.LandfallBestCastPricesUnlocked`
([the entry](../bot/9041-landfall-payoff-and-the-land-drop.md)). bot244,
#3615 round 11, on develop `8c7b8652a`. Card data came from the `work/s82-cards`
dump as it is. Local Go 1.27.5, no docker.

## How the windows were found

The audit played 16 all-heuristic four-seat games: lockstep, rotated,
`--block-grace 0`, turn budget 40, `--pressure`, 40 life, `--oracle-text`, and
decision log `all`.

- Table A, simic-ramp, jund-landfall, otc-desert-bloom and m3c-tricky-terrain,
  seeds 24400000–007.
- Table B, lcc-veloci-ramp-tor, group-hug, mkc-deep-clue-sea and
  izzet-spellslinger, seeds 24410000–007.

A script flagged every own-turn main phase where a land was played while a
landfall payoff was castable, the turn ended with ramp or a draw spell castable,
or a draw spell was cast while a creature or ramp spell stayed in hand. I read
each flagged window by hand.

Two windows were wrong, both from `landfall_first.go`:

- `judged-b7b86c61-436-s1`, seed 24400000, turn 3: Druid Class before a Mountain
  stranded Lord Windgrace.
- `judged-4c636458-286-s3`, seed 24400002, turn 2: a Forest first, then Druid
  Class anyway.

The other flags had reasons that hold up:

- Hazezon's landfall reads Deserts only.
- Tatyova's draw triggers were pending, so Mind Stone was not on offer.
- Counterspell mana was held up.
- The decking guard held lands with 38 cards left and Greenwarden doubling.
- Rhystic Study is worth its turn.

One more window, a draw sorcery over ramp on turn 3, is filed as #9040: the
owner's ramp-first rule does not cover it.

## Head to head

Two seats with both switches against two of
`heuristic-without:LandfallBestCastPricesUnlocked+LandfallPayoffKeepsBestCast`,
`boteval strength`: seeds 24420000–007, each deal in both seatings, lockstep,
rotated, turn budget 40. The run was split across processes. The two copies of
the first table played the same games.

| table | games | with | 95% CI | deals won both ways |
|---|---:|---:|---|---:|
| simic-ramp, jund-landfall, otc-desert-bloom, m3c-tricky-terrain | 16 | 8 | 28.0–72.0% | 0 |
| jund-landfall, atraxa-superfriends, group-hug, dimir-ninjas | 16 | 8 | 28.0–72.0% | 0 |
| otc precons | 16 | 8 | 28.0–72.0% | 0 |
| m3c precons | 16 | 8 | 28.0–72.0% | 0 |
| **all** | 64 | 32 | 38.1–61.9% (Elo +0) | 0 |

All 32 deals split: the same chair won in both seatings, so neither switch changed
a game's winner here. There were 0 stalls.

## Against the pin

`boteval strength --tables curated --seeds 4` against the pin `7f9090ce8b6f`,
with the same suite on both sides:

| | games | share | 95% CI | Elo | suite |
|---|---:|---:|---|---:|---:|
| develop `8c7b8652a` | 13 / 24 | 54.2% | 35.1–72.1% | +29 | 2766 / 2960 |
| this branch | 14 / 24 | 58.3% | 38.8–75.5% | +58 | 2768 / 2960 |

23 of the 24 games are the same, with the same winner on the same turn. The other
is table 0 (with simic-ramp), seed 1001, swapped: the pin won on turn 8 on
develop, and today's heuristic won on turn 9 here. The two suite positions
the branch adds fail on develop and pass here. Neither side has a new miss.
