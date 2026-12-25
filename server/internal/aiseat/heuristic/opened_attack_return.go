package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// opened_attack_return.go is #7631's Config.OpenedAttackMeetsReturn: the
// attack a held removal opens is weighed against the creature the removal
// hands over.
//
// Held instant removal is let go before the bot's attack when removing its
// pick opens that attack (hold_removal.go, keep_answers.go), and
// cantBlockValue reads the pick as a blocker that is gone. Beast Within
// gives the pick's controller a 3/3 that can block at once. So the bot cast
// it at a summoning-sick 3/1 Master of Death for an attack read as +2.44
// (seed 11500005) and at a 3/3 Psychosis Crawler for +1.80 (seed 11500001),
// and then attacked another player both times: the Beast blocked as well as
// the creature it replaced. The kill search already leaves such removal out
// (blockersRemoved, lethal_search.go).
//
// With the switch on, a pick whose entry declares a creature in return
// (tokens, or a face-down 2/2) opens only what the attack still gains with
// that creature untapped on its controller's side. Removal of a flier by a
// spell that leaves a ground token still opens the air, and a 1/1 in place
// of a 5/5 still opens the ground.

// removalOpens is the attack pick t (creature bc) of a removal cast opens:
// cantBlockValue's gain, or less when what the removal returns can block.
func (p *Policy) removalOpens(st *state, card *protocol.CardView, cp castParams, t targetRef, bc *protocol.CardView) float64 {
	picks := []*protocol.CardView{bc}
	gain := p.cantBlockValue(st, picks)
	if gain <= 0 || !p.cfg.OpenedAttackMeetsReturn {
		return gain
	}
	bodies := returnedBodies(bc, castEntryFor(card, cp, t))
	if len(bodies) == 0 {
		return gain
	}
	for _, o := range st.opps {
		if o.ID == bc.Controller {
			ns := p.forecastState(st, append(copyCards(st), bodies...))
			return min(gain, p.cantBlockGain(st, ns, o, picks, false))
		}
	}
	return gain
}

// returnedBodies is the untapped creatures entry e hands the controller of
// the permanent bc it removes.
func returnedBodies(bc *protocol.CardView, e *protocol.TargetPurposeView) []protocol.CardView {
	if e == nil || e.Returns == nil {
		return nil
	}
	var out []protocol.CardView
	body := func(power, toughness int, faceDown bool) {
		out = append(out, protocol.CardView{
			InstanceID: fmt.Sprintf("returned:%s:%d", bc.InstanceID, len(out)),
			Controller: bc.Controller,
			Owner:      bc.Controller,
			TypeLine:   "Creature",
			Power:      power,
			Toughness:  toughness,
			IsToken:    !faceDown,
			FaceDown:   faceDown,
		})
	}
	for i := 0; i < e.Returns.CreatureTokens; i++ {
		body(e.Returns.TokenPower, e.Returns.TokenToughness, false)
	}
	for i := 0; i < e.Returns.FaceDown; i++ {
		body(2, 2, true) // CR 708.2a
	}
	return out
}
