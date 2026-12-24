package heuristic

// discardMana is the mana a card discarded to pay a cost is priced
// against (#7814, Config.DiscardCountsAllSources): the sources the bot
// controls, tapped or not, since the card it gives up would have been
// played on a later turn, when they have all untapped. Off, it is the
// mana untapped right now, as before: at an end step after a main phase
// that tapped out, eight lands read as two, a ninth land in hand as one
// the bot is short of, and Thrill of Possibility pitching it fell below
// passing. DiscardBySources (card_choices.go) is the same count for the
// cleanup discard, a loot and a rummage; this is its twin for a cost.
func (p *Policy) discardMana(st *state) int {
	if !p.cfg.DiscardCountsAllSources {
		return st.myMana
	}
	return max(st.myMana, st.manaSources())
}
