# Combat in four-player games (#3615, S75)

A baseline-and-diagnose pass on the curated decks, aimed at combat: whom to attack and with what, the crack-back, blocks, first
strike and deathtouch, commander damage, kills across several seats.
The dump and the three tables are the second pass's. All runs: develop
`7f9090ce8`, four seats, `--rotate --lockstep`, turn budget 60,
2026-12-13 UTC. No game stalled, drew or hit the turn budget.

The baseline, all four seats `heuristic`, seeds 1000–1047 on each table
(144 games), is the fourth pass's final run game for game, so its
table is not repeated here.

Decision logs of 24 baseline games (seeds 1000–1007 on each table) were
read for combat mistakes. They held 663 attacks and 74 blocks:

1. **Attacks priced as though both creatures strike at once.**
   `attackValue` asked `kills` both ways of each blocker. Jegantha (5/5)
   went into Baneslayer Angel (5/5, first strike), Adeline (8/5) into
   Aurelia (6/4, double strike) and Tiamat (7/7) into Aurelia (7/5,
   first strike), each priced as a trade at worst; each died and killed
   nothing. `AttackStrikeOrder` (`strike_order.go`, kept).
2. **A split kill.** Mono-red sent Purphoros, Fanatic of Mogis and three
   Goblins at a seat on 5 behind two blockers, and what was left could
   not get through the other killable seat's one blocker. Five Goblins
   and the three big creatures would have killed both. It happened once
   in the 24 games. A plan that splits the swing, smallest attackers
   first, was measured and dropped (below).
3. **The crack-back.** Of 150 ordinary attack turns (not an all-in, a
   race or an attrition plan), 6 took the round's crack-back (every
   opponent swinging everything into what is home, the race's estimate)
   from short of the seat's life to enough for it, and the seat died
   before its next turn in 4 of them, against 5 deaths in the other 144.
   A seat on 9 swung its Ape and Oracle of Mul Daya and died to six
   goblins those two would have held to 6. Keeping that creature home
   was measured and dropped (below), as the third pass's version was.
4. **Checked and left alone.** Every one of the 22 eliminations in
   combat where the seat had an untapped creature and did not block had
   no legal block (fliers, `cant_be_blocked`). Two attackers of 663 died
   unblocked, so tricks into an attack are not a cost in these decks.
   Commander damage could kill in 4 attack windows, all Aurelia, and the
   bot took each. The "missed lethal" turns were all a kill a turn later
   or the analyser's own approximation, apart from the split above.

Head to head, the change against the same build with it off, two seats
each, both seat orders on each table, seeds 2000–2047:

| Change | Games | Wins on / off (of seat-games) | Direct measure, on / off |
|---|---:|---|---|
| `AttackStrikeOrder` (kept) | 288 | 142 / 146 of 576: 24.7% (21.3–28.3) vs 25.3% (22.0–29.1) | attackers that died to a first- or double-striking blocker without killing it: 8 vs 20, in 56 logged games (seeds 1000–1007 on each table and 1008–1039 on table B, all four seats on one build) |
| split kill plan (dropped) | 288 | 143 / 145 of 576: 24.8% vs 25.2% | kills in the 24 logged games: 30 vs 32 |
| crack-back hold (dropped) | 288 | 148 / 140 of 576: 25.7% (22.3–29.4) vs 24.3% (21.0–28.0) | deaths before the next turn after an ordinary attack, 24 logged games: 13 vs 14; the hold cut the flip turns from 8 to 2, and the deaths moved to other turns |

Four of the baseline's losing attacks joined the strength suite as
`strike-order-*` positions (tags `combat`, `attack`): Jegantha into
Baneslayer Angel, Adeline into Aurelia, and Tiamat and Neriv into
Aurelia. Each rejects that one attack and accepts every other move.
Today's heuristic passes all four and the pin none: on the develop
this was measured on, the suite went from 202 of 228 for both to 206 of
232 today and 202 of 232 for the pin. Two
Bristling Hydra attacks into first strikers were left out, because its
energy pump could have saved it.

None moves the win rate beyond noise: in most games the two builds make
the same decisions, so one seat order mirrors the other almost seat for
seat. The strike-order change is kept on the bar the earlier passes
used, since it removes waste you can measure (20 to 8, about 2.3
standard errors) at no measurable cost. The two dropped changes were
removed, not shipped off. `heuristic-nostrikeorder` seats today's
heuristic with the strike order off. Reports and decision logs stayed on
the cloud machine.
