package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// graveyard_copy_payoff.go is #7895's Config.PriceGraveyardCopyCasts: a
// cast that sets off one of the bot's own GraveyardCopy cast payoffs
// (Arcane Bombardment: "Whenever you cast your first instant or sorcery
// spell each turn, exile an instant or sorcery card at random from your
// graveyard. Then copy each card exiled with this enchantment. You may
// cast any number of the copies without paying their mana costs") is
// worth that free copy as well as itself.
//
// Nothing priced the trigger, so the turn's first instant or sorcery was
// priced as if Bombardment were not there. judged60's
// `judged-de7e1a83-1994-s3` (seed 8060100, round 12): at 9 life, with
// Bombardment out, four mana open and Chain Reaction, Embrace the
// Unknown and Brainstorm among the graveyard's six, the bot never cast
// the Ponder in its hand ("nothing worth doing").
//
// The copy is priced as the mean of castFromGraveyardValue over the
// instant and sorcery cards in the bot's graveyard, the free-cast price a
// graveyard pick already has (returned_card.go): the pick is at random.
// The cards exiled with Bombardment on earlier turns are copied too and
// are left out, so the price is a floor. A FirstEachTurn payoff whose
// source the log shows triggering this turn, or with an instant or
// sorcery of the bot's already cast this turn, pays nothing more. The
// log is the view's recent tail, so an earlier cast that has left it is
// not seen.

// graveyardCopyPayoff is what casting card adds through the bot's own
// GraveyardCopy cast payoffs. Zero with the switch off.
func (p *Policy) graveyardCopyPayoff(st *state, card *protocol.CardView) float64 {
	n := len(p.graveyardCopySources(st, card))
	if n == 0 {
		return 0
	}
	return float64(n) * p.randomGraveyardCopyValue(st, card)
}

// graveyardCopySources are the bot's own permanents whose GraveyardCopy
// cast payoff casting card sets off now, one entry for each row.
func (p *Policy) graveyardCopySources(st *state, card *protocol.CardView) []*protocol.CardView {
	if !p.cfg.PriceGraveyardCopyCasts || card == nil || st.seat == nil {
		return nil
	}
	var out []*protocol.CardView
	for _, b := range st.bfCards() {
		if b.Controller != st.me {
			continue
		}
		for i := range b.AbilityRows {
			r := &b.AbilityRows[i]
			if r.Kind != "triggered" || r.Purpose == nil {
				continue
			}
			pay := r.Purpose.CastPayoff
			if pay == nil || !pay.GraveyardCopy || !castIsOfKind(card, pay.Spells) {
				continue
			}
			if pay.FirstEachTurn && st.castPayoffSpentThisTurn(b, card) {
				continue
			}
			out = append(out, b)
		}
	}
	return out
}

// castPayoffSpentThisTurn reports whether the log shows source b
// triggering this turn, or an instant or sorcery of the bot's (other
// than card) cast this turn, either of which uses up a "first each
// turn" payoff.
func (st *state) castPayoffSpentThisTurn(b, card *protocol.CardView) bool {
	turn := st.view.Turn.Seq
	for i := len(st.view.Log) - 1; i >= 0; i-- {
		e := &st.view.Log[i]
		if e.Turn != 0 && e.Turn < turn {
			break
		}
		if e.Turn != turn || e.Seat != st.seat.Seat {
			continue
		}
		switch {
		case e.Kind == protocol.LogTrigger && e.CardID == b.InstanceID:
			return true
		case e.Kind == protocol.LogCast && e.CardID != card.InstanceID:
			if c := st.loggedCard(e.CardID); c != nil && (isType(c, "instant") || isType(c, "sorcery")) {
				return true
			}
		}
	}
	return false
}

// loggedCard is the card a log entry names, where the view still shows
// it: in a graveyard, on the stack or on the battlefield.
func (st *state) loggedCard(id string) *protocol.CardView {
	if c := st.graveyard[id]; c != nil {
		return c
	}
	if c := st.bf[id]; c != nil {
		return c
	}
	for i := range st.view.Stack.Cards {
		if c := &st.view.Stack.Cards[i]; c.InstanceID == id {
			return c
		}
	}
	return nil
}

// randomGraveyardCopyValue is the mean free-cast price of the instant
// and sorcery cards in the bot's graveyard, card itself left out: the
// copy a GraveyardCopy payoff casts is one of them at random.
func (p *Policy) randomGraveyardCopyValue(st *state, card *protocol.CardView) float64 {
	var sum float64
	n := 0
	for _, g := range st.myGraveyardCards() {
		if g.InstanceID == card.InstanceID || !(isType(g, "instant") || isType(g, "sorcery")) {
			continue
		}
		sum += p.castFromGraveyardValue(st, g)
		n++
	}
	if n == 0 {
		return 0
	}
	return sum / float64(n)
}
