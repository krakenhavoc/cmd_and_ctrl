package heuristic

// lands_wanted_library.go is Config.LandsWantedReadsLibrary (#8666,
// ADR 0247 §2, a consumer of the own-library model of #8362): how many
// mana sources the bot wants before a land is a late land reads what its
// own library still holds.
//
// A drawn or kept land was wanted (1.5 × ManaSource) while the bot's
// sources were short of LandsWanted (5), and a late land (0.3 ×
// ManaSource) past it, unless a card already in hand needed the mana
// (handShortOfMana, handWithinReach). A scry, a surveil, a clash, a pick
// into hand and the cash-a-land prices read it. So wubrg-dragons, whose
// library still held eleven cards of six mana or more, bottomed a sixth
// land to a scry as readily as mono-red-aggro, whose deck holds none.
// The player who built the deck knows its library is full of top end.
//
// With the switch, the sources wanted are the highest mana value m, at
// most landsWantedCap, at which the own-library model still expects
// landsWantedTopCards nonland cards of mana value m or more, when that is
// above LandsWanted. The model is the bot's own decklist less its own
// cards in sight, scaled to the library's count (own_library.go), so it
// falls as the top end is drawn and as the library thins. Without the
// model (no list told, or DrawsReadOwnLibrary off) LandsWanted stands.
//
// Only the bot's own list and its own visible cards are read; nothing of
// another seat reaches the count (ADR 0247 §1–3).

const (
	// landsWantedTopCards is how many nonland cards at or above a mana
	// value the library must be expected to hold for the bot to want a
	// source for them: about one in thirteen of an 80-card library, one
	// draw in two over the next six or so turns.
	landsWantedTopCards = 6.0
	// landsWantedCap is the most sources the library can make wanted.
	landsWantedCap = 7
)

// landsWanted is the number of mana sources the bot wants before a land
// is a late one: cfg.LandsWanted, raised by the own library's top end
// under LandsWantedReadsLibrary.
func (st *state) landsWanted(cfg Config) int {
	want := cfg.LandsWanted
	if !cfg.LandsWantedReadsLibrary || st == nil || st.ownLib == nil {
		return want
	}
	return max(want, st.ownLib.topEnd(landsWantedCap, landsWantedTopCards))
}

// topEnd is the highest mana value m, at most most, at which the library
// is expected to hold at least cards nonland cards of mana value m or
// more; 0 when no mana value has that many.
func (m *ownLibrary) topEnd(most int, cards float64) int {
	if m == nil {
		return 0
	}
	most = min(most, ownLibraryMaxMV)
	var n float64
	for i := ownLibraryMaxMV; i > most; i-- {
		n += m.spellsAt[i]
	}
	for i := most; i >= 1; i-- {
		n += m.spellsAt[i]
		if n >= cards {
			return i
		}
	}
	return 0
}
