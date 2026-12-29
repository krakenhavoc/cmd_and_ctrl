package heuristic

// idle_rock_suicide.go: an idle mana source whose own cast loses the game is
// not cast (data166).
//
// idleRock (rocknow.go) casts a mana source priced below passing, because
// its mana is never worthless, and so never read the cast's price. In
// data166's seed 16603008 (turn 10) dsc-death-toll held 14 cards in its
// library beside Guardian Project. Deathcap Cultivator was priced -994.09
// and Elvish Mystic -999.90: each entry's Guardian
// Project draw takes the library past the last turn the clock leaves
// (#6790, library_clock.go), which drawsValue prices as suicideValue. The
// bot cast both as "idle mana source, leftover mana", drew two of its last
// cards, and lost to an empty draw on turn 11 at 21 life, the table's
// leader.
//
// A rock priced at half of suicideValue or below is left out of the idle
// pick, the bar library_next_turn.go reads for a draw that loses the game.
// The cast's ordinary price is unchanged. It needs no switch of its own:
// IdleLateRocks (off in BaselineConfig) gates the whole idle pick.

// idleRockLoses reports whether v, an idle mana source's cast price, is the
// price of a move that loses the game.
func idleRockLoses(v float64) bool {
	return v <= suicideValue/2
}
