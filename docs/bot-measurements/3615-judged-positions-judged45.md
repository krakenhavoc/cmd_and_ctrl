# Judged positions, judged45 (#3615, S75)

judged43's method on develop `4050abe0a` (roll-up 50), on cube and
combat tables. 128 all-heuristic four-seat games on 16 new lineups drawn
with Python's `random.Random(7511000)` and checked against every lineup
named on #6980 and in this file: twelve of four of tapaudit11's 40-card
`ta11c-*` cube decks and four of two cube decks beside two combat
curated or wide decks that judged43 did not play (mono-green-stompy,
jund-landfall, selesnya-tokens, mardu-vampires, dimir-ninjas). Table *t*
(1–16) played 8 games at seeds 7511000 + 100·*t* + *g*, *g* = 0–7
(`--rotate --lockstep --block-grace 0`, turn budget 60,
`--decision-log-mode all`, decks from the `work/s82-cards` dump with its
35 `reversible_card` printings flattened and its art-series rows
dropped; the cube decks were built into the measuring binary only). No
earlier round used these seeds. 0 stalls, 0 draws.

The sample is judged43's (two or more distinct non-mana moves, no two
sharing a label; ×4 for a seat that lost, ×3 for rounds 4–10, ×1.5 for
three or more non-mana moves; at most one window per game and kind;
London mulligans, trigger orders, combat damage assignment and commander
returns left out), with the combat quota per table: 4 attack, 4 block, 2
target, 1 cast, 1 activate, 1 choice (`random.Random(7511022 + t)`). The
decision log's `turn` field is the table's round, so the ×3 weighted
rounds 4–10. 208 windows, all rendered. Eight blind passes judged them
(two tables each), with the oracle text of every card in view. Two
second reviews re-derived the 13 clear windows the bot got wrong, with
its move and the rest of the turn shown: 7 kept, 2 arguable (Twinblade
Assassins and two more kept home at 25 life beside a crack-back, and a
Hemosymbic Mite kept home behind an attack that was already exactly
lethal) and 4 where the judge was wrong (Maximize Altitude and the
Signet were both cast that turn; Goblin Maskmaker is stolen only at an
upkeep two turns away; only one blocker could stop the flying
Skybonder; and the bot added Vito to the Vampire's block, which killed
Loki). `suite run` reproduced the in-game pick on all 112 clear
windows.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees |
|---|---:|---|---:|---:|
| attack | 64 (35, 0) | 29 of 29 (100%, 88–100) | 0 | 27 |
| block | 64 (29, 0) | 33 of 35 (94%, 81–98) | 2 | 30 |
| target | 32 (14, 0) | 16 of 18 (89%, 67–97) | 2 | 10 |
| cast | 16 (7, 0) | 9 of 9 (100%, 70–100) | 0 | 9 |
| activate | 16 (6, 0) | 9 of 10 (90%, 60–98) | 1 | 9 |
| choice | 16 (5, 0) | 9 of 11 (82%, 52–95) | 2 | 8 |
| **all** | **208 (96, 0)** | **105 of 112 (94%, 88–97)** | **7 (3.4%, 2–7)** | **93** |

Over all 208 windows the miss rate is 3.4% (2–7), inside judged43's
4.9% (3–9) and judged41's 4.8% (3–9). Over the clear windows it is 7 of
112, 6.2% (3–12), against judged43's 9.7% (5–17). The judges called 96
windows arguable (46%, judged43 47%), most of them combat. Attacks and
blocks miss 2 of 64 clear windows. The pin misses 19 of the 112, 6 of
the 7 misses among them, so today's lead is 12 windows. Two causes are
new: #7472 (Dire Undercurrents' draw given to an opponent, fixed below)
and #7475 (a Treasure over a Food at 12 life against a 28-power board,
fixed on `feat/bot-r11-judged45-2`). The other misses are evidence on
open issues: #7448 (Elvish Healer's shield on an opponent's creature in
the bot's own upkeep; `feat/bot-r11-judged43-2` passes it), #7141 (a
block on Gustcloak Cavalier over Knight of Glory; no chump that fires
Butcher of Malakir), #7150 (a Clue left uncracked at the last end step)
and #7242 (connive discards a Swamp over a dead Brightstone Ritual).

| window | kind | seed, table, round | cause | issue |
|---|---|---|---|---|
| `judged-085b0d3c-1107-s0` | activate | 7511207, T2, round 6 | Clue not cracked at the last opponent's end step with two lands open | #7150 |
| `judged-dd8c0d85-1404-s2` | target | 7511302, T3, round 8 | Elvish Healer's shield on an opponent's Jewel Thief in the bot's own upkeep | #7448 |
| `judged-f00392f8-928-s3` | block | 7511402, T4, round 5 | Glamer Spinners blocks Gustcloak Cavalier, not Knight of Glory 2/1 | #7141 |
| `judged-ee95b865-1798-s2` | target | 7511907, T9, round 12 | Dire Undercurrents' draw given to heuristic1, the last opponent | #7472 |
| `judged-3f43e1c9-1821-s0` | choice | 7512002, T10, round 10 | connive discards a Swamp over Brightstone Ritual with no Goblin out | #7242 |
| `judged-2eadc212-1765-s2` | choice | 7512207, T12, round 10 | Tireless Provisioner's Treasure at 12 life against 28 power | #7475 |
| `judged-c4dd01c6-1379-s0` | block | 7512303, T13, round 7 | no Vampire chump of Sakashima 7/6 beside Butcher of Malakir | #7141 |

