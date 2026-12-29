# A held counter is not a spent one (#9957, S75)

bot302's audit of ADR 0246's counter play-around (round 11, #3615 section A).
The ADR's `counterChance` (`counter_wary.go`) estimates the chance an
opponent *holds* a counter it can cast now. The key-spell rule read that
number as the chance the spell *is countered*, and held or baited once the
table's risk reached 0.40. The ADR calls its constants "first estimates …
open to tuning on later evidence". This file is that evidence.

- **heuristic** `Config.CounterRiskSpent` (`counter_spent.go`): on in
  `DefaultConfig`, off in `BaselineConfig`. `counterChance` is scaled by
  `counterSpentShare` (0.35) before the table's risk is combined, so the
  rule prices the chance a counter is spent on the key spell. A counter the
  bot knows is in a hand (`ReadKnownCounters`, #8425) keeps its own share.
  Off: `heuristic-without:CounterRiskSpent`.

## Found

52 four-seat lockstep heuristic games on develop `3bcdf3764`, `--rotate
--block-grace 0 --turn-budget 40 --oracle-text --decision-log-mode all`,
`work/s82-cards` dump:

| table | seeds |
|---|---|
| esper-control, izzet-spellslinger, wubrg-dragons, gruul-counters | 302200–302207, 302300–302311 |
| selesnya-tokens, azorius-counters, golgari-reanimator, mardu-vampires | 302100–302107, 302400–302411 |
| mono-red-aggro, simic-ramp, esper-control, mono-black-aristocrats | 302500–302511 |

The rule acted 70 times: 36 baits, 29 holds that passed and 5 holds that
cast something else.

**Key spells cast, by the risk the rule reads.** A key spell here is a
commander, or a card of mana value 4 or more, cast in the bot's own main
phase with the stack empty, with the bot above 10 life. The risk is
recomputed from each decision's view with ADR 0246's formula. "Countered"
means a counter log entry named the spell. "Held" means an opponent's hand
(from its own view) had a counter its untapped mana sources could pay for.

| table risk | casts | mean risk | countered | Wilson 95% | a castable counter was held |
|---|---:|---:|---:|---|---:|
| 0 | 452 | 0.00 | 2 (0.4%) | 0.1–1.6% | 46 |
| 0–0.20 | 328 | 0.11 | 17 (5.2%) | 3.3–8.1% | 143 |
| 0.20–0.40 | 125 | 0.30 | 8 (6.4%) | 3.3–12.1% | 84 |
| 0.40 and up | 21 | 0.53 | 4 (19%) | 7.7–40.0% | 10 |

Above zero the estimate adds up to 85.8 expected counters, and 29 came:
**0.34 of the risk the rule reads**, which is `counterSpentShare`.

**What the held spells did.** Of the 23 key spells the rule held for a
later turn, 15 were cast later and not countered, and 1 was countered
(Wurmcoil Engine: held in seed 302407, round 14, countered in round 15). 7
were never cast before the game ended: Wurmcoil Engine (302207 round 9,
302305 round 10), Consecrated Sphinx (302305 round 12), Mycoloth (302310
round 9), Armorcraft Judge (302303 round 10), Veyran, Voice of Duality
(302311 round 13) and Myr Battlesphere (302404 round 10). The round is
the one the rule first held it in.

**The estimate of a held counter.** Per opponent, at each active seat's
first main-phase decision (5,745 readings):

| `counterChance` | readings | mean | a castable counter was held | Wilson 95% |
|---|---:|---:|---:|---|
| 0 | 4,411 | 0.00 | 4.9% | 4.3–5.5% |
| 0–0.15 | 778 | 0.08 | 26.3% | 23.4–29.6% |
| 0.15–0.25 | 338 | 0.19 | 53.3% | 47.9–58.5% |
| 0.25–0.35 | 68 | 0.31 | 61.8% | 49.9–72.4% |
| 0.35–0.50 | 105 | 0.42 | 42.9% | 33.8–52.4% |
| 0.50–0.70 | 43 | 0.59 | 60.5% | 45.6–73.6% |

The held estimate is low on these counter-heavy tables (the per-card share
is 0.03, three counters in 99), but a held counter is seldom spent on the
bot's key spell. The rule decides on the spent number, so that is the one
the switch corrects. Held for a turn, a castable counter was there at the
bot's next main phase 8 times in 28, down from 14 in 28: about what
`counterWaitRiskShare` (0.5) assumes. That part of the ADR holds up.

## Measured

**Head to head**, two seats with the switch against two without, rotated
over the same three tables, 12 deals each (seeds 302600–302611), both
seatings, `boteval strength --current heuristic --baseline
heuristic-without:CounterRiskSpent`, 0 stalls:

| table | games | with the switch | share | Wilson 95% |
|---|---:|---:|---:|---|
| esper-control, izzet-spellslinger, wubrg-dragons, gruul-counters | 24 | 12 | 50.0% | 31.4–68.6% |
| selesnya-tokens, azorius-counters, golgari-reanimator, mardu-vampires | 24 | 11 | 45.8% | 27.9–64.9% |
| mono-red-aggro, simic-ramp, esper-control, mono-black-aristocrats | 24 | 12 | 50.0% | 31.4–68.6% |
| **all** | 72 | 35 | 48.6% | 37.4–59.9% |

Pairs (the two seatings of one deal): 0 won by the switch in both, 1 by
the baseline in both, 35 split. The seating decided the game far more
often than the switch did. Mean turns of a win: 12.5 against 12.6.

**Against the pin**, `boteval strength --tables curated --seeds 4`, on
develop `3bcdf3764` and on the branch: the same 24 games on both, 14 of 24,
58.3% (38.8–75.5%), Elo +58. The strength suite is 2804 of 2994 on both,
with no new misses in any area (judged 2384 of 2574).

**Verdict.** The head to head is level, and the switch changes few games at
a heuristic table. It is kept because it removes a decision ADR 0246's own
test gets wrong once it reads the measured number. At the risk the rule
held at (a mean 0.53 read, 19% met), casting now is worth 0.81 of the
spell, and waiting a turn is worth 0.75 × (1 − 0.095) = 0.68 of it. The
share was measured against heuristic opponents only. A human table may
spend its counters on key spells more readily, and the share should be
measured again once there are human games to read.

