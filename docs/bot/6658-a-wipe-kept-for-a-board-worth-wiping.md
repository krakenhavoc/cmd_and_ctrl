# A wipe kept for a board worth wiping (#6658, S75)

`Config.KeepWipeReserve` (`wipe_reserve.go`) charges a cast that
declares a sweep for the wipe it no longer holds: `KeepWipeReserve` (3.0)
times the live opponents' mean hand size over four, capped at one. With
full hands the threats are still to come, so a Day of Judgment on a 1/1
and a Plague Belcher (3.2 by `sweepValue`) waits; once the hands are
empty a wipe is worth what it removes. A sweep of attacking creatures
(Aetherize) is a combat answer and pays nothing. The round-7 judged games
had Day of Judgment on turn 3 into two small creatures, Austere Command
into three small boards, and Blasphemous Act into the spell engine the
bot led with. `heuristic-nowipereserve` turns it off in the arena;
`BaselineConfig` leaves it off.
