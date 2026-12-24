# A first-strike gang in the race's defender (#7845)

`Config.RaceFirstStrikeGang` (`race_first_strike_gang.go`, read in
`anchoredGang`; off = `heuristic-without:RaceFirstStrikeGang`). The race's
and the attrition search's model of the defender (`RaceFindsGangKill`,
#7545) built every gang round a blocker that lives through blocking the
attacker alone. First strikers that each die to the attacker, but
together destroy it before it deals damage (CR 510.4), were never seen.
Now `anchoredGang` also tries the cheapest first strikers able to block
it until together they destroy it first (`diesFirst`). That gang is
priced on `lossValue` like the anchored ones, and `gangTheBest` keeps it
only when the defender is better off.

Found by bot62 (#3615 round 11): 60 all-heuristic four-seat games on
develop `f3af525c1` (roll-up 66), lockstep, rotation, `--block-grace 0`,
turn budget 40, `GOMAXPROCS=1`, decision log `all`, `work/s82-cards` dump
with its 35 `reversible_card` printings flattened.

## Replay

| window | develop | branch |
|---|---|---|
| 6262400 turn 21, seat 0's declare attackers (mono-green-stompy at mono-white-weenie on 29) | `two-turn race — 28 now + 8 next turn`: Old Gnawbone, Polukranos and Annoyed Altisaur attack. Knight of the White Orchid and Thalia, Heretic Cathar double-block Altisaur and kill it for nothing | `two-turn race — 22 now + 8 next turn`: Old Gnawbone and Polukranos attack, and Altisaur stays home |

`TestRaceDefenderSeesAFirstStrikeGang` is the board cut down. With the
switch on, Altisaur is dead and both first strikers live. With it off,
Altisaur lives. There is no gang when 5 first-strike damage can't kill a
6/6, when the attacker strikes first itself, or when one blocker is not a
first striker. `TestATradingDefenderNeverHelpsARace` still holds.

## Head to head

Four-seat Commander at 40 life, two seats with the switch and two without,
both seatings of every deal, rotation, lockstep, `--block-grace 0`,
`GOMAXPROCS=1`, turn budget 40. Tables: `mono-green-stompy, boros-voltron,
mono-white-weenie, gruul-counters` (seeds 7845000–011) and `boros-voltron,
mono-green-stompy, mardu-vampires, mono-black-aristocrats` (seeds
7845100–111).

| games | decided | on wins | share | 95% CI | Elo | deal pairs on / off / split |
|---:|---:|---:|---:|---|---:|---|
| 48 | 48 | 24 | 50.0% | 36.4–63.6% | 0 | 0 / 0 / 24 |

There were 0 stalls. In every deal the same deck won on the same turn in
both seatings, so the deck decided every deal and no strength change
shows. The fix removes a clearly wrong read: an attacker sent into a free
double block that its own model said nobody would make.

## Strength

`boteval strength --seeds 8` (curated) against the pin (`7f9090ce8b6f`),
develop `f3af525c1` and the branch: identical. Both are 31 / 48, 64.6%
(50.4–76.6%), Elo +104, pairs 11 / 4 / 9, and all 48 games have the same
winner, deck and turn. Suite 2365 / 2754 on both (pin 821), 0 new misses.
