# #7756: Kindred Dominance's creature type (judged54)

`Config.ChosenTypeKeepsMost` (`chosen_type_keep.go`). Off =
`heuristic-without:ChosenTypeKeepsMost`. Develop `8a3b27767` (roll-up 61).
Card data comes from the `work/s82-cards` dump, with its 35 `reversible_card`
printings flattened and its art-series rows dropped.

## The window

judged54 played 32 all-heuristic four-seat games on develop `d48e9d78a`
(seeds 7854000 + 100·t + g, eight tables of two wide and two curated decks,
lockstep, rotation, `--block-grace 0`, `GOMAXPROCS=1`). All 5 Kindred
Dominance resolutions scored "unrecognised choice" and named the first type
offered. In seed 7854601's round 7 that type was Thopter. It kept Ornithopter
of Paradise and Ornithopter, and destroyed Yuriko, the bot's commander, and
Baleful Strix. Ninja keeps Yuriko and spares no opposing creature. Human
also keeps Yuriko, but it spares the opponent's Mother of Runes and Adeline.

The strength-suite position `judged-de08ba80-1348-s2` is the same window,
recaptured on `8a3b27767` with the same seed and seating, so that its
frozen view carries `spares_chosen_type`. The heuristic passes it and the
pin misses it.

## Head to head

Two `heuristic` chairs (named `on`) against two
`heuristic-without:ChosenTypeKeepsMost` chairs (`off`), 32 games per table,
lockstep, rotation, `--block-grace 0`, `GOMAXPROCS=1`. Each table holds the
three decks that run Kindred Dominance (dimir-ninjas, jund-landfall,
golgari-reanimator). The second seating swaps the chairs on the same seeds.

| table (decks by chair) | seeds | seating A: on wins | seating B: on wins |
|---|---|---:|---:|
| dimir-ninjas, jund-landfall, golgari-reanimator, mono-white-weenie | 7856000–031 | 12 / 32 | 19 / 32 |
| golgari-reanimator, dimir-ninjas, selesnya-tokens, jund-landfall | 7856100–131 | 18 / 32 | 16 / 32 |
| **both tables** | | 30 / 64, 46.9% (35.2–58.9) | 35 / 64, 54.7% (42.6–66.3) |

Both seatings: **65 / 128, 50.8% (Wilson 95% 42.2–59.3)**. Deal pairs: on
won both seatings 2, off won both 1, split 61. A swap changes which deck each
policy holds, so most deals play out differently. 0 stalls, 0 draws.

The seating A logs show 34 Kindred Dominance type choices. 21 were the `on`
chairs' priced answers, and 8 of those named something other than the first
type offered: Ninja over Human 5 times and over Frog once, which keeps the
bot's Ninja commander and, against Human, stops sparing the opponents'
Humans; Shaman over Druid once and over Human once. The other 13 priced answers matched the
first type, and the rest had one answer or were the `off` chairs. The game
result is noise: a sweep this late seldom decides the game, and when the
bot keeps its commander it still has to win from there. The switch is kept
because it removes a clearly wrong answer, with no regression in games or in
the suite.

## Against the pin

`boteval strength --seeds 8 --parallel 1` (curated tables, `GOMAXPROCS=1`):

| | games | suite |
|---|---|---|
| develop `8a3b27767` | 32 / 48, 66.7% (52.5–78.3), Elo +120, pairs 12 / 4 / 8 split, 0 stalls | 2751 positions, judged 1956 / 2365 |
| this branch | identical: the same 48 games and winners | 2752 positions, judged 1957 / 2366 (the new position passes; the pin misses it), 0 new misses |
