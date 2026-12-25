# A copy of the card exiled with its source (#8194, S75)

Mimic Vat's "{3}, {T}: Create a token that's a copy of a card exiled with
this artifact. It gains haste. Exile it at the beginning of the next end
step." declares one creature token and nothing about the card under it, so
it was the flat token price (+0.50) whatever was imprinted. It was
activated once in 188 offers in bot117's 24 precon games. In seed
11700205, round 14, End-Raze Forerunners was under it, heads-up against a
seat at 9 life with twelve sources open, and the bot cast Common Crook
instead. With `Config.PriceExiledCopyTokens` (on, `exiled_copy_token.go`),
a row of the bot's own whose effect makes "a token that's a copy of" a card
exiled with its source is priced by the best creature card exiled with it.
A copy that gains haste and leaves at the next end step is priced as an
unearth: its attack this turn (`hasteAttackValue`) plus its enters effect
(`entersValue`). A copy that stays (Soul Foundry) is priced as the
permanent, the way a return to the battlefield is (`resolvedValueFor`). A
noncreature imprint, or none, leaves the row's other prices as they were.
`BaselineConfig()` turns the switch off.
