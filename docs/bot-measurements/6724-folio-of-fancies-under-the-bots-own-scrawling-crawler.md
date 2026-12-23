# Folio of Fancies under the bot's own Scrawling Crawler (#6724, S75)

`judged-ca6e3e44-1248-s0` (judged18, group-hug, seed 123507, round 6): with
the Crawler out, Folio of Fancies for X=1 makes the seat on 1 draw and lose
its last life, and the bot passed. Scrawling Crawler's drain row now
declares `fires: opponent_draw`, `drawer_loses_life: 1`, and
`Config.PriceOwnDrawPunishers` (`symmetric_draw.go`, off =
`heuristic-blindpunishers`) adds the bot's own punishers' drain and kills to
an each-player draw ([bot.md](../bot.md)). The position's frozen view is
refreshed with the Crawler's declaration, as the Grumgully and Alexios
refreshes were (additive, the one row's `purpose`), and it passes and leaves
`known-misses.txt`.

Measured on develop `455ec7d47` plus the change, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60:

| run | games | today's side | share (95% CI) | pairs for / against / split |
|---|---:|---:|---|---|
| head to head vs `heuristic-blindpunishers`, the group-hug tables (wide table 2; group-hug with mono-red-aggro, boros-voltron, simic-ramp; with mono-green-stompy, selesnya-tokens, esper-control), seeds 180400–180411 | 72 | 36 | 50.0% (38.7–61.3) | 0 / 0 / 36 |
| against the pin, curated, seeds 180600–180607 | 48 | 30 | 62.5% (48.4–74.8) | 8 / 2 / 14 |

Against the pin, `heuristic-blindpunishers` on the same deals won the same 48
games on the same turns. Strength suite: 1086 of 1233 against develop's
1085 there, and after the rebase onto develop `dbbc781c6` 1141 of 1308
against develop's 1140 (the pin 501 on both), no new miss.
