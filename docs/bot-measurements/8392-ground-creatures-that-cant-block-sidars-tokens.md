# Ground creatures that can't block Sidar Kondo's tokens (#8392)

`Config.ReadAttackerBars` (`blocker_bars.go`) reads the view's
`cant_block_attackers`, so a creature that Sidar Kondo of Jamuraa's rule
keeps from blocking a creature with power 2 or less is not counted as a
blocker of one. The bot152 window (seed 1522000, turn 8, seat 2: thirteen
1/1 tokens kept home at a seat on 13 life) is rebuilt by hand in
`blocker_bars_test.go`. The partner decks of the audit are not curated
decks, so the measurements below dealt them from a local list: Sidar Kondo
and Kodama of the East Tree on selesnya-tokens, Akiri and Bruse Tarl on
boros-voltron, Halana and Alena on gruul-counters, and Tymna and Vial Smasher
on mardu-vampires. Each list has one basic land fewer, to make room for the
second commander. No curated deck holds Sidar or one of the eight cards
whose own rule now declares a bar, so the curated games can't change.

| measurement | seeds | games | result |
|---|---|---:|---|
| the audit table (Akiri and Bruse, Halana and Alena, Sidar and Kodama, Tymna and Vial Smasher), four heuristic seats, rotated, lockstep, develop `42e0a17a4` then the branch | 1522000–1522007 | 8 + 8 | the Sidar seat's attacks with a creature of power 2 or less: 38 of 80 offered → 47 of 52. Its declare-attackers windows passed with one on offer: 16 → 4. 5 of 8 games changed. The winning decks are the same (Tymna and Vial 3, Akiri and Bruse 3, Halana and Alena 2, Sidar 0) |
| head to head against `heuristic-attackbarsblind` on three tables with the Sidar deck (with the other three partner decks; with selesnya-tokens, mono-white-weenie, orzhov-aristocrats; with mardu-vampires, gruul-counters, boros-voltron), both seatings, rotated, lockstep | 1523000–1523007 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0. Pairs 5 / 5 / 14 split. The Sidar deck won 5 of 24 holding the read and 6 of 24 without it |
| `boteval strength --seeds 8` against the pin, develop `42e0a17a4` then the branch | 1524000–1524007 | 48 + 48 | 33 / 48, 68.8% (54.7–80.1), Elo +137 both. All 48 games are the same (winner and turn). Suite 2689 / 2894 both (pin 890), 0 new misses |

The games can't tell the fix from noise, and the Sidar deck loses most of
its games either way. The fix is kept because the old price counted blocks
that the rules forbid.
