# An activation that only costs the bot (#7183, S75)

Two judged20 activations bought nothing. Hourglass of the Lost had just
entered with no time counters, and the bot activated "{T}, remove X time
counters and exile it" at X = 0 (`judged-9d3d033c-616-s0`): the row
declares no purpose, so it took the flat `ActivateBase`. And Glass-Cast
Heart made a 1/1 Vampire while the bot's own Marauding Raptor deals 2
damage to each other creature entering under its control
(`judged-9dc5766f-1253-s0`). With `Config.RefuseEmptyActivations` (on,
`empty_activations.go`) an undeclared row of the bot's own that gives up
its source (`exile_self` or `sacrifice_self`) and removes a variable
number of counters of a kind the source holds none of is priced below
the pass; with counters on the source it keeps `ActivateBase`. Marauding
Raptor's row now declares `entering_damage` 2 on its `creature_enters`
row (protocol.md), Glass-Cast Heart's Vampire row its 1/1 lifelink body,
and a creature token whose declared toughness the bot's own entering
damage reaches (summed over its permanents) is worth nothing in
`tokensValue`; its creature-enter payoffs keep their price.
`BaselineConfig()` turns it off; `heuristic-emptyactivations` seats
today's heuristic without it.

judged42 (#7439) found a third: Mimic Vat paid {3} and tapped with no
card exiled with it, over a castable Arcane Signet
(`judged-ea036c30-2047-s1`). The row declares its token, so it was priced
as one, and with nothing linked to the Vat (CR 607.2a) it made nothing.
With `Config.RefuseEmptyCopyRows` (on, `empty_copy_rows.go`) a row of the
bot's own whose effect, the text after its cost, makes a copy of "a card
exiled with this", "a card exiled with" its own name or "the exiled card",
and whose cost exiles nothing, is priced below the pass while no card in
exile has `exiled_with` naming its source. A cost that exiles a card
(Dollhouse of Horrors) brings its own card and keeps its price.
#7459: so is a row that declares it only moves cards exiled with its
source (`needs_exiled_card`: Currency Converter's Treasure-or-Rogue tap,
Synod Sanctum's return).
`BaselineConfig()` turns it off; `heuristic-copyemptyvat` seats today's
heuristic without it.
