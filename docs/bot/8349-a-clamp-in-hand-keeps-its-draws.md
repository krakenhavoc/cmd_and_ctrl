# A clamp in hand keeps its draws (#8349, S75)

A discard choice priced Skullclamp in hand at its permanent value (2.30), with no
part of the cards it draws. In judged82's game (seed 8282100, round 7,
`otc-quick-draw`), Frantic Search's "discard two cards" threw Mountain and
Skullclamp and kept Pollywog Prodigy, a 1/3 priced at 3.25. Triton Shorestalker, a
1/1, was on the bot's battlefield. Cast and equipped onto it that turn, Skullclamp
draws two cards (CR 704.5f), and it keeps drawing with the next X/1.

**The rule.** With `Config.ClampHandKeepsDraws` on (`clamp_hand_keep.go`), a clamp
in hand that is not short of mana is worth its keep value plus `clampWorth` (the
cards its next kill draws: 2 × `Hand` = 2.40 for Skullclamp). This applies while
the bot controls a creature, other than its commander, that the clamp kills
(toughness at most the clamp's drop).

- `clampWorth` is what a clamp on the battlefield already costs over its board
  value when it is given up (#7619, `clamp_host.go`), so the clamp is priced the
  same in hand and on the battlefield.
- The body the kill spends isn't charged here. The clamp is a repeatable engine,
  and the equip that makes the kill is priced, body and all, when it's offered
  (`clamp_draws.go`).
- With no such creature, the keep value is unchanged.

In the window the clamp is kept at 4.70, and the bot throws Pollywog Prodigy and
Mountain. `judged-a6d0087b-1341-s2` is no longer a known miss.

`BaselineConfig()` turns the switch off, and `heuristic-without:ClampHandKeepsDraws`
seats today's heuristic without it.
[Measurement](../bot-measurements/8349-a-clamp-in-hand-keeps-its-draws.md).
