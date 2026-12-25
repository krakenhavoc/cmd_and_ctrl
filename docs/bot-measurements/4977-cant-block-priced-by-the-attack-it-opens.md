# "Can't block" priced by the attack it opens (#4977, S75)

"Can't block this turn" was declared as a bare harm, the same as Tragic
Slip's -X/-X, so each pick was priced as removal: Daring Discovery at
three 4/4s was 22.08, against 3.90 for the attack its three creatures
open (`TestDaringDiscoveryIsWorthTheAttacksItOpens`). The four
can't-block cards now declare `cant_block`, and `PriceCantBlock`
([bot.md](../bot/purposes-what-a-spell-or-an-ability-does.md)) prices a move's can't-block picks by
the swing they open before blockers and by nothing after. It **ships
off**: the arena below found the price a loss. `heuristic-cantblock`
seats today's heuristic with it on. The position tests
(`heuristic/cant_block_test.go`) and the whole-engine test
(`aiseat/cant_block_bot_test.go`, the real Daring Discovery at both of an
opponent's 4/4s before the bot's two 3/3s swing for six) hold the price
itself: one blocker of three opens nothing, all three open the attack,
after blockers or on an opponent's turn it is worth nothing, it adds
`LethalBonus` when it opens the kill, and Tragic Slip and Duel Tactics'
kill keep their price with it on or off.

No curated deck holds a can't-block card, so the 2026-11-05 UTC runs
used develop `ee606a09` plus #4977 and the synthetic `--decks
cantblock-battle` (BattleDeck with four Daring Discovery and four
Untimely Malfunction in place of six Bears and two Ogres) at all four
seats, rotation and lockstep. Every game ended with a winner and none
stalled.

First, curated-arena.sh's shape (16 games, seeds 1000–1015) with all four
seats on one policy:

| Policy | Daring Discovery taken / offered | Untimely Malfunction taken / offered | Stranded own turns | Mean turns |
|---|---|---|---|---|
| price on | 46 / 166 | 68 / 2,057 | 70 of 786 (8.9%) | 15.5 |
| price off (today) | 61 / 63 | 79 / 194 | 14 of 758 (1.8%) | 14.1 |

Then one head-to-head with decision logs: two seats with the price on
against two without, seeds 2000–2047 (48 games). The four-seat null rate
is 25%.

| Policy | Wins / 96 seat-games | 95% CI | Daring Discovery cast at 0 / 1 / 2 / 3 creatures | Untimely Malfunction's third mode |
|---|---|---|---|---|
| price on (`heuristic-cantblock`) | 19, 19.8% | 13.1–28.9% | 11 / 73 / 0 / 0 | 40, 2 of them at declare attackers |
| price off (today's `heuristic`) | 29, 30.2% | 21.9–40.0% | 0 / 22 / 43 / 4 | 101 |

Two seats of one policy share a game, so these trials are not
independent and the intervals are conservative; they overlap, so the
loss is a direction, not a result. Two of the decision logs' lines were
truncated and are not counted. The removal price casts Daring Discovery
in the first main phase it can, at the two or three biggest creatures
the enumerator offers; the attack price waits for a board where the
picks open a swing and then, among the twelve target sets the enumerator
offers (`legal.MaxExpansionPerSource`), most often finds one creature
whose absence lets an attacker through. It also holds Untimely
Malfunction, which sits in hand on most turns (the stranded mana above).
A swing priced across opponents, or a target-set walk that keeps the
pair a can't-block spell needs, is the next thing to measure before
turning the switch on. The heuristic, aiseat, botarena, protocol and
effects package tests and docsguard passed. Reports and decision logs
stayed on the authoring machine.
