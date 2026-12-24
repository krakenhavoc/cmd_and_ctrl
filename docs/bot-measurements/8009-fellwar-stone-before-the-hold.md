# A mana rock the bot needs, cast before a hold (#8009, S75)

`Config.RampRockBeforeHold` (`ramp_rock_hold.go`: `holdRock` in
`rockBeforeHold`'s rock test, and `rockWithOpponentColours` in
`rockKeepsHoldColours`; off = `heuristic-without:RampRockBeforeHold`).

**The miss.** `rockBeforeHold` (#7061) casts a mana rock before a hold's pass
when the rock's own mana keeps the held card payable. It took only an idle
rock, one with no ramp premium, so the rock the bot needs, with its mana
deficit open, was the one left in hand. Its colour check also read Fellwar
Stone in hand as colourless: the engine computes a "could produce" row's
colours (CR 106.7) only on the battlefield. In bot77's audit game (seed
7700401, chairs `otc-desert-bloom, dimir-ninjas, selesnya-tokens,
wubrg-dragons`), wubrg-dragons sat on Tundra and Exotic Orchard in rounds 2
to 4. Fellwar Stone stayed in hand beside a held Swords to Plowshares
("hold up: 1 mana for Swords to Plowshares (+1.14) over cast mana source
(+0.80)") that it never cast. In round 4 the cleanup would have discarded the
Stone. With the switch on, the Stone is cast first in all five of those
windows, replayed offline, and the Swords stays payable off the Stone's
white.

**That game, played again** on develop `0af10d778` and on the branch, the
same seed and chairs:

| build | Fellwar Stone offered / cast | wubrg-dragons' own turns | stranded turns |
|---|---|---:|---:|
| develop | 6 / 0 | 6 | 3 |
| branch | 1 / 1 | 8 | 1 |

**Head to head**, two seats each, both seatings (A,B,A,B and B,A,B,A on the
same seeds), no rotation, lockstep, `--block-grace 0`, turn budget 40,
`GOMAXPROCS=1`, on develop `0af10d778` plus this commit. Decks come from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened.

| table | seeds | games | switch on wins | Wilson 95% | deals won by one policy in both seatings |
|---|---|---:|---:|---|---|
| wubrg-dragons ×2, selesnya-tokens ×2 | 8009000–015 | 32 | 16 (50.0%) | 33.6–66.4 | none (16 split) |

No decision differed between the two sides there. Fellwar Stone (34 offers,
10 casts), Arcane Signet, Mind Stone and Swords to Plowshares have identical
tallies on each side.

**Strength** (`boteval strength --seeds 4`, curated, against the pin):
identical to develop `0af10d778` game for game, 16 / 24 (66.7%, 46.7–82.0%),
Elo +120. Suite: 2547 / 2775 against develop's 2548, 0 new misses. The one
difference is `judged-5750cfee-752-s0` (Filigree Racer's crew, a known
miss). It passed in develop's run and missed in the branch's, and the
other bot77 branches show the same flip. Run alone, develop misses it too.

**What the games can't show:** the window needs a hold, a rock whose own mana
keeps it payable, and too little mana for both. In bot77's 32 audit games,
10 own-turn passes held an answer with a rock on offer, and only the three
Fellwar Stone turns had a rock that kept the hold. The change is kept
because it removes a clearly wrong decision with no regression.
