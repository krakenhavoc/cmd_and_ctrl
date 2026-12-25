# A lord's death shrinks a damaged blocker (#8073, S75)

`Config.DamageLordShrink` (`damage_lord_shrink.go`, one call at the end of
`damageKillsValue` in `damage_kills.go`; off = `heuristic-without:DamageLordShrink`).
On in `DefaultConfig`, off in `BaselineConfig`.

**What changes.** #6901's `DamageByKills` prices a combat damage division
by the blockers its damage kills, and an anthem lord by the bonus it
gives. Combat damage is dealt all at once (CR 510.2), and a creature with
damage marked at least its toughness is destroyed at the next
state-based check (CR 704.5g). So a division that kills a lord also kills
any other blocker in it whose damage falls short only by the lord's
bonus. With the switch, such a blocker is priced as killed too. It must
have the same controller as the lord and be reached by its declared
anthem, or, with none declared, match its "other Xs you control get
+N/+N" static. A deathtouch attacker's division is left alone, because any
damage already kills.

**The window** (`judged-cbb8aa5a-1626-s1`, judged70, seed 7070104, round
10). Tesak's 5 damage into Squirrel Sovereign and a 4/4 Squirrel Mob.
- Develop chose `4 to Squirrel Mob (lethal), 1 to Squirrel Sovereign`,
  and Sovereign lived.
- The branch chooses `2 to Squirrel Sovereign (lethal), 3 to Squirrel
  Mob`. Mob is a 2/2 once Sovereign's +1/+1 and its own count of other
  Squirrels are gone, so both die.

| run | games | branch wins | share (95% CI) | Elo | pairs same / split | suite |
|---|---:|---:|---|---:|---|---|
| head to head vs `heuristic-without:DamageLordShrink`, judged70's T1 and T3 (`otc-quick-draw, mkc-deadly-disguise, m3c-graveyard-overdrive, blc-animated-army`; `blc-family-matters, mkc-deep-clue-sea, lcc-veloci-ramp-tor, otc-desert-bloom`), seeds 8073000–007, both seatings, lockstep, turn budget 40 | 32 | 16 | 50.0% (33.6–66.4%) | +0 | 0 / 16 | — |
| `boteval strength --seeds 4` vs the pin, develop `99ec60b66` | 24 | 16 | 66.7% (46.7–82.0%) | +120 | 6 (5/1) / 6 | 2596 / 2814 |
| the same, branch | 24 | 16 | 66.7% (46.7–82.0%) | +120 | 6 (5/1) / 6 | 2597 / 2814 |

The head to head is an exact mirror: every deal split, mean winning turn
12.4 on both sides. The switch fires rarely. Of the 35 damage divisions
the bot made in judged70's 24 games, 2 had a lord among the blockers, and
only this window changes. Against the pin, the branch has the same
winner in every game as develop. The suite gains the one position and
has no new miss, and the pin passes 850. The change is kept because it
removes a clearly wrong decision and changes nothing else measured.

`TestDamageDivisionKillsTheShrunkBlocker` (`aiseat/suite`) holds the
position with the switch on and fails it with the switch off.
