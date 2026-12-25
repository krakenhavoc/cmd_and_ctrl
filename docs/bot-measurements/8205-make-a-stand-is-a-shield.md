# Make a Stand is a shield (#8205)

`Config.ShieldsTakeTeamTricks` (`shield_team_trick.go`, one term in
`shield_save.go`'s `Policy.shieldSpell`; off = `heuristic-without:ShieldsTakeTeamTricks`).
An untargeted, unmoded instant whose answers are defensive ones beside an
undeclared `pump` or `combat_grant` is a shield spell instead of a
mana-value proxy. Stacked on `feat/bot-r11-bot119-2` (#8204), which gives a
shield its combat price.

Measured on develop `7a1829317` (roll-up 88) with -2 beneath it, then rebased
onto `da5d9c458`. The audit decks and tables are those of #8201.

| run | result |
|---|---|
| replay of bot119's 32 audit deals with -2 and -3, branch vs develop | 10 games diverge on this switch. The proxy casts are gone: Make a Stand in 11900207 r4 and 11900302 r14, Unbreakable Formation in 11900205 r3, 11900400 r6 and 11900404 r5 all pass. In 11900200 r7 Make a Stand is cast against removal on the stack (+4.79). In four the new hold-up keeps 3 mana for Make a Stand in the bot's main phase: 11900104 r6 (Soul Warden first), 11900304 r11 (Lightning Greaves over Adeline), 11900301 r7 and 11900305 r4 (a pass over Adeline and over Kinsbaile Aspirant) |
| head to head, two `heuristic` vs two `heuristic-without:ShieldsTakeTeamTricks` (both with `ShieldSavesCombatDeaths`), the four audit tables, seeds 11930000–007, both seatings | 33 / 64, 51.6% (Wilson 39.6–63.4), Elo +11; pairs 1 / 0 / 31 split |
| `boteval strength --seeds 4` (curated) against the pin `7f9090ce8b6f`, branch vs develop | the same: 16 / 24, 66.7% (46.7–82.0), Elo +120, 0 stalls |
| strength suite | 2630 / 2848 on both, 0 new misses |

Kept: it removes the flat proxy casts (an end-step cast that does nothing,
three main-phase casts with no threat) with no regression in the games or
the suite. Not settled by these games: the hold-up now treats a 3-mana Make
a Stand as it treats a hard-cast Flawless Maneuver, and twice that held mana
over a creature in the bot's own main phase. That is `holdUp`'s existing
shield price, not this switch's; #8205 records it for the owner.
