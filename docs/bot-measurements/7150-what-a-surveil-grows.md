# What a surveil grows, and why B'Elanna waits (#7150, S75)

Two of #7150's judged windows about mana left idle after combat. One is fixed
for a live view, the other is left as it is.

**`judged-5581fc41-1075-s0`.** With {U}{U} open and no other use for it, the bot
held Mission Briefing (+0.10) beside Mirko, Obsessive Theorist and Dimir
Spybug. Nothing on the wire said that the spell surveils or that a surveil
grows either creature. The catalog now declares both (`surveil`,
`you_surveil`), and `Config.SurveilGrowsBoard` (`surveil_growth.go`) adds the
counters to the cast in the bot's own main phase when `IdleManaNow`'s reading
says that the mana is idle. The frozen view predates the declarations, so the
position itself still misses and keeps its file.
`TestMissionBriefing7150WithItsSurveilDeclared` stamps them in memory, and the
bot casts the spell. `heuristic-without:SurveilGrowsBoard` seats it off.

**`judged-2cef1910-1484-s1`.** The bot doesn't tap B'Elanna Torres, Scrapper
after its own combat. It does in the last opponent's end step before its turn
(`TestBElannaWaitsForTheLastEndStep7150`), so the counters or the card come
anyway, she can block until then, and Ionize stays open. A spike, not shipped,
let a creature's own mana-and-tap row for a counter or a card through after
combat with idle mana. It passes the window, but it takes the tap earlier, the
trade #5083 measured as a loss (`source_counter.go`, 17 of 96 seat-games
against 31, though there the tap was mostly before combat) and the owner kept
out on 2026-12-23 for Mikaeus. Its games below never exercised the
difference, so they neither support nor rule it out.

Measured on develop `c5efa0d517` plus this change, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
Wilson 95% intervals:

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:SurveilGrowsBoard`, two tables with mkc-revenant-recon (Mirko, Spybug, Mission Briefing) | 7157000–7157007 | 32 | 16 / 16, 50.0% (33.6–66.4), Elo +0; every deal split, 15 of 16 with the same winning chair on the same turn |
| `boteval strength --seeds 8`, against the pin | 1000–1007 | 48 | 31 / 17, 64.6% (50.4–76.6), Elo +104; pairs 8 / 1 / 15 |
| the same, on the base | 1000–1007 | 48 | 31 / 17; all 48 games the same winner on the same turn |
| the B'Elanna spike against itself off, thopter-battle, golgari-reanimator, mono-red-aggro, selesnya-tokens | 7157100–7157115 | 32 | 16 / 16; every deal the same winning chair on the same turn |

Strength suite: 2503 of 2766 on the branch and on the base, the same misses,
the pin 832 on both, no new miss. The spike: 2504, no new miss.

The games can't tell the change from its absence. The default tables hold no
creature that grows on a surveil, and even with mkc-revenant-recon the window
came up too rarely to move a result. It is kept for the decision it fixes.
