# A phase-out pick phases out what is threatened (#8313, S75)

Ripples of Potential proliferates, then asks its controller to choose any number
of their permanents that got a counter to phase out. Change of Plans asks the
same of the creatures it connived. Both asked a plain `choose_cards` pick with no
destination, so every answer had the flat score and the first offered, "choose
nothing", won. In bot136's seed 1362005 (turn 11), atraxa-superfriends cast
Ripples in an opponent's declare-blockers step, priced as a combat shield. It then
phased out none of its five planeswalkers, and Bloodghast took 2 loyalty off
Tezzeret the Seeker.

Both picks now declare `game.ChoosePhaseOut` (`phase_out` on the wire), as an
untap pick declares `untap`. The enumerator puts first the permanents an opposing
creature is attacking or an opposing stack item targets (`legal/phase_out_order.go`),
so the subset walk's cap keeps them together.

With `Config.PricePhaseOutPicks` (on, `phase_out_pick.go`), each threatened
permanent of the bot's is worth phasing out. Any other costs a little in an
opponent's turn (a blocker or an instant-speed source it no longer has) and more
in the bot's own (it's gone for the rest of the turn, CR 702.26). So the bot
phases out exactly what is threatened. `BaselineConfig()` and
`heuristic-without:PricePhaseOutPicks` turn the switch off.
