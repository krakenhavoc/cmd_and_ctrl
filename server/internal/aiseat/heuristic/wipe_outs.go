package heuristic

// wipe_outs.go is Config.WipeReserveCountsOuts (#8470, ADR 0247
// amendment 1): the wipe kept for later costs less when the bot's own
// library is likely to give it another.
//
// #6658's reserve (wipe_reserve.go) charges a cast sweep up to
// KeepWipeReserve for the board the opponents' hands still hold, which
// the wipe will not be there for. It charged the same for a deck's last
// wipe and for one of five with four still to draw. A player who built
// the deck knows how many are left in it, and spends one more readily
// when the next draws are likely to bring another.
//
// So the reserve is scaled by the chance that the bot's next
// wipeOutsDraws draws hold no wipe: hypergeometric on the own-library
// model (own_library.go), whose wipe count is the decklist's wipes
// (aiseat.DeckCard.Wipe) less the bot's own wipes it can see outside the
// library. The wipe being cast is in hand or on the stack, so it is not
// one of its own outs. Three wipes left in a 70-card library keep about
// 92% of the reserve; six keep about 84%; none keep all of it.
//
// It reads nothing of another seat: an opponent's wipes, in its library
// or anywhere else, are not the bot's outs (own_library_internal_test.go,
// wipe_outs_internal_test.go). Off, or with no decklist told, the
// reserve is whole.

// wipeOutsDraws is the bot's draws counted as outs: its next two draw
// steps, the turns before the board its reserve waits for is built.
const wipeOutsDraws = 2

// wipeOutsShare is the share of the wipe reserve kept under
// WipeReserveCountsOuts: the chance the next wipeOutsDraws draws find no
// wipe, and 1 with the switch off or no own-library model.
func (st *state) wipeOutsShare(cfg Config) float64 {
	if !cfg.WipeReserveCountsOuts || st.ownLib == nil {
		return 1
	}
	return 1 - hypergeomAny(st.ownLib.lib, st.ownLib.wipeCount(), wipeOutsDraws)
}
