# A wipe that sets off the opponents' death drains (#6712, S75)

A sweep was priced by what it removes and by the wipe it no longer holds
([#6658](6658-a-wipe-kept-for-a-board-worth-wiping.md)). It was never
priced by what its deaths set off. With `Config.PriceSweepDrains` (on,
`sweep_drains.go`), a declared sweep that kills creatures (destroy,
damage, −N/−N or sacrifice; an exile or a bounce is no death) pays for
the life the opponents' declared death drains
([below](6610-death-drains.md)) take from the bot. That is each
row's each-opponent loss and damage, times the deaths it sees (every
creature's for Syr Konrad and Blood Artist, its controller's own
otherwise), times one plus that controller's `death_extra_triggers`. A
target drain counts when the bot is the opponent closest to dead. The
triggers look back (CR 603.10a), so a payoff the sweep kills still
counts. The cast pays `LifeCostValue` of that loss and is refused when
the loss is the bot's whole life. Before this, the bot cast Wrath of God
at 8 life into an opponent's Syr Konrad and seven other creatures and
fell to 1 (lost game A 5018, #3615 round 9). Vengeful Bloodwitch
declares its target drain as Blood Artist does. A creature's own "when
this dies" drain declares `fires` `self_dies` (Kokusho, the Evening
Star's 5), and the sweep counts it for each opposing creature it kills.
A card in exile now carries its `purpose` in the view, as a hand card
does, so a cast from exile (Arcane Bombardment's copies, an adventure,
an impulse draw) is priced by what it does: before this, Bombardment's
free Blasphemous Act read as an undeclared spell and killed the bot at 1
life into Kokusho (`judged-6308e646-2362-s1`). `BaselineConfig()` turns it off. `heuristic-nosweepdrains` seats
today's heuristic without it.

Two more parts (#7090). With `Config.PriceActivatedSweepDrains` an
activated sweep, a planeswalker's minus, pays the same charge and the
same refusal, where before only a cast one did. With
`Config.PriceSweepAftermath` (`sweep_aftermath.go`) the sweep's price
gives each dying creature's own `self_dies` creature tokens back to its
controller's board (Wurmcoil Engine's two 3/3s), and each death_payoff
edict of a dying creature's controller (Dictate of Erebos, Grave Pact)
makes every other live seat sacrifice its cheapest creatures the sweep
leaves, both times one plus that controller's `death_extra_triggers`.
Before it, the bot used Elspeth, Sun's Champion's −3 at 21 life into
Teysa Karlov, Wurmcoil, Kokusho and Dictate (mixed 55205 B T16): it took
10 from Kokusho, its three Soldiers went to Dictate and four Wurms
killed it that round. `heuristic-noactivatedsweepdrains`,
`heuristic-nosweepaftermath` and, for both and #7085's price,
`heuristic-nocopysweeps` turn them off.
