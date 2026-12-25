# A combat saving counted once was not kept (#7808, S75)

**Not shipped, by owner decision (2026-12-25):** it cost no measurable strength
and showed no gain. The code was never merged; it is commit `414bd25a2a`, and
this file keeps the numbers so the idea is not measured twice. File names,
switches and tests named below are that commit's.

The rule, `BestPickSavingOnce`: a removal card leaves a pick in combat with the
bot for its best held pick when that pick is worth more than
`InCombatPickRatio` (2.0) times the pick's price, plus what removing it saves
this combat. Today the ratio doubles the saving as well. The rule acted about
once in 50 four-bot games, and the head to heads never reached a window where
it acts.

## What kept the weak pick

Every window was replayed on its own commit (`e243a22fb`) and priced again on
develop `30cde900da`; the prices are the issue's.

| window | price of the pick | saving | best held pick | bar today | what keeps the weak pick | with the rule |
|---|---:|---:|---:|---:|---|---|
| 580012 T7, Infernal Grasp at Nightmare Shepherd | 5.37 | 5.28 (4 life at 9) | Ulamog's Dreadsire 17.39 | 21.30 | the ratio, doubling the saving | goes at the Dreadsire (bar 16.02) |
| 580020 T7, Terminate at Ms. Bumbleflower | 2.08 | 4.38 (Professional Face-Breaker lives) | Lamentation 6.35 | 12.92 | the saving: price and saving alone are 6.46 | the same |
| 580042 T7, Path to Exile at Benthic Biomancer | 1.72 | 2.46 (the blocked face-down attacker lives) | Ant Queen 4.20 | 8.36 | the saving: 4.18, and the 1.0 margin | the same |
| 580044 T10, Reality Shift at Olivia | 3.48 | 0.36 | Kamber 7.56 | 7.68 | the ratio | goes at Kamber (bar 7.32) |
| 580013 T9, Beast Within at Keiga | 5.01 | 0.60 | Nighthawk Scavenger 6.68 | 11.22 | the ratio | the same |

On the merge with develop `59eea48137` the answers are the same but for 580044,
where develop now prices Olivia at nothing and the bot passes.

None is an early return. In 580020 and 580042 the pick is one of the blockers
that together kill the bot's attacker, so its removal is worth the pick and
that attacker, which is as much as the better target. By the issue's own test
(price plus what the combat is worth) those two casts are right, and no rule
here moves them. The eight attackers at the bot listed on #6767 stay too: by
their listed prices the ratio on the price alone keeps each of them.

The issue asks that the card be held. It goes at the best pick now instead, as
#6767 has it: a held card often never fires. Holding was tried again here
(candidate C) and did worst.

## Never on a dangerous attack

The bar is the old one when the attacker's hit is half or more of the bot's life
or of what is left on its commander-damage track, when an attacker at the bot
has infect, toxic or double strike or is a commander about to deal lethal
commander damage, when the bot blocks the attacker, and when a combat damage
trigger is declared on it. An attack that is lethal by life is answered as
before. `TestADangerousAttackerIsAnswered` has a view for each;
`TestACombatSavingCountsOnce` is 580012's shape and fails with the switch off.

## Choosing the rule

The candidates, the seeds and the rule for choosing were written down before
any candidate had acted in a game:

- A: move when the best pick beats price plus saving by `HeldPickMargin`, no ratio.
- B: the ratio on the price only (the rule measured here).
- C: A's test, but the card stays in hand.

A game in which a rule never acts is the same game with it off, so the
comparison was a paired replay. Four of today's heuristic play a lockstep
game; where a candidate would have acted in a seat, the same deal is played
again with the candidate in that seat only, and the question is whether that
seat wins.

| run | games | candidate | seats it acted in | won with it on | won with it off | gained / lost |
|---|---:|---|---:|---:|---:|---|
| comparison, 17 tables, seeds 780800–780811 | 204 | A | 22 | 5 | 7 | 0 / 2 |
| | | B | 2 | 0 | 0 | 0 / 0 |
| | | C | 22 | 4 | 7 | 0 / 3 |
| fresh, 14 tables, seeds 784000–784035 | 504 | B | 11 | 0 | 1 | 0 / 1 |
| | | A, for the record | 58 | 9 | 11 | 4 / 6 |

B was chosen on the first block: the best net result. A lost more than it
gained in both blocks, 4 to 8 in all. That is too few to call it weaker, but it
gives no reason to widen the rule. The 17 tables are the six precon tables, the
eight mixed precon tables of #7808 and #6767, and the three curated ones; the
fresh block leaves the curated ones out.

Two starts were thrown away. The first comparison was a plain head to head of
A, stopped after 40 games in which it had not acted once. The first paired run
(204 games) was played by a driver that had not linked the card catalog, so
cards had no effects. The fixed driver replays `boteval arena`'s games exactly
(checked on seeds 580010–580013). Three of the 708 all-heuristic games ended with
no winner (780800 on table 6, 780804 on table 13, 784026 on table 12). The
rule would not have acted in any of them. A rerun of 780800 on develop's own
play was still going after eight minutes, a fault of develop's.

## Confirming it

Scryfall default cards of 2026-12-23 with `reversible_card` printings
flattened, lockstep, rotation, turn budget 60, Wilson 95% intervals, no stalls
in these runs, all on develop `30cde900da` plus this change. That is before
`BestPickAtWalkers` (#6767) was merged, so an attacker at the bot's
planeswalker was answered as before in every game here. The merge keeps
`BestPickAtWalkers`' own bar for that attacker, with the ratio on the saving
too: the lower bar would let a 2/2 kill a planeswalker on 2, and nothing here
measured that (`TestAPlaneswalkersAttackerKeepsTheOldBar`).

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:BestPickSavingOnce`, precon | 781000–781011 | 144 | 72 / 72, 50.0% (41.9–58.1); every deal split |
| the same, curated | 782000–782023 | 144 | 72 / 72, 50.0% (41.9–58.1); every deal split |
| against the pin, curated, on | 783000–783023 | 144 | 95 / 49, 66.0% |
| the same deals, off | 783000–783023 | 144 | 95 / 49; all 144 games the same |
| against the pin, precon, on | 783100–783107 | 96 | 60 / 36, 62.5% |
| the same deals, off | 783100–783107 | 96 | 60 / 36; two games differ, one win gained and one lost |

Both head to heads are the same games twice over: the rule never acted in them,
so they show nothing about it. The evidence is the 13 seats of the paired
replay and the two pin games.

Strength suite: 2485 of 2752 on `30cde900da`, and 2545 of 2774 on the merge with
develop `59eea48137`, which is develop's own count. On both, no position's
answer differs between the switch on and off.

## What became of the target and the bot

The 13 replayed seats, on against off:

- With the rule on the better target left the board that turn in 12 of 13. In
  the other, Nightmare Shepherd was still there four turns after Terminate.
- With it off the better target went on to attack the bot in 6 of 13 (Bane of
  Progress for 14 once). In four it left the board that same turn anyway.
- With it on the spared attacker attacked the bot again on a later turn in 6 of
  13.
- The bot was out later in 3, sooner in 1 and on the same turn in 8. The
  thirteenth it won with the rule off and lost with it on (seed 784013): Reality
  Shift at Tarmogoyf (+4.43), not at Ulalek (+2.08), at 40 life on turn 4.

What the games cannot show: whether the rule helps. Thirteen seats, most of them
losing the game either way, would not show a small loss either.
