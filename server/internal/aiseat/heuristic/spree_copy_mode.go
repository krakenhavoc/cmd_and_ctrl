package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// spree_copy_mode.go is Config.PriceModeTokenCopies (#8198): a modal
// card's bullet that makes a token copy of a permanent the bot controls
// is priced by the copy it makes, as copy_pick.go prices a trigger's.
//
// Three Steps Ahead's "+ {3} — Create a token that's a copy of target
// artifact or creature you control" was priced at the flat
// OwnPermanentTarget whatever it copied. On bot115's seed 11500105 round
// 5 the azorius seat cast it with the copy and draw modes at its own
// commander, Dragonlord Ojutai, tied with a copy of its Fellwar Stone, and
// the legend rule (CR 704.5j) put one of the two Ojutais into the
// graveyard: the 3 mana bought nothing.
//
// The bullet now declares its pick a token copy (makes_token_copy), so
// copy_held_legend.go reads a legend the bot already controls as what the
// legend rule leaves, usually nothing. With the switch:
//   - a Spree bullet (it has its own Cost, CR 702.172a) whose copy the
//     legend rule leaves worth nothing is charged half OwnPermanentTarget:
//     its mana buys nothing, so the same cast without that bullet ranks
//     above it;
//   - a copy the legend rule does not take gets copyPickTie on the
//     copy's worth (copyBody, and what its entry does, copy_enter_trigger.go),
//     so the better copy is the pick.
//
// Off (BaselineConfig and the arena's `heuristic-without:PriceModeTokenCopies`)
// the bullet's pick keeps its flat price beside the held-legend read.

// modeTokenCopyDelta is what the rule adds to a modal cast's target value.
func (p *Policy) modeTokenCopyDelta(st *state, card *protocol.CardView, cp castParams, targets []targetRef) float64 {
	if !p.cfg.PriceModeTokenCopies || card == nil || card.Modes == nil || len(cp.Modes) == 0 {
		return 0
	}
	var v float64
	for _, t := range targets {
		if t.Kind != "card" || t.Mode < 0 || t.Mode >= len(cp.Modes) {
			continue
		}
		opt := cp.Modes[t.Mode]
		if opt < 0 || opt >= len(card.Modes.Options) {
			continue
		}
		e := castEntryFor(card, cp, t)
		c := st.bf[t.ID]
		if e == nil || !e.MakesTokenCopy || c == nil || c.Controller != st.me {
			continue
		}
		if p.heldLegendCopy(st, t, e) {
			if hv, _ := p.heldLegendCopyValue(st, t, e); hv <= 0 && card.Modes.Options[opt].Cost != "" {
				v -= p.cfg.OwnPermanentTarget / 2
			}
			continue
		}
		body := copyBody(c)
		if isCreature(&body) && body.Toughness <= 0 {
			continue
		}
		v += copyPickTie(p.cfg, st.w.permanentValue(&body)+p.copyEnterValue(st, c))
	}
	return v
}
