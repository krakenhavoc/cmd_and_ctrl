# Necromancy is kept when no graveyard holds a creature card (#8547, S75)

#8238 priced Necromancy's enters return by the best creature card in
every graveyard. With none anywhere that return was 0, the cast was the
bare enchantment's +0.90, and that beat passing (seeds 19400002, 19400011
and 19400007 in bot194's reanimator audit, #8528). The trigger then has no
target and is removed (CR 603.3d), so the card was spent on a permanent
that does nothing.

With `Config.ChargeIdleReanimations` (on, `idle_return.go`, beside #6655's
`ChargeIdleReturns`), a noncreature permanent whose value is its declared
enters reanimation (`enters_reanimates`) is charged its body and the card
kept for later, discounted one turn (`handTurnDiscount`), when no
graveyard it takes from holds a card of its kind. A creature that
reanimates (Phyrexian Delver) keeps its body and isn't charged. Off
(`heuristic-without:ChargeIdleReanimations`, and `BaselineConfig()`) the
bare price stands. Measured in
[8547-necromancy-kept-over-empty-graveyards](../bot-measurements/8547-necromancy-kept-over-empty-graveyards.md).