**In the suite.** 26 more `judged` positions, tagged by kind with a
third tag `miss`, `pin-miss` or `agree`: the 7 misses, with the bot's
move as a reject (each but `judged-ee95b865-1798-s2` has a
`known-misses.txt` line naming its issue), the 13 clear windows only the
pin misses, and one agreement per kind. The suite is 2430 positions: on
develop `e08b568af` (roll-up 51) plus the positions, today's heuristic
passes 2001 and the pin 739.

## A "target player draws" pick is the bot's own draw (#7472)

`Config.PricePlayerDrawPicks` (`draw_pick.go`): an undeclared "target
player draws N cards" pick is worth a card each at the bot, less the
life the clause costs it, and a little below nothing at an opponent; an
opponent the draw decks or the clause's life loss kills is the pick (CR
704.5b, 704.5a), and the bot never draws itself out. In judged45's games
all 9 of the bot's Dire Undercurrents draw picks went to an opponent.
`judged-ee95b865-1798-s2` passes and has no known-misses line; the pin
still gives the card away. `draw_pick_test.go` holds the window, the two
kills, the bot's own deck-out and Cerebral Vortex's damage.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-drawpickharm` on the two judged45 tables with Dire Undercurrents' ta11c-01-ub (T9: ta11c-05-wb, ta11c-02-br, ta11c-13-wrg, ta11c-01-ub; T11: ta11c-12-brg, ta11c-17-ubg, ta11c-01-ub, ta11c-10-wub), both seatings, rotated, lockstep | 7513000–7513015, 7513100–7513115 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split (an exact mirror) |
| `boteval strength --seeds 8` against the pin, develop `e08b568af` then the branch with both judged45 changes | 7514000–7514007 | 48 | 29 / 48 on both, 60.4% (46.3–73.0), Elo +73, pairs 9 / 4 / 11; all 48 games the same winner on the same turn |

The suite is 2002 of 2430 (develop 2001, pin 739). The games cannot tell
it from noise: Dire Undercurrents is one card in twenty decks. It is
kept because it removes a clearly wrong decision with no regression in
the games or the suite.

## A Food's life after the next swing (#7475)

`Config.FoodReadsThreat` (`food_treasure.go`): #6901's Food is priced at
the life the bot would be on after the biggest opposing board's next
swing, not at its life now. In judged45's games the bot took a Treasure
in each of its 20 Provisioner picks at 10 to 15 life, whatever the
boards. `judged-2eadc212-1765-s2` (12 life, nothing to cast, heuristic1
on 28 power) passes and leaves `known-misses.txt`; the pin takes the
Treasure. `food_threat_test.go` holds the window, a healthy life against
a small board, and a board of defenders.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-foodlifenow` on two tables with Tireless Provisioner (judged45's T6: ta11c-14-wug, ta11c-10-wub, ta11c-06-ur, ta11c-09-ug; simic-ramp, ta11c-17-ubg, jund-landfall, ta11c-04-wg), both seatings, rotated, lockstep | 7513200–7513215, 7513300–7513315 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs 1 / 1 / 30 split |
| `boteval strength --seeds 8` against the pin, develop `e08b568af` then this branch (both judged45 changes) | 7514000–7514007 | 48 | 29 / 48 on both, 60.4% (46.3–73.0), Elo +73, pairs 9 / 4 / 11; all 48 games the same winner on the same turn |

The suite is 2003 of 2430 against judged45-1's 2002 (pin 739); no other
position changes. The games cannot tell it from noise. It is kept because
it removes a clearly wrong decision with no regression in the games or
the suite.

## A creature a shrink kills has died, and the Confluence window (#7086)

`Config.ShrinksAreDeaths` (`killedPicks` in `kill_drains.go`, bot.md [A
creature a -N/-N kills has
died](../bot.md#a-creature-a--n-n-kills-has-died-7086-s75)): a declared -N/-N
that kills, alone or summed over one move's picks of the creature, pays
the death drains, is worth less by the victim's own death tokens and saves
the bot from the attacker it kills. `shrink_deaths_test.go` holds one
shrink and three stacked ones, indestructible, marked damage and +1/+1
counters, Wurmcoil Engine, an attacker and the bot's own creature; the
pricing tests show the difference with the switch off.

`confluence-b901520d-679-s3` is #7086's window: precon m3c 54505 seating
A at T5, replayed with decision logs on develop `3fbdfe47d`, where the
game reaches the board of the issue again. Eldrazi Confluence's three
+3/-3s go on the 7/8 Benthic Anomaly (exiling the Omo token is accepted
too), not over both. `StackShrinkPicks` and `PriceFlickers` already fixed
it, and `TestEldraziConfluenceStackedShrinkPosition` fails with both off;
the pin misses it. No victim there has a death trigger, so the position
does not depend on `ShrinksAreDeaths`.

The suite is 2050 of 2503 with the new position (2049 of 2502 before it;
pin 750). No games were played for this change alone.
