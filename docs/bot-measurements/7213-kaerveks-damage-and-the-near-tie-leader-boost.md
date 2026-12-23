# Kaervek's damage and the near-tie leader boost (#7213, S75)

`feat/bot-r11-removal3-1` shipped `Config.GradeLeaderBoost`'s runaway
half and left `LeaderTieRatio` at 1 (off), because at 1.05 or 1.1 the
suite lost `judged-7ddfb4db-1436-s1`: Kaervek the Merciless's 3 damage
went at Selvala, not Veyran. That loss was the pick's price, not the
boost: Kaervek's trigger declared no damage, so Selvala (2/4, 3.02),
Kynaios and Tiro (3/7, 2.32) and Sai (1/4, 1.84) were priced as removed
though 3 damage kills none of them, and Veyran (2/2, 3.12) led only on
the 1.5. **The change** is in [bot.md](../bot.md): the trigger declares
`TargetPurpose.DamageIsCastMV`, `Config.PriceCastMVDamage` prices it as
the stack spell's mana value in damage, `Config.EnterDoomSkipsClock`
drops the commander floor when creature-enter damage on the stack
already kills the bot (`judged-c43c79b5-1427-s0`, which the damage
alone sent at Bello), and `LeaderTieRatio` ships at 1.1.
`TestKaervekDamageKeepsVeyranUnderTheTieHalf` and
`TestADoomedBotSkipsTheCommanderFloor` (suite) each fail with their
switch off. The five frozen views holding Kaervek gain the row's
`purpose` additively.

Measured on `feat/bot-r11-removal3-1` (develop `01fb93709`, roll-up 30,
plus the runaway half), decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, turn budget
60. `heuristic-castmvflat` is that branch as queued (all three off):

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-castmvflat` | curated | 263000–263007 | 48 | 25 / 23, 52.1% (38.3–65.5), Elo +14 | 2 / 1, 21 split |
| the same | precon (six tables, DSC's Kaervek deck included) | 263100–263103 | 48 | 23 / 21, 4 stalls (BLC, a loaded host): 52.3% (37.9–66.2), Elo +16 | 1 / 0, 21 split, 2 with a draw |
| `boteval strength --seeds 4` against the pin, with it | curated | 263200–263203 | 24 | 9 / 22 decided, 40.9% (23.3–61.3) | 1 / 2, 7 split, 2 with a draw |
| the same, `--current heuristic-castmvflat` | curated | 263200–263203 | 24 | 9 / 23 decided, 39.1% (22.2–59.2); 20 of 24 games the same | 0 / 2, 9 split, 1 with a draw |
| strength suite | | | 1,311 positions | 1148 with it, 1148 without; the pin 501; no new miss | |

The head to heads are noise. The change is kept because it removes a
clearly wrong price (3 damage priced as removing a 2/4 or a 3/7) and
lets the near-tie half ship with no regression in games or the suite.
