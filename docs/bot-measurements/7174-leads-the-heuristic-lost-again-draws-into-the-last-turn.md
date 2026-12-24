# Leads the heuristic lost, again: draws into the last turn (#7174, S75)

#3615's `closeout2` lane repeated closeout1's audit on develop `a27a19a08`
(roll-up 25), 2026-12-22 UTC: 365 all-heuristic four-seat games on new
mixed lineups (a curated or wide deck, a precon, a curated or wide deck and
a precon, drawn with Go's `math/rand` seeded 152000 and 154400), seeds
152000 + 100·*t* + *g* (24 tables × 10) and 154400–155605 (13 tables, the
run stopped at 125 games), lockstep, turn budget 60, `BlockGrace` off, no
stalls, 12.4 rounds a game.

| definition | leads | won | lost |
|---|---:|---|---|
| closeout1's clear lead (two own turns in a row) | 61 | 59, 97% (89–99%) | 2 |
| a looser one, written before it was read: one own turn, power 1.25× | 174 | 150, 86% (80–91%) | 24 |

Of the 24 looser losses, 10 were opponents' wipes (Farewell, Austere
Command, Toxic Deluge, Blasphemous Act, Kindred Dominance), 6 of them
against selesnya-tokens, which commits its board; 4 were decking (2 the
ramp and landfall drain of #7124, 1 Treasure Cruise into the last turn,
below, 1 optional self-mill, #7175); 2 were all-out swings that two
opponents' crack-back then killed (#6791); 1 commander damage behind a
tap-down spent on the bot's own turn; 7 were not diagnosed.

## A draw spell cast into the library's last turn (#7174)

Seed 152706: esper-control on 55+ life at a group-hug table, its library
losing three or more cards a turn, cast Ambition's Cost at 13 cards,
Divination at 10 and Treasure Cruise at 4 (or, in another run of the same
deal, at 2), and decked at its next draw step against an opponent on 3–20
life. Two gaps let it: the library clock prices cards drawn under its floor
at nothing, not as the turn they cost, and a draw past the last card,
priced as the loss it is, was lifted back to `SpellFloor` as an untargeted
spell (+0.10 after the card), so the turn plan cast it beside Feed the
Swarm.

`Config.DrawsKeepNextTurn` (`library_next_turn.go`,
`heuristic-drawspastnextturn` without it): a draw the bot chooses that
leaves its library fewer cards than the next turn's clock (rounded up, at
least one) is refused like a draw past the last card, and a spell whose
draw is refused is not lifted to the floor.

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-drawspastnextturn`, 4 tables: esper-control with group-hug; group-hug with dsc-death-toll and jund-landfall; dsc-death-toll with jund-landfall and orzhov; simic-ramp with group-hug | 157000–157015 | 128 | 64 / 64, 50.0% (41.5–58.5), Elo +0 | 0 / 0, 64 split |
| against the pin, the first two tables; develop `a27a19a08` on the same deals | 158000–158007 | 32 | 23 / 31 decided, 74.2% (56.8–86.3), Elo +183, 1 draw; develop the same, every game the same winner, 1 a turn later | 8 / 0, 7 split |
| strength suite | | 1,233 positions | 1,085 on the branch and on develop; judged 720 / 868, no new misses | |

The head to head is noise and changed no winner: the window is rare (on
those tables the bot seldom casts a draw that close to the bottom). The
switch is kept because it removes a clearly wrong decision, with no
regression in games or the suite. #7175 (an optional "mill three?" at 3
cards, and Skola Grovedancer's mill as a mana sink) needs a declaration on
the prompt and the row first.
