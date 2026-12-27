package heuristic

// holdup_turn.go is Config.HoldUpKeepsTurn (#6770): a hold-up that an
// earlier main-phase window of this turn chose is not undone by a later
// one for less than the hold is worth.
//
// holdUp (holdup.go) keeps an instant's mana open only when the hold is
// worth Config.PassThreshold more than the turn's best development. That
// margin is a bias toward developing, and holdUp charged it again in
// every sorcery-speed window. So a hold chosen precombat by 0.30 was
// undone postcombat when the hold's price drifted by 0.12 against an
// unchanged development: data79's seed 7979304 (round 7, blc-family-
// matters) held 5 mana for Intellectual Offering precombat (+5.72 over
// Arthur, Marigold Knight's +5.42), then cast Arthur in the second main
// phase with the hold at +5.60, and the Offering was never cast in 22
// offers. With the switch on, once this turn's holdUp has held a card,
// a later window of the same turn keeps holding it while the hold is
// still worth more than the development at all; the margin was paid
// when the hold was first chosen.
//
// Off (BaselineConfig and `heuristic-without:HoldUpKeepsTurn`) every
// window charges the margin again.

// noteHoldUp remembers that this turn's holdUp held hold's card.
func (p *Policy) noteHoldUp(st *state, hold *planCandidate) {
	if hold != nil && hold.card != nil {
		// #9120 (discard_held_up.go).
		p.noteDiscardHold(st, hold.card.InstanceID, hold.value)
	}
	if !p.cfg.HoldUpKeepsTurn || hold == nil || hold.card == nil || hold.card.InstanceID == "" {
		return
	}
	h := p.holdUpThisTurn
	if h == nil || h.seat != st.me || h.turn != st.view.Turn.Seq {
		h = &turnHolds{seat: st.me, turn: st.view.Turn.Seq, ids: map[string]bool{}}
		p.holdUpThisTurn = h
	}
	h.ids[hold.card.InstanceID] = true
}

// holdUpMargin is how much more than the turn's best development a hold
// of hold's card must be worth: Config.PassThreshold, or nothing when an
// earlier window of this turn held the same card.
func (p *Policy) holdUpMargin(st *state, hold *planCandidate) float64 {
	if !p.cfg.HoldUpKeepsTurn || hold == nil || hold.card == nil {
		return p.cfg.PassThreshold
	}
	h := p.holdUpThisTurn
	if h == nil || h.seat != st.me || h.turn != st.view.Turn.Seq || !h.ids[hold.card.InstanceID] {
		return p.cfg.PassThreshold
	}
	return 0
}
