# Gluttonous Hellkite's X is priced by what it takes (#8951, S75)

2026-12-27 UTC, develop `6d8904411` plus the branch. Switch:
`Config.PriceCastEdictX` (`heuristic/cast_edict_x.go`, in `config_answers.go`; off =
`heuristic-without:PriceCastEdictX`). On in `DefaultConfig`, off in
`BaselineConfig`. What it does:
[bot/8951](../bot/8951-a-cast-triggers-edict-for-x.md).

Card data: a partial dump, not Scryfall's bulk file, whose host the machine could
not reach. It holds one printing of each card in the arena's and the picker's decks,
their tokens and the basics, from Scryfall's collection API. Another printing can
differ in its IDs, so these games may not replay move for move on a full dump.

## The issue's game

Emperor table, seed 11000301, all six seats today's heuristic. The Hellkite was cast
in the same two rounds with the switch on and off.

| round | switch off | switch on |
|---|---|---|
| 4 | +5.95 | +19.94 (X=1); X=0 +4.51 |
| 6 | +5.95 | +44.39 (X=2); X=1 +25.31, X=0 +3.43 |

In round 4 on this dump the largest X it could pay was 1, not the issue's 2.

## Games

| run | result |
|---|---|
| `strength --no-games`, develop and branch | 2765 / 2958 both |
| on against off, m3c precon table, seeds 8951000–8951095, 192 games | 98 / 192, 51.0% (95% CI 44.0%–58.0%) |
| on against off, `m3c-graveyard-overdrive` in all four chairs, seeds 8952000–8952063, 128 games | 63 / 128, 49.2% (40.7%–57.8%) |
| on against off, curated tables, seeds from the default, 12 games | 6 / 12, all 6 deals split: no curated deck holds the card |
| Emperor, on against off, seeds 11000300–11000311, each with the teams swapped, 24 games | 12 / 24; the same decks won each deal whichever side had the switch |
| `strength`, curated, against the pin, `--seeds 24` | 95 / 144, 66.0% (57.9%–73.2%), +115 Elo |

**No strength difference shows.** Over the 320 head-to-head games at the m3c and
overdrive tables the switch won 161, 50.3% (44.9%–55.7%). A gain or a loss of a few
points would not show in that.

**How often it matters.** On the m3c table one deck in four holds the card, and 16 of
96 deals ended differently (another winner or another turn). In those 16 the deck
won 10 with the switch on and 9 with it off. In the first 48 deals alone it won 5
of 6 changed deals with the switch off and 4 with it on, three of them later. The
decisions of five of those six showed why the games part: the bot mostly casts
the Hellkite earlier, ahead of its commander or another creature, when several
opposing creatures go with it (+36.72 for X=2 on turn 5 of seed 8951010, +48.69 for
X=4 on turn 10 of seed 8951013). The second 48 deals went the other way.

**Teammates.** At the Emperor table the removals at a teammate were 15 in the 12
games with the switch on the first team and 17 with it on the second, too few to
compare.

## Why it is kept

The price is now of what the card does, and the games show no cost. The clear
errors are the boards the games seldom reach: an X that takes only the bot's or
its teammates' creatures. `heuristic/cast_edict_x_test.go` and
`aiseat/hellkite_x_game_test.go` hold those. With the switch off, the bot at such a
board casts at the largest X and sacrifices its own creatures.
