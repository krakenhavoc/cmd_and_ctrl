package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// taxed_kill_hold.go is Config.HoldTaxedKillMana (#7210): before combat,
// the bot does not spend the mana that pays an attack tax (CR 508.1h)
// for a swing that kills the taxed seat this turn.
//
// In #3615's endgame1 audit, seed 211001, otc-most-wanted went four turns
// heads-up against group hug behind Sphere of Safety ({2} a creature)
// with 24 to 60 power and made no attack: each first main phase spent
// the mana on Sunhome's double strike, Olivia's counters, Goldspan Dragon
// and the rest, and combat came with nothing left for the tax. #7121
// (kill_tax.go) made the kill checks count only the attackers spare mana
// pays for, and DevelopAfterKill holds a plain development cast for the
// second main phase while the swing kills, but an activation, a cast
// with rows the kill search cannot read, or a turn plan's cast still
// went first and took the swing's mana with it.
//
// The rule, with the switch on: in the bot's own precombat main phase,
// when the all-in swing the untapped mana pays for kills a seat that
// charges an attack tax (lethalBoard.baseHits, #7121's count), and the
// move about to be made is a cast or activation whose mana leaves too
// little for that swing to kill it, the move waits: the turn's land drop
// is made instead if there is one, else the bot passes to combat
// (swingFirst, as DevelopAfterKill does). A cast that is a piece of a
// kill line (killPieceOf) is the kill search's to order, and a board
// with a drain or ping kill in reach is left to it as well. A move whose
// mana the swing can spare is made as before.
//
// What it does not do is the owner question on #7210: weighing a taxed
// attack that does not kill this turn (heads-up or not) against the
// precombat spend it gives up.
func (p *Policy) holdTaxedKillMana(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.HoldTaxedKillMana || !p.cfg.KillPaysAttackTax || st.view == nil || !st.myTurn || !st.sorcerySpeed ||
		st.step != "precombat_main" || d.Index < 0 || d.Index >= len(moves) {
		return d, false
	}
	m := moves[d.Index]
	spend, card, ok := p.moveManaSpend(st, m)
	if !ok || spend <= 0 {
		return d, false
	}
	b := p.lethalBoardOf(st)
	if b.drains || b.pings > 0 || deathDrainsOnOffer(st, b, moves) {
		return d, false
	}
	var dead *SeatEval
	for _, o := range b.opps {
		tax, known := st.seatAttackTax(o.ID)
		if !known || tax <= 0 || b.baseHits[o.ID] < o.Life {
			continue
		}
		if p.teamDamage(st, o, nil, nil, nil, nil, nil, false, nil, b.spare-spend) < o.Life {
			dead = o
			break
		}
	}
	if dead == nil {
		return d, false
	}
	if m.Kind == legal.KindCast {
		cp := decode[castParams](m.Params)
		if cost, ok := st.planCastCost(m, card, cp); ok && p.killPieceOf(st, d.Index, m, card, cp, cost, b) != nil {
			return d, false
		}
	}
	name := m.Label
	if card != nil {
		name = card.Name
	}
	d2, ok := p.swingFirst(st, moves, d, dead, &protocol.CardView{Name: name})
	if ok {
		d2.Reason += fmt.Sprintf(" (it would spend %d of the %d mana the attack tax needs)", spend, b.spare)
	}
	return d2, ok
}

// moveManaSpend is the mana move m spends, and for a cast the card it
// casts. False for a move that is neither a cast nor an activation, a
// land, or one whose cost the bot cannot read.
func (p *Policy) moveManaSpend(st *state, m legal.Move) (int, *protocol.CardView, bool) {
	switch m.Kind {
	case legal.KindCast:
		cp := decode[castParams](m.Params)
		card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
		if card == nil || isLand(card) {
			return 0, nil, false
		}
		cost, ok := st.planCastCost(m, card, cp)
		if !ok {
			return 0, nil, false
		}
		return cost.total(), card, true
	case legal.KindActivate:
		if m.Cost == nil || m.Cost.Mana == "" {
			return 0, nil, false
		}
		return manaValue(m.Cost.Mana, 0), nil, true
	}
	return 0, nil, false
}
