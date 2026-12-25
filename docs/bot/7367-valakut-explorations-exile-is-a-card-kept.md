# Valakut Exploration's exile is a card kept (#7367, S75)

Valakut Exploration's landfall row declares its exile as `mills: 1`
(#6790), a card the library loses, so under the library horizon
(`DrawsKeepHorizon`) every land drop was charged a lost card for it.
judged35's jund-landfall (seed 921507, rounds 14 and 16) then passed its
main phase with three and later seven lands in hand on 18 and 9 cards,
every land priced below nothing for that exile alone. The card may be
played, and one not played is damage to each opponent at the end step, so
the row now also declares `mills_playable`, and with
`Config.HorizonKeepsPlayableExile` (on, `library_horizon.go`) the horizon
counts it as a card kept, as it counts a card drawn into room in hand.
The deck-out guard (`LandfallKeepsLibrary`) still reads the `mills`, so
the land whose exile takes the last card is still held. `BaselineConfig()`
turns it off; `heuristic-exileplaysflat` seats today's heuristic without
it.
