# A minus into a signature Bolt (#8691, #8522, S75)

`Config.ExposedLoyaltyBestLine` and `Config.SignatureBurnReach`
(`exposed_loyalty.go`). Both are **off** in `DefaultConfig()` and
`BaselineConfig()`. `heuristic-with:ExposedLoyaltyBestLine+SignatureBurnReach`
plays them. Lane oath8 built them for #8691. Measured head to head, they didn't
beat noise, so they stay off. This page records why.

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

## What's left (#8691 stays open)

- A reading of the changed decisions themselves: run both policies' decision
  logs on the same seeds and judge each changed minus. 96-game head to heads at
  this table size can't separate a few points either way.
- The 0.5 chance per opponent (`exposedChance`) is the attacker's. Burn needs
  no attack and gets past blockers, but it isn't always aimed at the walker,
  and the switch prices it the same way. A separate, measured chance for burn
  may be what the charge is missing.
- Switching the pair on in `DefaultConfig` needs a head to head that shows no
  regression.

## Lane bot229: the walker comes back (not kept)

`Config.ExposedCommanderComesBack`, off in `DefaultConfig()` and
`BaselineConfig()`. It caps the charge's worth for the bot's own commander
walker at 2 × `CommanderTax`, the cap `net_removal.go` puts on removing an
opposing commander, because the walker comes back from the command zone
(CR 903.9a) at the tax (CR 903.8). Garruk on 3 beside a castable Bolt is
charged 1.00 for his −1 in place of 2.50. It was measured on develop `ab4f50e11`, with the same
tables, seeds and flags as oath8 above.

How often a castable signature Bolt is aimed at a walker that it can finish
(today's heuristic, all four seats, seeds 229100–229123 on table B and
229200–229223 on table A): in 25 of 33 turns where an opponent's walker
on 3 or less was a legal Bolt target, a seat cast its Bolt at one (76%).
That is above the attacker's `exposedChance` of 0.5. So a cut in the price
of a death has to answer to a sure-ish loss, not only a likely one.

| run | games | with the switch | pairs |
|---|---:|---|---|
| `ExposedCommanderComesBack` alone | 96 | 49, 51.0% (41.2–60.8%) | 4 / 3 / 41 |
| … with `ExposedLoyaltyBestLine+SignatureBurnReach` | 96 | 47, 49.0% (39.2–58.8%) | 3 / 4 / 41 |

On table B, 18 and 12 of the 24 deals in each seating played out as they
did with all four seats on today's heuristic (the same winner on the same
turn), so the switch rarely changes a game. Neither run beats noise, so the
switch stays off. The seating mattered more than the policy: in one seating
of table A the switch's seats won 19 of 24, and in the other 5 of 24.
