# A signature spell before its Oathbreaker leaves (#8690, #8522, S75)

`Config.SignatureBeforeOathbreakerExit` (`oathbreaker_guard.go`), on in
`DefaultConfig()` and off in `BaselineConfig()`. Lane oath7 looked for ways the
heuristic fails to protect its Oathbreaker. This page records what it found,
what it kept and what it dropped.

All games used develop `ad95f922e` (roll-up 128) as the base, with four
heuristic seats at `--format oathbreaker`. Settings were rotated, lockstep,
turn budget 40 and `--pressure`, on the `work/s82-cards` dump (`383662320e`).
Each table had 24 seeds. Table A was Elspeth / Tezzeret / Liliana / Kenrith
(85610–85633) and table B was Chandra / Garruk / Elspeth / Kenrith
(85640–85663). These are oath6's seeds. Intervals are Wilson 95%.

## How the Oathbreakers died (base, 48 games, decision logs)

| cause | deaths |
|---|---:|
| combat damage | 94 |
| Lightning Bolt from the command zone (a signature spell) | 22 |
| other burn (Wild Slash 9, Lightning Strike 6, Incinerate 6, Shock 4, Arc Trail 3, others 2) | 30 |
| removal, or the bot's own last loyalty (O-Ring 3, others 4) | 7 |
| not read from the log | 4 |
| **all** | **157** |

The search found these:

- **Blocks.** 29 Oathbreakers died with a block on offer at one of their
  attackers. The three that a block looked able to save were each read from
  the decision. Seed 85641 round 6 was Polukranos with trample. In seed 85632
  round 6, the only blocker was the bot's own Lyra, which would have died. In
  seed 85622 round 9, three chumps were needed. In none of them was the
  bot's choice clearly wrong.
- **Attacks.** In 33 of 90 combat deaths, the creatures the owner had
  attacked with on its own turn would have saved the Oathbreaker. The
  attack decisions were read. Most were all-in kills, a forced attack
  (Rowan Kenrith's +2), or attacks at a walker whose home charge
  (`walkerGuardValue`) was right for the board at the time. Twice a
  race or attrition plan sent attackers while that charge was positive:
  seed 85645 round 4 (Garruk on 2, charge 2.78) and seed 85614 round 6
  (Tezzeret on 5, charge 3.44). Those plans don't read the charge. Two cases
  aren't enough for a fix.
- **A minus into a recurring Bolt** (#8691, not fixed, see below).
- **A minus that locks a castable signature spell** (#8690, fixed here).

## #8690: the fix

Seed 85631, round 7 (turn 27): Rowan Kenrith on 2 used his −2 (+4.58). The bot
was holding Lightning Bolt for an opponent's turn, though it could have cast
it from the command zone at Angelic Field Marshal (+7.20). Rowan went to the
command zone, and the Bolt was locked (rule 906.11). With the switch on, the
replayed decision casts the Bolt first ("… before its Oathbreaker leaves
(+7.20)"). 787 base positions offered a minus ability of the bot's own
Oathbreaker. Replaying them, this is the one decision the switch changes. It
is rare, but the decision was plainly wrong. `TestSignatureBeforeOathbreakerExit`
pins it, and it fails with the switch off.

The head to head was two seats of today's heuristic against two of
`heuristic-without:SignatureBeforeOathbreakerExit`, on the same deals in both
seatings. Both sides had the dropped `SignatureBurnReach` off. Pairs are
deals won by the switch in both seatings / by the other side in both / split.

| run | games | with the switch | pairs |
|---|---:|---|---|
| table A | 48 | 25, 52.1% (38.3–65.5%) | 1 / 0 / 23 |
| table B | 48 | 24, 50.0% (36.4–63.6%) | 0 / 0 / 24 |
| **both** | **96** | **49, 51.0% (41.2–60.8%)** | **1 / 0 / 47** |

Of the 96 games, 95 had the same winner on the same turn as the all-default
base. The one that differs is seed 85631, the game above.

`boteval strength --tables curated --seeds 4` against the pin (`7f9090ce8b6f`):

| | games | result | pairs | suite |
|---|---:|---|---|---|
| develop `ad95f922e` | 24 | 14 / 24, 58.3% (38.8–75.5%), Elo +58 | 4 / 2 / 6 split | 2760 of 2956 |
| this branch | 24 | 14 / 24, 58.3% (38.8–75.5%), Elo +58 | 4 / 2 / 6 split | 2760 of 2956, row for row |

The curated tables are Commander tables, where no card is a signature spell.

## #8691: tried and dropped

Lightning Bolt from the command zone was the commonest single cause of death
above. In three games, a minus left the walker inside a castable opposing
signature Bolt, and the Bolt finished it before its owner's next turn:

- seed 85612 round 9: Liliana went from 6 to 3;
- seed 85656 round 4: Garruk went from 4 to 3;
- seed 85653 round 6: Rowan went from 4 to 2.

`exposedLoyaltyCost` reads only attackers. A switch that added the opposing
spell's declared damage to that seat's reach (`SignatureBurnReach`) was
measured and **not kept**:

| run | games | with the switch | pairs |
|---|---:|---|---|
| tables A and B, the same deals in both seatings | 96 | 48, 50.0% (40.2–59.8%) | 3 / 3 / 42 |

Replaying the 787 base positions, 27 decisions changed, most of them for the
worse. Garruk on 3 beside a castable Bolt took the −1 to 2 over the +1 to 4. The
charge compares the loyalty after the ability with the loyalty now. A walker on
3 is "already in reach" of the Bolt, so the −1 cost nothing, and the +1 got no
credit for moving the walker out of reach. #8691 records what a fix needs: a
charge against the best loyalty reachable this turn.

## What the games can't show

96 games detect only a large change. The fix kept here changed one game in 96.
So this is no evidence of a gain, and it rules out only a large loss. It is kept
because the decision it removes was plainly wrong, and nothing else moved: the
same 95 games and the same strength numbers.
