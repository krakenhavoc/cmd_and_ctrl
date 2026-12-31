package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ramp_first.go — the owner's decision of 2026-12-21 (#6655, #6625;
// ADR 0126 §2's amendment of that date): ramp first on turns 2 and 3.
//
// ADR 0126 §2 prices a rock or a ramp spell at ManaSource plus one
// RampPerMana for each mana of the open deficit, less the card: Arcane
// Signet on turn 2 is +0.80. A small creature cast now, or removal at
// one, is priced by its body and keywords and outbids it (Goldvein Hydra
// for X=1 at +2.99, Arc Trail at an X=1 Hydra at +4.63), and the turn
// plan's two-turn line credits nothing past its horizon, so the rock
// that makes mana every later turn loses. The owner ruled that on the
// bot's own turns 2 and 3 a mana rock or a ramp spell goes first, ahead
// of a small creature or removal aimed only at small creatures, and that
// a real threat is still answered.
//
// With Config.RampFirstEarly on, in the bot's own main phase with an
// empty stack on rounds 2 and 3, when the decision casts
//
//   - a creature that is not a commander and makes no mana, whose power
//     (with an X creature's X) is at most rampFirstSmallPower, or
//   - a spell that is not a creature, aimed at one or more opponents'
//     creatures and at no other permanent, every one of them small: not
//     a commander, power (counters included, as the view sends it) at
//     most rampFirstSmallPower,
//
// and a ramp cast is on offer priced above the pass bar, the ramp cast
// goes first. A ramp cast is a noncreature card, not a commander, that
// is a repeatable mana source or a spell whose purpose puts lands onto
// the battlefield, with a ramp premium (the deficit is open). The one
// that makes the most mana is taken, then the dearer. Anything else the
// decision makes (a land drop, a commander, a bigger creature, removal
// at a creature with power 3 or more or at a commander) is left alone,
// and the next window decides again with the rock on the battlefield.

// rampFirstSmallPower is the largest power a "small" creature has, for
// a creature cast and for a removal target.
const rampFirstSmallPower = 2

// rampFirstFirstRound and rampFirstLastRound are the rounds the rule
// covers, the bot's own turns 2 and 3.
const rampFirstFirstRound, rampFirstLastRound = 2, 3

// rampFirst replaces a decision that casts a small creature, or removal
// at small creatures only, with the best ramp cast on offer.
func (p *Policy) rampFirst(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.RampFirstEarly || !st.sorcerySpeed || st.view == nil || st.seat == nil ||
		d.Index < 0 || d.Index >= len(moves) || len(st.generalVals) != len(moves) {
		return d, false
	}
	round := st.view.Turn.Number
	if round < p.rampFirstFrom() || round > rampFirstLastRound {
		return d, false
	}
	if !p.rampFirstYields(st, moves[d.Index]) {
		return d, false
	}
	best, bestAmt, bestVal := -1, 0, p.cfg.PassThreshold
	for i := range moves {
		if i == d.Index {
			continue
		}
		amt := max(p.rampCastAmount(st, moves[i]), p.rampCrackAmount(st, moves[i]), p.rampCreatureAmount(st, moves[i]))
		if amt <= 0 || st.generalVals[i] <= p.cfg.PassThreshold {
			continue
		}
		if best < 0 || amt > bestAmt || (amt == bestAmt && st.generalVals[i] > bestVal) {
			best, bestAmt, bestVal = i, amt, st.generalVals[i]
		}
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("ramp first on turn %d, before %s (+%.2f)", round, moves[d.Index].Label, bestVal)}, true
}

// rampCastAmount is the mana a ramp cast adds each turn: a noncreature,
// noncommander card that is a repeatable mana source, or whose purpose
// puts lands onto the battlefield, while its ramp premium is open. Zero
// for anything else.
func (p *Policy) rampCastAmount(st *state, m legal.Move) int {
	if m.Kind != legal.KindCast {
		return 0
	}
	cp := decode[castParams](m.Params)
	c := st.castSource(cp.InstanceID)
	if c == nil || c.IsCommander || isCreature(c) || isLand(c) {
		return 0
	}
	if n := p.castMana(c, cp); n > 0 && p.rampFor(st, c, n) > 0 {
		return n
	}
	if n := castPurpose(c, cp).lands; n > 0 && p.rampFor(st, c, n) > 0 {
		return n
	}
	return 0
}

// rampFirstYields reports whether a move is one that ramp goes ahead
// of: a small creature's cast, or removal aimed only at small creatures
// of the opponents'.
func (p *Policy) rampFirstYields(st *state, m legal.Move) bool {
	if m.Kind != legal.KindCast {
		return false
	}
	cp := decode[castParams](m.Params)
	c := st.castSource(cp.InstanceID)
	if c == nil || c.IsCommander || isLand(c) {
		return false
	}
	if p.crewlessVehicle(st, c) || p.rampFirstYieldsDraw(c, cp) {
		// #9040 (ramp_first_draws.go): and a draw spell that makes no body.
		return true
	}
	if isCreature(c) {
		// #6655: Dockside Extortionist makes mana when its count does.
		return repeatableMana(c) == 0 && p.countedTreasures(st, c) == 0 && c.Power+cp.XValue <= rampFirstSmallPower
	}
	aimed := false
	for _, t := range cp.Targets {
		if t.Kind == "player" {
			continue
		}
		tc := st.bf[t.ID]
		if tc == nil || tc.Controller == st.me {
			return false
		}
		if !(isCreature(tc) && smallCreature(tc)) && !p.trinket(tc) {
			return false
		}
		aimed = true
	}
	return aimed
}

// smallCreature reports whether a creature on the battlefield is small
// for rampFirst: not a commander, power at most rampFirstSmallPower. The
// view's Power already counts +1/+1 and -1/-1 counters.
func smallCreature(c *protocol.CardView) bool {
	return !c.IsCommander && c.Power <= rampFirstSmallPower
}
