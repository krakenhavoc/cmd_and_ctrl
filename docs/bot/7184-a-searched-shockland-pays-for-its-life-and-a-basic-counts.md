# A searched shockland pays for its life, and a basic counts next turn (#7184, S75)

Two judged20 searches still chose badly. A fetch took Watery Grave over
Underground Sea (`judged-6946637d-1115-s3`): the shockland's entry
(`land_entry` `pay_life`) got neither price above, so the two duals tied
and the first offered won. And an opponent's Path to Exile offered the
bot a basic while its lands were tapped (`judged-ab85b87b-617-s0`): the
Island "made castable" a one-mana blue spell that the bot's Hallowed
Fountain casts next turn anyway, and earned the unlock bonus over the
Forest that alone casts Kynaios and Tiro. With `Config.SearchLandFit`
(on, `search_entry.go`) a `pay_life` land costs the cheaper of 2 life
(at `LifeCostValue`) and the tapped gap while one more untapped mana
buys something this turn (`untappedManaBuysSomething`, the entry
prompt's own test), and 0.02 otherwise, when it would enter tapped for
free, so it still beats a basic of one of its colours. The unlock bonus
also counts what the land lets the bot cast at its next main phase,
every source it controls untapped and the commander at its tax included
(`nextTurnUnlock`); with both basics unlocking something, the colour
fit decides. `BaselineConfig()` turns it off; `heuristic-searchlandflat`
seats today's heuristic without it.
