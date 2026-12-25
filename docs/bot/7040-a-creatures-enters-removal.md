# A creature's enters removal (#7040, S75)

`Config.PriceEnterRemoval` (`enter_removal.go`). Ravenous Chupacabra's and
Lamentation's "When this creature enters, destroy target creature an
opponent controls" is a triggered row, so a cast, and since #7009 an
encore or unearth, was priced without the removal. The card declares
`enters_removes_creature` (1), and so does Lamentation's encore row,
since a graveyard card carried no purpose of its own then. Each
removal is priced as a removal spell's pick on that creature
(`targetsValue`), the best opposing creatures first, one each: a cast or
an unearth removes one, an encore one per opponent (one per token copy).
`BaselineConfig()` turns it off; `heuristic-noenterremoval` seats
today's heuristic without it.

`Config.PriceEnterDestroys` (`enter_destroy.go`, #7716) does the same for
an enters trigger that destroys one target artifact or enchantment
(Loran of the Third Path, Reclamation Sage, Manic Vandal). The card
declares `enters_destroys` with the types its target may be, and the
trigger is priced as a removal spell's pick on the best opposing
permanent of those types. A trigger with a condition (kicked, tribute)
or another effect declares nothing;
`TestEntersDestroysMatchesThePrintedCard` holds every declaration to the
printed text both ways. `BaselineConfig()` turns it off. Measured in
[7716-7718-enters-destroy-and-modal-holds.md](../bot-measurements/7716-7718-enters-destroy-and-modal-holds.md).

`Config.PriceEnterExileEach` (`enter_exile_each.go`, #7986) prices "When
this enters, for each opponent, exile up to one target nonland permanent
that player controls until this leaves" (Grasp of Fate, Bronzebeak
Foragers). The card declares `enters_exiles_each_opponent`, and each live
opponent's best nonland permanent is priced as a removal spell's pick on
it, one per opponent. Grasp of Fate had declared nothing, so it was a
+0.90 enchantment and was never cast in 36 offers (judged65).
`BaselineConfig()` turns it off; `heuristic-without:PriceEnterExileEach`
seats today's heuristic without it.

`Config.PriceEnterDamage` (`enter_damage.go`, #8051) prices an enters (or
enters-or-attacks) trigger that deals N damage to one target creature an
opponent controls (Skysovereign, Consul Flagship 3, Annie Joins Up 5,
Lava-Field Overlord 4, Nova Hellkite 1). The card declares
`enters_damages_creature`, and the best opposing creature the damage kills
(`damageKills`, the card as the source) is priced as a removal spell's pick
on it; no kill, no price. A trigger whose "target creature" may be the
bot's own (Flametongue Kavu) declares nothing. Skysovereign had been a flat
+1.90 in all 22 offers (data79). `BaselineConfig()` turns it off;
`heuristic-without:PriceEnterDamage` seats today's heuristic without it.

`Config.PriceEnterReanimation` (`enter_reanimate.go`, #7900) prices an
enters trigger that returns a creature card from the bot's own graveyard
to the battlefield (Phyrexian Delver, Metamorphosis Fanatic, Karmic Guide,
Sister Hospitaller). The card declares `enters_reanimates` with the types
it returns, and the trigger is priced as a declared reanimation prices its
pick (`reanimationValue`): the best such card in the bot's graveyard.
Phyrexian Delver also declares `enters_reanimates_loses_life`, so the
return is charged its mana value in life (`LifeCostValue`), and a card
whose mana value would put the bot below `LifeFloor` is no pick.
`TestEntersReanimatesMatchesThePrintedCard` holds every declaration to the
printed text both ways. `BaselineConfig()` turns it off.
