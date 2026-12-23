# What a binned card is worth, and an instant as the next draw (#7331, S75)

Follows [the next draw fits the mana](7331-the-next-draw-fits-the-mana.md),
which left four of the issue's windows missed. Two switches fix three of them
([bot.md](../bot.md#pending-choice-answers-3615-s75)).

| window | what the bot didn't know | now |
|---|---|---|
| `judged-ee4d0c2f-2194-s3` | Mirko returns a creature from the graveyard at each of its end steps, free (`BinnedCardsReturn`) | H.E.R.B.I.E. goes |
| `judged-a55be65c-2266-s3` | Charnel Serenade returns a creature after its own surveil (`BinnedCardsReturn`) | Ancient Stone Idol goes |
| `judged-447a49fd-2001-s3` (#3615, not one of the four) | the same Charnel Serenade, with Sinister Starfish | Sinister Starfish goes |
| `judged-1ae1fb6d-1552-s3` | a castable instant is worth a card, not 0.6 for its one mana (`DrawKeepsInstants`) | Swords to Plowshares stays, the Plains goes |
| `judged-45586775-1547-s1` | nothing on the wire says that Ugin's Mastery needs a colorless creature spell | still missed: Arcane Signet goes, Ugin's Mastery stays |

The last is left because only a tweak for that board would pass it. Case of the
Shifting Visage needs fifteen cards in the graveyard and has six, so two more
are a small step, and lowering every undeclared four-mana permanent under an
unknown card would bin good ones.

The first three positions were captured before the fields existed. Their input
now carries what the server sends for Mirko's row (`fires: your_end_step`,
`reanimates`, `lesser_power`) and for Charnel Serenade on the stack
(`surveils_then_returns_creature`); nothing else in them changed.

On the strength suite 2172 of 2635 positions pass, against 2168 with both
switches off, and no other position's pick changes. A second check stamped the
fields on Mirko, Meren of Clan Nel Toth and Charnel Serenade in all 211
positions that show one: the Starfish window was the only pick that moved, so
declaring the rows doesn't change how the bot casts, attacks or removes around
them there.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:BinnedCardsReturn+DrawKeepsInstants`; mkc-revenant-recon, azorius-counters, lcc-explorers-of-the-deep, simic-ramp; both seatings, lockstep | 7332000–7332007 | 16 | 8 / 16, 50.0% (28.0–72.0), Elo +0; pairs 0 / 0 / 8 split |

mkc-revenant-recon holds Mirko, Charnel Serenade and Connive // Concoct, so
the games could reach both prices, but how often they did wasn't counted.
Sixteen games show only that nothing broke; the switches are on for the suite
positions.
