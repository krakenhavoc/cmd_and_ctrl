# A clamp in hand keeps its draws (#8349, S75)

This measures `Config.ClampHandKeepsDraws` (`clamp_hand_keep.go`). With the switch
off, the seat is `heuristic-without:ClampHandKeepsDraws`. A clamp in hand, while
the bot has a noncommander creature it kills, is kept at its card plus the cards
its next kill draws ([entry](../bot/8349-a-clamp-in-hand-keeps-its-draws.md)).

## The window

`judged-a6d0087b-1341-s2` is judged82's seed 8282100, round 7. Frantic Search's
"discard two cards" chooses from Pollywog Prodigy, Mountain and Skullclamp, with
Triton Shorestalker (1/1) on the bot's battlefield.

| | Skullclamp keep | Pollywog Prodigy keep | discards |
|---|---:|---:|---|
| switch off | 2.30 | 3.25 | Mountain, Skullclamp (as logged) |
| switch on | 4.70 | 3.25 | Pollywog Prodigy, Mountain |

The position is no longer a known miss. `heuristic/clamp_hand_keep_internal_test.go`
pins both sides, and checks that with no X/1 on the battlefield the clamp in hand is
its card again.

## Games

All-heuristic four-seat precon tables, with two seats on and two off. Each deal
was played in both seatings (the same seeds with the contestants swapped), with
`--rotate --lockstep --block-grace 0 --turn-budget 40 --oracle-text` and
`GOMAXPROCS=1`, on develop `f517d34bb` (roll-up 102), using the flattened
`work/s82-cards` dump. Every deck at these tables runs Skullclamp.

| table | seeds | games | on side wins | Wilson 95% |
|---|---|---:|---:|---|
| `otc-quick-draw, dsc-endless-punishment, blc-animated-army, otc-most-wanted` | 8349000–015 | 32 | 16 | 33.6–66.4% |
| `selesnya-tokens, dsc-jump-scare, m3c-creative-energy, mardu-vampires` | 8349100–115 | 32 | 16 | 33.6–66.4% |
| **both** | | **64** | **32 (50.0%)** | **38.1–61.9%** |

All 32 deals were the same game in both seatings (the same winning deck and the
same length), so no deal had the same side winning both. 0 stalls. A discard
choice between a clamp and a creature, with an X/1 on the board, is rare, and
none of these games reached one that changed. The switch is kept because it
removes a clear mistake (the window) and changes nothing else measured.

## Strength against the pin

`boteval strength --seeds 4 --parallel 1` against `heuristic-pinned` (`7f9090ce8b6f`):

| | develop `f517d34bb` | branch |
|---|---|---|
| games | 15 / 24, 62.5% (42.7–78.8), Elo +89, pairs 5 (4/1) / 7 split | identical game by game (24 of 24) |
| suite | 2688 / 2893, 205 known misses | 2689 / 2893, 204 known misses, 0 new |
