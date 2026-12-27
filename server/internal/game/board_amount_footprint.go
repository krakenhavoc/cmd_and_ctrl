package game

// board_amount_footprint.go — the trigger-order check's reading of a draw
// or a loss of life whose amount is counted off the board
// (FootprintStep.AmountFromBoard, #9070).

// boardAmountLocked is the most an AmountFromBoard step can draw or lose on
// the board as it is: the creatures the item's controller controls, or
// their permanents with subtype Subtype, as printed or as the source's text
// names it now (CR 612.2). It answers only for the elimination rule, which
// needs a number no smaller than the real one, so a count of some of those
// creatures (the green ones) declares all of them.
//
// The number holds until the item resolves because the step reads the board
// as a FootprintCondBoard does: every item that changes, adds or removes a
// permanent conflicts with that read. It is refused after a step of the
// item's own that puts a permanent onto or takes one off the battlefield.
//
// Caller must hold g.mu.
func (g *Game) boardAmountLocked(a *triggerAccess, t *StackItem, s FootprintStep) (int, bool) {
	switch s.Kind {
	case FootprintDraw, FootprintLoseLife, FootprintLoseLifeEachOpponent:
	default:
		return 0, false
	}
	if a.emits[EventETB] || a.emits[EventLTB] || len(a.writes) > 0 {
		return 0, false
	}
	a.boardReads, a.ownReads = true, true
	word := s.Subtype
	if word != "" {
		word = g.TextReaderForEffect(t).TextSubtype(s.Subtype)
	}
	n := 0
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != t.Controller {
			continue
		}
		if s.Subtype == "" && c.IsCreature() || s.Subtype != "" && (c.HasSubtype(s.Subtype) || c.HasSubtype(word)) {
			n++
		}
	}
	return n, true
}
