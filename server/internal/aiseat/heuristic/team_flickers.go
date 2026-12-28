package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// team_flickers.go is #9691: a declared flicker of a teammate's permanent,
// and a flicker that returns its pick tapped.
//
// At a Two-Headed Giant table (judged120, seed 12012506, turns 6 and 7) the
// bot activated Eldrazi Displacer ("{2}{C}: Exile another target creature,
// then return it to the battlefield tapped under its owner's control") at
// its teammate's Storm Crow token, in the team's precombat main, at +0.40.
// flicker_picks.go priced a token pick as removal, cardTargetValue priced the
// teammate's as the flat OwnPermanentTarget, and so exiling the teammate's
// token for good (CR 111.7) came out the best target. Every opposing creature
// was priced 0, though returning an untapped blocker tapped before the team
// attacks takes it out of the block.
//
//   - Config.TeamFlickersPriced: a teammate's pick is priced as the bot's own
//     would be. A token costs what it is worth; a nontoken permanent comes
//     back as a new object (CR 400.7) and gains nothing, unless it has an
//     enters ability to repeat, which keeps the flat own-permanent price.
//   - Config.TappedFlickerPicks (TargetPurpose.FlickersTapped): an opposing
//     untapped nontoken creature is priced as a tap of it (tapPicksValue,
//     with the move's other tapped picks), and an untapped creature on the
//     bot's side costs OwnPermanentTarget, as a tap of it does
//     (tap_entries.go): it comes back tapped and summoning sick, so it
//     neither attacks this turn nor blocks before its controller's next
//     untap step (CR 502.3).

// mateFlickerValue prices a flicker of teammate's permanent c.
func (p *Policy) mateFlickerValue(st *state, c *protocol.CardView, e *protocol.TargetPurposeView) float64 {
	if c.IsToken {
		return -st.permanentValue(c)
	}
	v := 0.0
	if entersRow(c) {
		v = p.cfg.OwnPermanentTarget
	}
	return v - p.tappedReturnCost(c, e)
}

// tappedReturnCost is what returning creature c of the bot's side tapped
// costs: OwnPermanentTarget for an untapped creature, nothing otherwise.
func (p *Policy) tappedReturnCost(c *protocol.CardView, e *protocol.TargetPurposeView) float64 {
	if !p.cfg.TappedFlickerPicks || e == nil || !e.FlickersTapped || c.IsToken || c.Tapped || !isCreature(c) {
		return 0
	}
	return p.cfg.OwnPermanentTarget
}

// tappedFlickerPick is the opposing creature a flicker returns tapped, for
// the caller to price with the move's other tapped picks. ok is false for
// any other pick, and for one a team Aura on the stack is about to enchant,
// which the flicker would undo (team_aura_undo.go).
func (p *Policy) tappedFlickerPick(st *state, t targetRef, e *protocol.TargetPurposeView) (*protocol.CardView, bool) {
	if !p.cfg.TappedFlickerPicks || !p.cfg.PriceTapEntries || e == nil || !e.Flickers || !e.FlickersTapped || t.Kind == "player" {
		return nil, false
	}
	c := st.bf[t.ID]
	if c == nil || c.IsToken || c.Tapped || !isCreature(c) || c.Controller == st.me || st.mate(c.Controller) || st.teamAuraAt(p.cfg, t.ID) {
		return nil, false
	}
	return c, true
}
