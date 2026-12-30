# A minus into a signature Bolt (#8691, #8522, S75)

`Config.ExposedLoyaltyBestLine`, `Config.SignatureBurnReach` and
`Config.GradedBurnReach` (`exposed_loyalty.go`). All three are **on** in
`DefaultConfig()` and off in `BaselineConfig()` since bot352 (round 11).
Lane oath8 built the first two. Measured head to head, they didn't beat noise
and leaned below even, so they stayed off until bot352 found why and added the
third (see [Graded reach](#graded-reach-bot352)). `heuristic-without:GradedBurnReach`
plays oath8's summed reading.

## The problem

`PriceExposedLoyalty` (#7720) charges a minus loyalty ability for leaving the
walker inside one opposing attacker's reach. At an Oathbreaker table, an
opponent's damage signature spell is a second source of reach, and a surer one.
It sits face up in the command zone, rule 906.12 brings it back after every
cast, and the wire carries both its damage (`purpose.targets[].damage`) and
whether its owner may cast it (`cant_cast`). Lane oath7 counted 22 Oathbreaker
deaths to a Lightning Bolt cast from the command zone, more than any other card
(#8691). Seed 85656, round 4: Garruk Wildspeaker on 3, beside Chandra with her
Bolt castable, used his −1 for a Beast and stayed on 2.

## The two switches

- **`SignatureBurnReach`**: an opponent's castable damage signature spell
  (`IsSignatureSpell`, no `cant_cast`) adds its damage to that seat's reach.
- **`ExposedLoyaltyBestLine`**: against a seat whose reach includes that burn,
  the minus is charged from the best loyalty the walker could reach this turn,
  which is its loyalty now or after its best plus ability on offer. Without it,
  Garruk on 3 is "already in reach" of a Bolt, so the −1 costs nothing and the
  +1 to 4 gets no credit for leaving that reach. This is the case lane oath7's
  trial missed.

The unit tests (`exposed_signature_burn_test.go`) pin Garruk on 3 (switches on:
the +1; off: the −1 the game played), Liliana, Death's Majesty on 6 (her −3 to 3
is charged), a Bolt that can't be cast, and a walker with no plus on offer.

## Head to head

Two seats with both switches on, against two of today's heuristic with both
off. All four seats were heuristic, at `--format oathbreaker --starting-life 20
--rotate --lockstep --block-grace 0 --turn-budget 40 --pressure`, on develop
`03835e445` (roll-up 130) and the `work/s82-cards` dump (`383662320e`). Each
table ran 24 seeds, in both seatings, so each side played the same deals with
each pair of decks. Table A: Elspeth / Tezzeret / Liliana / Kenrith
(85610–85633). Table B: Chandra / Garruk / Elspeth / Kenrith (85640–85663).
Intervals are Wilson 95%. Pairs are deals won by the switches in both seatings /
by the other side in both / split. Every game ended, with 0 stalls.

| version | run | games | with the switches | pairs |
|---|---|---:|---|---|
| first cut: the best line against every seat | table A | 48 | 22, 45.8% (32.6–59.7%) | 0 / 2 / 22 |
| | table B | 48 | 20, 41.7% (28.8–55.7%) | 1 / 5 / 18 |
| | **both** | **96** | **42, 43.8% (34.3–53.7%)** | **1 / 7 / 40** |
| first cut, one switch at a time (table B): both on against … | … `SignatureBurnReach` alone (what the best line adds) | 48 | 21, 43.8% (30.7–57.7%) | 1 / 4 / 19 |
| | … `ExposedLoyaltyBestLine` alone (what burn reach adds) | 48 | 25, 52.1% (38.3–65.5%) | 1 / 0 / 23 |
| kept: the best line only against a seat with signature burn | table A | 48 | 23, 47.9% (34.5–61.7%) | 0 / 1 / 23 |
| | table B | 48 | 21, 43.8% (30.7–57.7%) | 0 / 3 / 21 |
| | **both** | **96** | **44, 45.8% (36.2–55.8%)** | **0 / 4 / 44** |

How to read it. In the first cut, the best line was taken against every seat,
combat reach included, and it is the switch that cost games: added on top of burn
reach, it won 21 of 48 on table B, while burn reach added on top of it won 25. That is why the kept version applies it only where
signature burn reaches. The kept version is still below even, and its pairs lean
the same way (0 / 4). No run beat noise, so neither switch is on. Lockstep games
diverge after the first changed decision, so the pairs don't show which changed
choice was wrong.

Lane oath7's trial of burn reach alone measured 48 of 96, 50.0% (40.2–59.8%), with
pairs 3 / 3 / 42.

## Strength against the pin

`boteval strength --tables curated --seeds 4`, pin `7f9090ce8b6f`. The curated
tables are Commander tables, where no card is a signature spell, and both
switches are off in `DefaultConfig`, so nothing can change there.

| | games | result | pairs | suite |
|---|---:|---|---|---|
| develop `03835e445` | 24 | 14 / 24, 58.3% (38.8–75.5%), Elo +58 | 4 / 2 / 6 split | 2760 of 2956 |
| this branch | 24 | 14 / 24, 58.3% (38.8–75.5%), Elo +58 | 4 / 2 / 6 split | 2760 of 2956 |

## What oath8 left

- A reading of the changed decisions themselves: run both policies' decision
  logs on the same seeds and judge each changed minus. 96-game head to heads at
  this table size can't separate a few points either way.
- The 0.5 chance per opponent (`exposedChance`) is the attacker's. Burn needs
  no attack and gets past blockers, but it isn't always aimed at the walker,
  and the switch prices it the same way. A separate, measured chance for burn
  may be what the charge is missing.
- Switching the pair on in `DefaultConfig` needs a head to head that shows no
  regression.

## Graded reach (bot352)

### Why the pair leaned below even

bot352 played 36 four-seat table-B games of develop `bdc73eec2` (seeds
352000–352011, 352100–352105, 352200–352205, 352300–352305 and 352400–352405,
oath8's flags, `--decision-log-mode all`). Then it re-decided every seat's
history with the pair on, using `boteval redecide`, which feeds a seat's
earlier windows through the policy and lists each one that decides
differently. Seven Garruk Wildspeaker loyalty windows changed:

| direction | windows | what the pair did |
|---|---:|---|
| −1 → +1 | 3 | Garruk on 3 with a castable Bolt across the table. The +1 to 4 leaves the Bolt short. This is the case #8691 is about (game ff935934, seq 401) |
| +1 → −1 | 4 | Garruk on 3 beside a Bolt **and** an attacker of power 2 or more, where develop took the +1 (game 07281ecf, seq 886; game 6db3f064, seqs 739 and 899; game 5b0be22c, seq 1263) |

The second row is the flaw. `SignatureBurnReach` added the Bolt to the seat's
biggest attacker, so a Bolt and a 2-power Goblin Rabblemaster were one reach of
5. The best line, the +1 to 4, was then "already in reach" too, so the −1 to 2
was charged nothing (+2.11 or +1.48 on the pair, against the +1's 0.98). That
is the riskier line the issue's first trial saw in most changed decisions.

### The change

`GradedBurnReach` reads the burn and the attacker as two reaches
(`burnReachChance`). A walker either one finishes alone is taken with
`exposedChance` (0.5) for each that does. A walker only both together can
finish, the Bolt after an attack that connects, is taken with
`exposedChance`². Garruk on 3 beside the Rabblemaster and the Bolt: the −1 to
2 is 0.75, the +1 to 4 is 0.25, so the −1 costs 0.5 of his worth, as with the
switches off. Garruk on 3 beside a Bolt alone, and Liliana on 6, read as they
did summed. Unit tests: `exposed_signature_burn_test.go`.

### Head to head

Two seats with all three switches on, against two of develop `bdc73eec2`'s
heuristic (where all three were off). Table B, oath8's flags (`--format
oathbreaker --starting-life 20 --rotate --lockstep --block-grace 0
--turn-budget 40 --pressure`), seeds 352500–352571 and 352600–352671 (144
deals), both seatings, `work/s82-cards` dump. Every game ended, with 0 stalls.

| run | games | with the switches | Wilson 95% | pairs (switches both / baseline both / split) |
|---|---:|---|---|---|
| seeds 352500–352571 | 144 | 71, 49.3% | 41.3–57.4% | 1 / 2 / 69 |
| seeds 352600–352671 | 144 | 76, 52.8% | 44.7–60.8% | 5 / 1 / 66 |
| **both** | **288** | **147, 51.0%** | **45.3–56.8%** | **6 / 3 / 135** |
| bot302: the summed pair, seeds 302800–302943 | 288 | 133, 46.2% | 40.5–52.0% | 3 / 14 / 127 |

By seating: 63 of 144 with the switches on the Chandra and Garruk decks, 84 of
144 on the Elspeth and Kenrith decks.

At the same sample size, the lean bot302 measured toward the baseline (pairs
3 / 14) is gone (6 / 3). The run doesn't beat noise. It's kept because it
removes a clearly wrong decision, Garruk's −1 into a castable Bolt that the +1
escapes, with no regression in games.

### Strength against the pin

`boteval strength --seeds 4` (curated Commander tables, pin `7f9090ce8b6f`).
No Commander card is a signature spell, so no window there can change.

| | games | result | suite |
|---|---:|---|---|
| develop `bdc73eec2` | 24 | 16 / 24, 66.7% (46.7–82.0%), Elo +120 | 2858 of 3043, judged 2431 of 2616, 0 new misses |
| this branch | 24 | 16 / 24, the same 24 winners on the same turns | the same, 0 new misses |
