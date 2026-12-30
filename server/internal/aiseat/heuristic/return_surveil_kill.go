package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// return_surveil_kill.go is #6699's Config.ReturnSeesSurveilKill: a
// creature card returned from the graveyard whose "whenever you surveil"
// row finishes an opponent is priced for that kill.
//
// At 1 life in its own end step, with heuristic1 also at 1, the bot's
// Mirko, Obsessive Theorist returned H.E.R.B.I.E. (a 1/1 flier) rather than
// Whispering Snitch, whose first surveil of each turn deals 1 damage to each
// opponent. Tocasia's Dig Site ({3}, {T}: Surveil 1) would set it off on
// the bot's next turn and kill heuristic1 (judged-56f79285-2100-s3). The
// return priced both as bodies: Snitch's row declared nothing, and nothing
// said the bot could surveil.
//
// Snitch's row now declares one firing (Fires: you_surveil,
// DamageEachOpponent 1, LifeGain 1), and an activated row that always
// surveils declares it (Purpose.Surveil, Dig Site's 1). With the switch
// on, a returned creature whose you_surveil rows deal or drain each
// opponent at least one live opponent's life adds
// returnSurveilKillShare × LethalBonus for each such opponent, once the
// bot has a surveil it can make by its next turn: an activated row on
// another permanent it controls whose mana its other sources pay, or a
// spell in hand that declares one. The kill is a turn away and can be
// answered, so it takes the share a tutored drain's kill takes
// (tutor_board.go).

// returnSurveilKillShare is the share of LethalBonus each opponent a
// returned you_surveil row kills is worth: tutorLethalShare's turn away.
const returnSurveilKillShare = tutorLethalShare

// surveilKillReturn is what returning creature card c adds for the
// opponents its you_surveil rows kill. Zero with the switch off, for a card
// that declares no such row, and while the bot has no surveil to make.
func (p *Policy) surveilKillReturn(st *state, c *protocol.CardView) float64 {
	if !p.cfg.ReturnSeesSurveilKill || c == nil || c.Unimplemented || !isCreature(c) {
		return 0
	}
	each := surveilFiringHarm(c)
	if each <= 0 || !st.canSurveilSoon(c.InstanceID) {
		return 0
	}
	kills := 0
	for _, o := range st.oneLifeEach(st.opps) {
		if !o.Eliminated && !o.CantLoseLife && o.Life > 0 && each*st.eachLossOn(o.ID, true) >= o.Life {
			kills++
		}
	}
	return returnSurveilKillShare * p.cfg.LethalBonus * float64(kills)
}

// surveilFiringHarm is the damage or life loss to each opponent one
// firing of c's you_surveil rows declares.
func surveilFiringHarm(c *protocol.CardView) int {
	n := 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "you_surveil" {
			n += r.Purpose.DamageEachOpponent + r.Purpose.LoseLifeEachOpponent
		}
	}
	return n
}

// canSurveilSoon reports whether the bot has a surveil to make by its next
// turn, without the card `except`: a spell in hand that declares one, or an
// activated row on a permanent it controls that declares one and whose mana
// cost the bot's other sources cover.
func (st *state) canSurveilSoon(except string) bool {
	for _, h := range st.seatHand() {
		if h.InstanceID != except && !isLand(&h) && h.Purpose != nil && h.Purpose.Surveil > 0 {
			return true
		}
	}
	sources := st.manaSources()
	for _, b := range st.bfCards() {
		if b.Controller != st.me || b.InstanceID == except || b.Unimplemented {
			continue
		}
		for i := range b.ActivatedAbilities {
			a := &b.ActivatedAbilities[i]
			if a.Purpose == nil || a.Purpose.Surveil <= 0 {
				continue
			}
			others := sources
			if a.TapCost {
				// Tapping it for the surveil, it makes no mana.
				others -= repeatableMana(b)
			}
			if manaValue(a.ManaCost, 0) <= others {
				return true
			}
		}
	}
	return false
}
