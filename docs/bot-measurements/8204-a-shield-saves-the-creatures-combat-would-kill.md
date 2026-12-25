# A shield saves the creatures combat would kill (#8204)

`Config.ShieldSavesCombatDeaths` (`shield_combat_deaths.go`, one call in
`shield_save.go`'s `shieldSave`; off = `heuristic-without:ShieldSavesCombatDeaths`).
Once blockers are declared, a shield spell that declares `survive` and not
`prevent` is worth the bot's creatures that the combat damage kills.

Measured on develop `7a1829317` (roll-up 88), stacked under `feat/bot-r11-bot119-3`,
then rebased onto `da5d9c458`. The audit decks and tables are those of #8201.

| run | result |
|---|---|
| replay of bot119's 32 audit deals with -2 and -3 together, branch vs develop | 6 games diverge on this switch, each first at a shield cast "saves my creatures from combat damage": 11900107 r4 and 11900101 r4 (free Flawless Maneuver, +2.13), 11900106 r6 (+12.90) and 11900407 r6 (+12.40), 11900103 r8 (Heroic Intervention over Giant Growth, +20.30), 11900100 r6 (Heroic Intervention, +1.61) |
| head to head, two `heuristic` vs two `heuristic-without:ShieldSavesCombatDeaths` (both with `ShieldsTakeTeamTricks`), the four audit tables, seeds 11920000–007, both seatings | 32 / 64, 50.0% (Wilson 38.1–61.9), Elo +0; pairs 0 / 0 / 32 split |
| `boteval strength --seeds 4` (curated) against the pin `7f9090ce8b6f`, -3 (with this) vs develop | the same: 16 / 24, 66.7% (46.7–82.0), Elo +120, 0 stalls |
| strength suite | 2630 / 2848 on both, 0 new misses |

Kept: it removes a clearly wrong decision (a free shield held while the
commander and four blockers die) with no regression. 64 games are too few to
show a win-rate change; every deal had the same winner in both seatings.
