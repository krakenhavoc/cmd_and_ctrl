# Class levels counted from the board (#7080)

`Config.PriceClassLevelBoard` (`class_level_board.go`; see [bot.md](../bot.md))
prices the levels whose worth is counted from the bot's board, hand and
graveyard, Alchemist's Talent's level 3 first. `heuristic-without:PriceClassLevelBoard`
turns it off. `TestAlchemistsLevelThreeCountsTreasurePaidSpells` (five lands,
two doubled Treasures, a seven-drop: 6.30, against the flat 0.50) fails with
the switch off, as does each case of `TestClassLevelsCountedFromTheBoard`.
The strength suite does not change.

Twenty-four logged games of one policy in all four chairs, before and after,
eight on each table: A is blc-family-matters, blc-animated-army,
blc-peace-offering, blc-squirreled-away (seeds 7081000–7081007); B is
otc-most-wanted, blc-family-matters, blc-animated-army, selesnya-tokens
(7081100–7081107); C is otc-most-wanted, jund-landfall, selesnya-tokens,
blc-peace-offering (7081200–7081207). Windows offering the level, and the
times it was taken:

| level | switch off | switch on |
|---|---:|---:|
| Alchemist's Talent 2 | 25, taken 2 | 25, taken 2 (one at 1.50) |
| Alchemist's Talent 3 | 10, taken 2 | 10, taken 2, both at the flat 0.50 |
| Caretaker's Talent 2 | 25, taken 2 | 11, taken 2, one and two turns sooner |
| Caretaker's Talent 3 | 15, taken 0 | 3, taken 2, at 5.80 and 8.70 |
| Wizard Class 3 | 6, taken 0 | 3, taken 1, at 2.90 |
| Druid Class 2 | 20, taken 4 | 26, taken 4, at 0.50, 0.50, 2.75 and 24.20 |

The 24.20 is right: the extra land doubles the counters on a Mossborn Hydra
at 16/16. The winner was the same in 22 of the 24 games; the other two were
on table C.

**Alchemist's Talent's level 3 was never priced above the flat 0.50 in a real
game.** Eight more games with the switch on (otc-most-wanted twice,
blc-animated-army, blc-family-matters, seeds 7081300–7081307) offered it in 9
windows and took it twice, again at 0.50: the bot held at most two Treasures,
and its lands could cast what was in hand or the level itself would have
cracked them. So the price is pinned by its test and not by play.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:PriceClassLevelBoard`, table A | 7082000–7082005, 7082008–7082013 | 24 | 12 / 12, pairs 0 / 0 / 12 split |
| table B | 7082100–7082105, 7082108–7082113 | 24 | 12 / 12, pairs 0 / 0 / 12 split |
| table C | 7082200–7082205, 7082208–7082213 | 24 | 13 / 11, pairs 1 / 0 / 11 split |
| against `heuristic-baseline` (the config before S66), tables A and B | 7083000–7083003 | 16 | 11 / 5 with the switch on and off |
| against the pin (`heuristic-pinned`), tables A and B | 7083000–7083003 | 16 | 10 / 6, 62.5% (38.6–81.5), Elo +89, pairs 3 / 1 / 4 split, with the switch on and off |

In all 72 head to head games: 37 / 35, 51.4%, pairs 1 / 0 / 35 split. That is
no measured change in strength; the levels come too rarely to show one.
