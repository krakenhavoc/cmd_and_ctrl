# A halving attacker's kill counts its later halvings, and its clamp's draws (#7725, S75)

**Change.** `Config.BlockKillsHalvers` (`block_halvers.go`). `BlockHalvingHits`
priced this combat's halving, but a kill was credited only with the
attacker's body: `opposingYield` read nothing from a `combat_damage_to_player`
row with `halves_life` (Shredder, Shadow Master). Such a row now yields, each
time it fires, half its controller's opponents' mean life, rounded up, at
`DamageToOpponent` a point, over the same window and combat share as any
combat row (so it also counts for Shredder as a removal target). A block's
kill is charged the cards its controller's clamps attached to the attacker
draw as it dies (Skullclamp's two, read by `clampRows`, `Weights.Hand` each).
Off: `heuristic-without:BlockKillsHalvers` and `BaselineConfig`.

**Window.** `judged-fbaba31b-1270-s1` (the bot on 30, Shredder 6/4 wearing
Skullclamp, Selfless Squire 6/6 free to trade): the halvings add +2.70 to the
kill and Skullclamp's two cards take 2.40 off it, so Squire's block scores
+0.88 before the card it trades at 30 (1.20, `cardTradeCost`) and the bot still
takes the hit. The issue allows this outcome: the charge for the two cards
honestly outweighs what the halvings add, so the window stays a known miss
with its label questioned on #7725. Unit cases:
`TestHalvingAttackerKillYieldAndClampCharge` (more yield with the switch on,
two cards charged, nothing charged off or on an unclamped attacker).

Runs: four seats, lockstep, rotation, turn budget 60, the six precon tables
from the `work/s82-cards` dump (35 `reversible_card` printings flattened; the
curated tables can't be dealt from it: Anointed Procession is missing).
Wilson 95% intervals over decided games.

| run | seeds | games | result |
|---|---|---:|---|
| `boteval strength --tables precon --seeds 4 --baseline heuristic-without:BlockKillsHalvers` (head to head, both seatings) | 7945000–7945003 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0, 24 split |
| `boteval strength --tables precon --seeds 4` against the pin, develop `d48e9d78a` | 7900000–7900003 | 48 | 26 / 48, 54.2% (40.3–67.4), Elo +29; pairs 6 / 4, 14 split |
| the same, develop + this branch (both switches) | 7900000–7900003 | 48 | 27 / 48, 56.2% (42.3–69.3), Elo +44; pairs 7 / 4, 13 split. 47 games as on develop; table 3 (`mkc-*`) seed 7900002, unswapped, now won by a current chair on turn 18 (the pin's on turn 15 on develop) |

**Strength suite:** 2265 / 2692 on develop and the branch, no new miss.

**Kept** because the yield and the charge are both true of the board and
nothing regresses; no deal of the head to head changed winner, and the one
game against the pin that changed went the current side's way, so the games
cannot show an effect either way.
