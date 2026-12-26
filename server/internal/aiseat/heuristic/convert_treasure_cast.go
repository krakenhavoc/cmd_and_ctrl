package heuristic

// convert_treasure_cast.go is #8389's Config.ConvertTreasureCompletesCast.
//
// convertTokenValue prices a land card's Treasure at a full ManaSource
// only while handNeedsMana holds: a hand card costs more than the bot's
// count of mana permanents, tapped or not. Mid-turn, with most of them
// tapped, that count says nothing about this turn. In #3615 judged85
// (`T2-06`, seed 8585203, round 7) the bot had two lands open, Tireless
// Tracker in hand and an Island exiled with Currency Converter: its free
// {T} row's Treasure was +0.50, half a source, so it looted for {2}
// (+0.60) with the same tap, and Tracker waited a turn.
//
// In the bot's own main phase with the stack empty, a Treasure that
// brings the open mana up to a nonland hand card's mana value, one the
// open mana alone cannot pay, is now a full mana source.

// treasureCompletesCast reports whether one more mana, of any colour,
// lets the bot cast a nonland card from its hand this main phase that
// its open mana alone cannot.
func (st *state) treasureCompletesCast(cfg Config) bool {
	if !cfg.ConvertTreasureCompletesCast || !st.sorcerySpeed || st.seat == nil || st.view == nil {
		return false
	}
	open := st.openManaOf(st.me)
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		if isLand(c) || c.ManaCost == "" {
			continue
		}
		if manaValue(c.ManaCost, 0) == open+1 {
			return true
		}
	}
	return false
}
