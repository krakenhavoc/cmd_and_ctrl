# A look before the draw (#7647)

`LookBeforeDraw` (`look_before_draw.go`, [bot.md](../bot.md)) uses a "{T}: Scry
N." or "{T}: Surveil N." row of a noncreature permanent in the bot's upkeep,
before its draw. Its price does not change, only its bar: the main phase's
0.25 in place of the upkeep's 1.50. `heuristic-without:LookBeforeDraw` turns it
off.

| position | result |
|---|---|
| `judged-9c22ffb1-603-s3` (The Grim Captain's Locker) | passes; its `known-misses.txt` line is gone |
| `judged-a7c0d61c-531-s3` (Mikaeus, the Lunarch) | still listed: the end step is still to come, and the bot adds the counter there |
| `judged-c8901cf4-2002-s2` (Currency Converter) | still listed: a trigger is on the stack, and the bot loots once it resolves, in the same end step |

The last two labels say the window is the last before the bot's untap, and it is
not. `TestIdleTapRowsTakenInTheNextWindow` holds both one window later, where the
bot makes the labelled move with or without this switch.

The suite is 2173 of 2637 (develop `cdb6d8717`: 2172), judged 1791 of 2255, with
no new misses.

| head to head against `heuristic-without:LookBeforeDraw` | games | result |
|---|---:|---|
| Ixalan precon table (`lcc-*`), seeds 7000–7023, both seatings | 48 | 24 / 48, all 24 pairs split, same winning deck and turn |
| the same table, seeds 7100–7105, both seatings | 12 | 6 / 12, all 6 pairs split |
| **all** | 60 | 30 / 60, 50.0% (95% CI 37.7%–62.3%) |

The games say very little. Only Blood Rites holds such a card, one in a hundred,
and only one of the 30 deals (7100) differs between its two seatings: Blood Rites
won it either way, on turn 10 with the switch and turn 9 without. Seeds 7100–7105
were added because a logged run had shown the switch firing there, in four
upkeeps running. The switch is kept for the rule, the same activation one draw
earlier, not for a measured gain.

A first version read Temple Bell's "Each player draws a card" as a look, because
the card declares no draw. The suite missed it and a decision log showed it. A
row that draws is now left out, with a test. Its games were thrown away.

The dump held only the built-in decks' cards, fetched from the Scryfall API.
