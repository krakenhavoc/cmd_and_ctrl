# A forced attack's mana held for an opponent's turn (#7164, S75)

`Config.HoldForcedAttackMana` (`forced_attack_hold.go`) makes a row that
declares `forces_opponents_attack` (Bident of Thassa) a hold card for
`HoldUpMana`. The blc precon table (animated-army, family-matters,
peace-offering, squirreled-away) was played twice on the same deals with
all four seats the same policy, `--rotate --lockstep --block-grace 0
--turn-budget 60 --decision-log --decision-log-mode all`:

| all four seats | seeds | games | Bident's row offered on an opponent's turn | used there |
|---|---|---:|---:|---:|
| `heuristic-without:HoldForcedAttackMana` | 152000–152047 | 48 | 60 windows | 6, in 4 games |
| `heuristic` | 152000–152047 | 48 | 41 windows | 7, in 5 games |

Develop already used the row there with mana it had left over; every use
in both runs was in the opponent's upkeep. The hold accounts for two of
the seven. In seed 152038 the bot kept three mana in its second main
phase, where the switch off cast Luminous Broodmoth, and forced the next
opponent's attack at +7.64. In seed 152002 it kept them over Fortune
Teller's Talent's level and forced it at +16.90, heads-up with eighteen
untapped blockers. Both reserves were named for Riot Control, whose mana
also paid for Bident; the row's own worth tipped them. In seed 152044 a
hold for Bident alone was chosen in three windows and
then gave way to a better cast in the same main phase.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:HoldForcedAttackMana`, the blc precon table, both seatings, rotated, lockstep | 152100–152131 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split, one of them two turns apart |
| `boteval strength --seeds 8` against the pin, develop `30d304d08` then the branch | 1000–1007 | 48 | 26 / 48 on both, 54.2% (40.3–67.4), Elo +29, pairs 5 / 3 / 16; all 48 games the same winner on the same turn (no curated deck plays the row) |

The suite is unchanged (2052 of 2502, pin 750). The games cannot tell it from noise: the row is
on one card, and a real cast usually outbids the hold.
