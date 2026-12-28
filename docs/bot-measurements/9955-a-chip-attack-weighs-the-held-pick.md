# A chip attack weighs the card's better held pick (#9955, S75)

`Config.ChipBarHeldGap` (`chip_bar_held_gap.go`; off =
`heuristic-without:ChipBarHeldGap`) is on in `DefaultConfig` and off in
`BaselineConfig`. The field is in `config_attack.go`, after `HoldThroughChip`.

**What changes.** `HoldThroughChip` (#7608) holds instant removal through an
attack at the bot whose hit costs no more than a bar, and the bar was
`PassThreshold` (0.25). Now it is the larger of `PassThreshold` and
`holdRemovalShare` (0.5) of the gap between the card's best held pick and the
attacker's price, capped at `HeldPickMargin` (1.0). The gap counts only when
the held pick is worth `ChipGapPickRatio` (1.5) times the attacker or more, so
an attacker priced near the best pick (a 6/6 Wurm beside a held 6/6 flier) is
still answered. Held, the bot takes the hit and keeps the card for that pick,
which it may never get; the share is how `holdUp` prices a hold.

**The window.** judged127, seed 12710200, turn 7, seq 1277 (`boros-voltron`,
48 life): Swords to Plowshares went at an attacking 3/3 Master of the Pearl
Trident (+3.74, its hit 0.36) with Aetherborn Marauder (+6.91) held. Replayed
(`boteval arena --seats heuristic×4 --decks
selesnya-tokens,boros-voltron,otc-most-wanted,lcc-ahoy-mateys --games 1 --seed
12710200 --rotate --lockstep --block-grace 0 --turn-budget 40 --oracle-text
--pressure`) on develop `59d67a2f5`:

| build | seq 1277 |
|---|---|
| develop | Swords at Master of the Pearl Trident (+3.74) |
| this branch | Swords at Amphin Mutineer (+3.30) |
| this branch + `feat/bot-r11-bot246-1` (#9030) | pass, Swords held for Aetherborn Marauder (+6.91); cast at it in turn 8's end step |

Amphin Mutineer's only triggered row is its enters row, which `mayFireOnHit`
takes for a combat-damage trigger. That is #9030, fixed on bot246-1 (returned
from roll-up 142 for a test on develop). The two branches merge without a
conflict, and together the window holds Swords.

**Unit positions** (`chip_bar_held_gap_test.go`): a 3/3 attacking at 48 life
with a 4/4 flier held lets Mortify wait (it is cast at the 3/3 with the switch
off); the same attack at 8 life is answered; with no better pick held, the bar
stays `PassThreshold` and the 3/3 is answered. #7608's and #6767's positions
(`hold_chip_attack_test.go`, `held_pick_test.go`) pass unchanged.

**Head to head.** `boteval strength --baseline heuristic-without:ChipBarHeldGap
--no-suite` on develop `59d67a2f5`, lockstep, rotation, turn budget 60, each
deal in both seatings:

| tables | games | switch on wins | share (95% CI) | Elo | deals won by one side in both seatings | stalls |
|---|---:|---:|---|---|---:|---:|
| curated, seeds 1000–1023 | 144 | 72 | 50.0% (41.9–58.1) | +0 (−56 to +56) | 2 of 72 (on 1, off 1) | 0 |
| precon, seeds 1000–1007 | 96 | 48 | 50.0% (40.2–59.8) | +0 (−69 to +69) | 0 of 48 | 0 |
| **all** | 240 | 120 | 50.0% | +0 | 2 of 120 | 0 |

**Against the pin.** `boteval strength --seeds 4`: 14 of 24 (58.3%,
38.8–75.5), Elo +58, 0 stalls, the same as develop `59d67a2f5` on the same 24
games. The suite is 2806 of 2996 with 0 new misses, the same as develop.

**Kept** because it removes a decision judged wrong (one-mana premium removal
spent at a 3/3 for 3 life at 48 with a better pick held) and is neutral in
games.
