# A discard of a card its own sacrifice keeps from casting (#8232, S75)

`Config.DiscardSeesDeadSacrifices` (`discard_dead_sacrifice.go`, one
factor in `purpose.go`'s `discardCost` after #7177's held-pick read; off =
`heuristic-without:DiscardSeesDeadSacrifices`). On in `DefaultConfig`, off
in `BaselineConfig`. The switch is in `config_hand.go`.

**What changes.** A card discarded to pay a spell's additional cost costs
its `cardValue`. When that card's own additional cost sacrifices a
permanent, and every permanent its `sacrifice_options` lists costs the bot
at least what the card is worth once it resolves (`sacrificeCost` against
`resolvedValue`), the bot won't cast it as the board stands, and the
discard now costs half its price. A Treasure, a Clue or a spare token among
the options keeps the whole price.

**The window.** `judged-9ebccc00-2282-s1` (judged78, seed 7878106, round
13): Thrill of Possibility pitching Deadly Dispute, whose only sacrifice
is Izoni, was exactly 0.00 and the bot passed. The position comes from
`feat/bot-r11-judged78-1`, which lists it as a known miss, so this branch
is stacked on that one and deletes
`known-misses/judged-9ebccc00-2282-s1.txt`. The bot now casts Thrill
there. Replaying the seed on today's develop doesn't reach the window: the
game ends on turn 10 with neither card drawn.

| run | games | on wins | share (95% CI) | pairs same / split | suite |
|---|---:|---:|---|---|---|
| head to head, two seats on vs two `heuristic-without:DiscardSeesDeadSacrifices`, both seatings, `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1`: judged78's table 1 (`otc-most-wanted, lcc-veloci-ramp-tor, dsc-jump-scare, m3c-graveyard-overdrive`), seeds 8232000–015 | 32 | 16 | 50.0% (33.6–66.4%) | 0 / 16 | — |
| `boteval strength --seeds 4 --parallel 1` vs the pin `7f9090ce8b6f`, develop `da5d9c458`'s play | 24 | 15 | 62.5% (42.7–78.8%), Elo +89 | — | 2630 / 2848 |
| the same, branch on `da5d9c458` | 24 | 15 | 62.5% (42.7–78.8%), Elo +89 | — | 2630 / 2848, 0 new misses |
| the suite on `feat/bot-r11-judged78-1` with this branch | — | — | — | — | 2648 / 2862: the window passes, 214 known misses, 0 new |

0 stalls and 0 draws. The head to head is noise: the chair won both
seatings of every deal. Against the pin every game had the same winner on
the same turn. The change is kept because it removes a clearly wrong
decision (a loot held for two rounds facing lethal) and changes nothing
else measured.

Tests (`aiseat/heuristic`, `discard_dead_sacrifice_test.go`):
`TestLootPitchesACardItsOwnSacrificeKeepsFromCasting` passes with the
switch off and casts Thrill with it on. The guard
`TestLootKeepsTheFullPriceOfALiveSacrificeSpell` keeps the price with a
Treasure or a 1/1 token to sacrifice.
