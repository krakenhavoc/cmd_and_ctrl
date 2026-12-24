package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// modal_hold.go is Config.HoldModalInstants (#7718): a modal instant
// whose modes on offer only hit players waits for the opponents' turns.
//
// In its own main phase on turn 3 the bot cast Kolaghan's Command to make
// a player discard and to deal 2 damage to a player, with nothing else to
// spend the mana on (judged-a260daac-447-s3). Its price is the sum of the
// modes on offer now; nothing in it stands for the other modes, which on
// an opponent's turn may kill an attacker or a mana rock.
//
// Mana untapped in the bot's turn is still there in the end step before
// its next one (CR 502.3), and a discard or 2 damage to a player is worth
// the same then. So, as eot_draws.go holds a draw instant, in the bot's
// own main phase a decision whose only cast this turn is such an instant
// passes instead. The card stays in hand and every mode stays on offer:
// in an opponent's turn the ordinary price decides, and ADR 0126 §5's
// leftover window casts it in the end step before the bot's turn when
// nothing better came up.
//
// Such an instant is one cast from hand for its mana alone, with modes
// to choose from and fewer chosen than it prints, with at least one
// target and every target a player, and whose chosen modes neither draw
// nor put lands onto the battlefield. A cast that picks a permanent or a card is not held: that
// pick is the better pair of modes. A kill is cast before this hold is
// read (pinger.go, lethal_search.go).

// isHeldModal reports whether m casts such a modal instant.
func isHeldModal(st *state, m legal.Move) (*protocol.CardView, bool) {
	if m.Kind != legal.KindCast || !planEligible(m) {
		return nil, false
	}
	cp := decode[castParams](m.Params)
	if cp.FromZone != "" && cp.FromZone != "hand" {
		return nil, false
	}
	card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
	if card == nil || !isType(card, "instant") || isPermanentSpell(card) || card.Modes == nil {
		return nil, false
	}
	if len(cp.Modes) == 0 || len(cp.Modes) >= len(card.Modes.Options) {
		return nil, false
	}
	targets := spellTargets(card, cp)
	if len(targets) == 0 {
		// Goblin Surprise's team pump or tokens: no pick to keep for.
		return nil, false
	}
	for _, t := range targets {
		if t.Kind != "player" {
			return nil, false
		}
	}
	ps := castPurpose(card, cp)
	if ps.drawsAny() || ps.tutors > 0 || ps.lands > 0 {
		return nil, false
	}
	return card, true
}

// modalToEndStep is the main-phase hold: when the decision d, the line's
// only cast this turn, is such a modal instant, it returns a pass that
// holds it.
func (p *Policy) modalToEndStep(st *state, moves []legal.Move, d aiseat.Decision, plan []aiseat.PlanMember) (aiseat.Decision, bool) {
	if !p.cfg.HoldModalInstants || !st.sorcerySpeed || d.Index < 0 || d.Index >= len(moves) {
		return d, false
	}
	for _, pm := range plan {
		if !pm.Held && pm.Index != d.Index {
			return d, false
		}
	}
	m := moves[d.Index]
	if _, ok := isHeldModal(st, m); !ok {
		return d, false
	}
	pass := passOrDecline(moves)
	if pass < 0 {
		return d, false
	}
	return aiseat.Decision{Index: pass, Reason: fmt.Sprintf("hold the modal instant for a better pair of modes: %s (%s)", m.Label, d.Reason)}, true
}
