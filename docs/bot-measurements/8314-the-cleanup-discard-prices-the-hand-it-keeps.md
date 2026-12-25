# The cleanup discard prices the hand it keeps (#8314, S75)

`Config.CleanupPricesKeptHand` (`cleanup_kept_hand.go`; one call in
`choices.go`'s cleanup-discard price and one in `discard_order.go`'s
`DiscardPrice`; off = `heuristic-without:CleanupPricesKeptHand`). It's on
in `DefaultConfig` and off in `BaselineConfig`. The field is in
`config_hand.go`, after `OrderDiscards`.

**What changes.** `discardKeepPrice` reads the whole hand: a land sees
every other land in hand as a future drop (`landsCoverCap`), and a spell
counts them all toward castable (`manaShort`). So after Upheaval, at four
sources with eight lands among 24 cards, no land kept
`DiscardLandFloor` and Griselbrand kept 13.05, and the discard of
seventeen threw every land away (data97: seed 9797601 turn 10, and
9797400 turn 4 after Griselbrand drew 21).

With the switch on:

- **The subset's price.** Each card a cleanup-discard subset throws away
  is priced as if it alone were added back to the cards the subset keeps
  (`withHandOut` hides the rest of the subset from `seatHand`).
- **The order the enumerator offers.** With two or more cards owed, the
  hand is ordered by greedy elimination: the card priced lowest goes,
  the rest are priced again without it, and so on for the cards owed. The
  cards it keeps follow at their price against that kept hand. With one
  card owed the first pick is the flat price, so the flat order stays.

**The board** (`cleanup_kept_hand_test.go`): four sources, eight lands and
sixteen spells of two to eight mana in hand, seven kept. Off, the
cheapest seventeen are all eight lands; on, two lands are kept (the
spells kept castable are priced above a land's floor). Offered both, the
subset keeping three lands now outscores the one that discards every land.

| run | games | branch wins | share (95% CI) | pairs same / split | suite |
|---|---:|---:|---|---|---|
| head to head vs `heuristic-without:CleanupPricesKeptHand`, two seats each, both seatings, `boteval strength` curated tables, seeds 14310000–003, on develop `06163a87d`. One game (14310003, table 0, unswapped) stalled at turn 10 on a loaded machine; replayed alone it ended in 36 s with no stall, and the replay is counted | 24 | 12 | 50.0% (31.4–68.6%) | 0 / 12 | — |
| `boteval strength --seeds 4` vs the pin `7f9090ce8b6f`, branch (two runs, identical) | 24 | 15 | 62.5% (42.7–78.8%), Elo +89 | 5 (4 / 1) / 7 | 2675 / 2878 |
| the same, develop `06163a87d` | 24 | 16 | 66.7% (46.7–82.0%), Elo +120 | 6 (5 / 1) / 6 | 2675 / 2878 |

**The one game that changed** (table 2, seed 1002, chairs swapped;
replayed with `boteval arena --seed 1000 --games 3 --rotate --lockstep`).
At turn 7 izzet-spellslinger, at 6 mana sources (four lands, Mind Stone,
Arcane Signet), discards two of nine: Storm-Kiln Artist, Fierce
Guardianship, Mystic Confluence, Aetherize, Guttersnipe, Unexpected
Windfall, Force of Negation, an Island and a Mountain. Develop discards
both lands: each one counts the other toward RampWantCap (7), so neither
keeps `DiscardLandFloor` (#6768's rule read against the whole hand), and
the seat stays on 6 sources. The branch discards the Island, then prices
the Mountain without it: the seventh source, so it keeps its floor, and
the cheapest spell goes instead, Fierce Guardianship. With Veyran out
that card is free, and its keep price doesn't see the commander discount;
that gap is the same on develop. The seat went on to lose that game (a
pin win at turn 13 instead of a current win at turn 12).

**What the games can't show.** The cleanup discards of two or more cards
after a mass draw are rare on the curated tables: data97 saw the case in
3 of 45 logged cleanup discards over 24 Casual games. The change is kept
because it removes a clearly wrong decision (every land discarded at four
sources) and is noise in games: the head to head is 12 / 24, the suite is
unchanged, and the one strength game it changed is the discard above,
where the land it now keeps is the rule #6768 wrote down.
