# #7768: The Eternal Wanderer's keep legs (judged54)

`Config.PriceKeepLegs` (`keep_leg.go`). Off =
`heuristic-without:PriceKeepLegs`. Develop `8a3b27767` (roll-up 61).
Card data comes from the `work/s82-cards` dump, with its 35 `reversible_card`
printings flattened and its art-series rows dropped.

## The window

judged54's scan of "unrecognised choice" in its 32 games (develop
`d48e9d78a`) found The Eternal Wanderer's −4 in seed 7854301, round 8. Its
"choose the creature that player keeps" legs went to the first creature
listed. heuristic2 kept Mondrak, Glory Dominus over nine 1/1 Warrior tokens,
and heuristic3 kept Purphoros, God of the Forge over four 1/1 tokens.

The same seed and seating, replayed on `8a3b27767` with the switch on, first
answers the bot's own leg (Atraxa, its only creature, so the order of the
legs changes nothing). Then it names a Warrior and a Goblin.
`judged-ec7ee937-1369-s1` and `judged-ec7ee937-1370-s1` are those two
windows. The heuristic passes both and the pin misses both: it picks Mondrak
and Purphoros, the first listed.

## Head to head

Two `heuristic` chairs (`on`) against two `heuristic-without:PriceKeepLegs`
chairs (`off`), 32 games per table and seating, lockstep, rotation,
`--block-grace 0`, `GOMAXPROCS=1`. Both tables hold atraxa-superfriends,
the arena deck that runs the Wanderer. Seating B swaps the chairs on the
same seeds.

| table (decks by chair) | seeds | seating A: on wins | seating B: on wins |
|---|---|---:|---:|
| atraxa-superfriends, selesnya-tokens, mono-red-aggro, mono-green-stompy | 7857000–031 | 15 / 32 | 17 / 32 |
| mardu-vampires, atraxa-superfriends, group-hug, boros-voltron | 7857100–131 | 23 / 32 | 10 / 32 |
| **all** | | | **65 / 128, 50.8% (Wilson 95% 42.2–59.3)** |

Deal pairs: on won both seatings 1, off won both 0, split 63. 0 stalls, 0
draws. The −4 resolved in 8 of the 128 games, with 19 keep legs answered. 10 were
priced, and 8 of those named something other than the first listed: a
Vampire, Soldier or Citizen token over Aurelia, the Law Above, Edgar Markov,
Adeline or a Phyrexian Germ, and Atraxa kept over a Soldier token or a
Llanowar Elves of the bot's own. The game result is noise: the −4 comes up
seldom. The switch is kept because it removes a clearly wrong answer, with
no regression in games or in the suite.

## Against the pin

`boteval strength --seeds 8 --parallel 1` (curated tables, `GOMAXPROCS=1`):

| | games | suite |
|---|---|---|
| develop `8a3b27767` | 32 / 48, 66.7% (52.5–78.3), Elo +120, pairs 12 / 4 / 8 split, 0 stalls | 2751 positions, judged 1956 / 2365 |
| this branch | identical: the same 48 games and winners | 2753 positions, judged 1958 / 2367 (both new positions pass; the pin misses both), 0 new misses |
