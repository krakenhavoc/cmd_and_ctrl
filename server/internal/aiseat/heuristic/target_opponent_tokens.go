package heuristic

// target_opponent_tokens.go is Config.PriceTargetOpponentTokens (#10117,
// bot325's instant-timing audit, round 11).
//
// Call the Coppercoats ("Choose any number of target opponents. Create X
// 1/1 white Human Soldier creature tokens, where X is the number of
// creatures those opponents control") declares TokensCounted
// target_opponents_creatures with the token's 1/1 body
// (flash_hold_player_targets.go reads it for the hold). Its cast was
// still priced as a card with no amount: the flat +2.41 whatever the
// opponents it named controlled. Here the cast's player targets count the
// tokens before the purpose is priced, so every token price reads them
// (TokenWeight, the declared body, the creature-enter payoffs), as
// withXTokens does at a cast's X (x_tokens.go, #8015). Naming opponents
// who control no creature makes none, and the cast is priced at that.

// withTargetOpponentTokens is ps with the tokens its target opponents'
// creatures make, unchanged with the switch off or for a purpose that
// makes none.
func (st *state) withTargetOpponentTokens(cfg Config, ps purposeSet, targets []targetRef) purposeSet {
	if !cfg.PriceTargetOpponentTokens || ps.oppCountTokenBody == nil {
		return ps
	}
	named := map[string]bool{}
	for _, t := range targets {
		if t.Kind == "player" && t.ID != st.me && st.isOpponent(t.ID) {
			named[t.ID] = true
		}
	}
	n := 0
	for seat := range named {
		n += len(st.creaturesOf(seat))
	}
	if n == 0 {
		return ps
	}
	ps.tokens += n
	ps.creatureTokens += n
	ps.tokenBody = ps.oppCountTokenBody
	ps.bodiedTokens += n
	return ps
}
