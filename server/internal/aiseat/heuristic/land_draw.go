package heuristic

import (
	"fmt"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_draw.go is #7598's Config.DrawFindsLandDrop: a draw instant worth
// casting now is not held for the end step while a card it draws could be
// this turn's land.
//
// endStepDraw (eot_draws.go) already casts such a draw when it is the
// line's own cast. HoldUpMana (holdup.go) did not read the land drop: on
// bot39's seed 7740007 the bot had nine mana, its drop unused, no land in
// hand, and Storm of Souls and Intellectual Offering to cast at +2.40
// each. EndStepDrawEdge doubled the held Offering to +4.80, the bot
// passed, and the land it drew at the end step came a turn late.
//
// So in the bot's own first main phase, with landDropFindable:
//
//   - a draw instant priced no lower than the decision's one cast takes
//     its place. Undeclared spells share one floor price, so such ties
//     are common, and only the draw can find the land.
//   - when the line casts a draw instant, no draw instant is a hold card
//     for holdUp: the draw is cast, not held. Any other hold (a
//     counterspell, a shield, removal) is weighed against it as before.
//
// A line worth more than the draw is still weighed against the held draw.
// The open drop is a reason to cast the draw now, not to spend its mana on
// something else, which would put the land off further: in
// judged-fcde5115-634-s3 the bot would tap out for Chief of the Foundry
// under Fact or Fiction.
//
// A card that is an answer too (a modal counterspell, a draw that removes
// or shields) is left out of both, and held as before.

// landDrawWindow reports whether the switch applies in this window.
func (p *Policy) landDrawWindow(st *state, moves []legal.Move) bool {
	return p.cfg.DrawFindsLandDrop && st.sorcerySpeed && st.step == "precombat_main" && st.landDropFindable(moves)
}

// isLandDraw reports whether m casts a draw instant that is no answer.
func (p *Policy) isLandDraw(st *state, m legal.Move) bool {
	card, cp, ok := isEndStepDraw(p.cfg, st, m)
	return ok && castPurpose(card, cp).drawsAny() && !drawAnswers(card)
}

// withoutLandDraws is holds less the draw instants, when the line (indices
// into moves) casts one for the land drop.
func (p *Policy) withoutLandDraws(st *state, moves []legal.Move, line []int, holds []holdCard) []holdCard {
	if !p.landDrawWindow(st, moves) ||
		!slices.ContainsFunc(line, func(i int) bool { return p.isLandDraw(st, moves[i]) }) {
		return holds
	}
	return slices.DeleteFunc(holds, func(h holdCard) bool {
		return h.kind == holdSure && h.pick == "" && !drawAnswers(h.card)
	})
}

// drawForLand puts a draw instant in the place of the decision d, a single
// other cast worth no more than the draw.
func (p *Policy) drawForLand(st *state, moves []legal.Move, d aiseat.Decision, plan []aiseat.PlanMember) (aiseat.Decision, bool) {
	vals := st.generalVals
	if !p.landDrawWindow(st, moves) || len(plan) > 1 || len(vals) != len(moves) ||
		d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindCast || p.isLandDraw(st, moves[d.Index]) {
		return d, false
	}
	best := -1
	for i, m := range moves {
		if vals[i] >= vals[d.Index] && (best < 0 || vals[i] > vals[best]) && p.isLandDraw(st, m) {
			best = i
		}
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("draw first, it may find this turn's land (%+.2f): before %s (%s)",
		vals[best], moves[d.Index].Label, d.Reason)}, true
}

// drawAnswers reports whether a card that draws is also an answer worth
// keeping for the opponents' turns, in any of its modes: it targets the
// stack, or declares that it removes, protects, saves, prevents or
// restricts.
func drawAnswers(c *protocol.CardView) bool {
	if answersStack(c.TargetMode) || declaresAnswer(c.Purpose) {
		return true
	}
	if c.Modes == nil {
		return false
	}
	return slices.ContainsFunc(c.Modes.Options, func(o protocol.ModeOptionView) bool {
		return answersStack(o.TargetMode) || declaresAnswer(o.Purpose)
	})
}

func answersStack(targetMode string) bool {
	return targetMode == "stack_spell" || targetMode == "stack_ability" || targetMode == "stack_item"
}

func declaresAnswer(ps *protocol.PurposeView) bool {
	return slices.ContainsFunc([]string{"remove", "protect", "survive", "prevent", "restrict"}, ps.Declares)
}
