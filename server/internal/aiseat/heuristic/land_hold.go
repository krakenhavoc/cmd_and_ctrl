package heuristic

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_hold.go is #6787's Config.LandBeforeHold: the turn's land drop is
// played before a hold passes the last main phase.
//
// Several rules turn the bot's decision into a pass so that mana waits
// for the end step before its turn: flashToEndStep holds a flash
// creature (#6680), and the turn plan holds members it would rather cast
// at instant speed. The land drop was never that decision, so it was
// dropped with it. In the turn's last main phase that loses the land
// drop for the turn, since a land can't be played in the end step, and
// the land would have added mana for the very card being held. In the
// round-11 self-play scan all eight such windows in 240 games were holds:
// Ancient Stone Idol held six times on the mkc precon table with a
// Mountain, Tocasia's Dig Site or Hostile Desert in hand (H 13700 round
// 12: Mountain at +8.01), and a plan of High Fae Trickster and Faerie
// Mastermind at the end step with an Island in hand (D 13331 round 8).
//
// With the switch on, a pass in the turn's last main-phase window, the
// stack empty, plays instead the land drop priced highest by the general
// scoring, when that price clears the pass threshold. The hold is
// decided again in the next window, with the land's mana counted.
//
// A bounce land is not played there while no other land of the bot's is
// tapped (holdBounceCostsMana, #10277): it enters tapped and returns an
// untapped land, so it takes away mana the hold was keeping. In
// judged-b7b38529-137-s0 (judged152, seed 15251100 round 3) the bot held
// three lands for Putrefy, played Golgari Rot Farm "before the hold",
// returned a Forest, and could not cast Putrefy on the opponent's turn.

// landBeforeHold returns the land drop to play in place of the pass d.
func (p *Policy) landBeforeHold(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.LandBeforeHold || !(st.leftover || p.landWhileFloating(st, moves, d)) || !st.sorcerySpeed || d.Index < 0 || d.Index >= len(moves) ||
		moves[d.Index].Kind != legal.KindPass || len(st.generalVals) != len(moves) {
		return d, false
	}
	best, bestVal := -1, p.cfg.PassThreshold
	for i := range moves {
		if moves[i].Kind == legal.KindLand && st.generalVals[i] > bestVal && !holdBounceCostsMana(st, moves[i]) {
			best, bestVal = i, st.generalVals[i]
		}
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("land drop before the hold (%s) (+%.2f)", d.Reason, bestVal)}, true
}

// holdBounceCostsMana reports that land drop m is a bounce land
// (Purpose.ReturnsLandOnEntry) with no tapped land of the bot's to
// return, so playing it before the hold costs the hold an untapped land
// (#10277). The bounce land itself enters tapped; it is not counted.
func holdBounceCostsMana(st *state, m legal.Move) bool {
	c := st.castSource(decode[castParams](m.Params).InstanceID)
	if c == nil || c.Purpose == nil || !c.Purpose.ReturnsLandOnEntry {
		return false
	}
	for _, b := range st.bfCards() {
		if b.Controller == st.me && isLand(b) && b.Tapped {
			return false
		}
	}
	return true
}

// landBeforeX is #6902's Config.LandBeforeX: an X spell waits for the
// turn's untapped land drop.
//
// A cast with X is offered at the most the bot's mana pays, so a cast
// made before the land drop leaves the land's mana out of X; the land is
// played after it anyway. In #3615's round-11 judged study Jacked Rabbit
// was cast for X=7 with a Forest in hand (blc-peace-offering, seed 24505):
// the Forest first casts it for X=8.
//
// With the switch on, in the bot's own main phase with an empty stack,
// when the decision casts a spell with X and a land drop that enters
// untapped is priced above the pass threshold, the best such land is
// played instead. The cast is decided again in the next window, with the
// land's mana counted. The cast stays first when the bigger X is worth
// less (biggerXIsWorse).
func (p *Policy) landBeforeX(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.LandBeforeX || !st.sorcerySpeed || d.Index < 0 || d.Index >= len(moves) ||
		moves[d.Index].Kind != legal.KindCast || len(st.generalVals) != len(moves) ||
		decode[castParams](moves[d.Index].Params).XValue <= 0 {
		return d, false
	}
	best, bestVal := -1, p.cfg.PassThreshold
	for i := range moves {
		if moves[i].Kind != legal.KindLand || st.generalVals[i] <= bestVal {
			continue
		}
		c := st.castSource(decode[castParams](moves[i].Params).InstanceID)
		if c == nil || !p.landEntersUntapped(st, c) {
			continue
		}
		best, bestVal = i, st.generalVals[i]
	}
	if best < 0 || p.biggerXIsWorse(st, moves[d.Index], st.castSource(decode[castParams](moves[best].Params).InstanceID)) {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("land drop before the X spell (%s) (+%.2f)", d.Reason, bestVal)}, true
}

// biggerXIsWorse is Config.LandBeforeXPricesX (#7684): it reports whether
// cast m is priced lower at the X the mana of `land` would pay for than at
// the X on offer. The enumerator offers a cast at the most X the mana
// pays, so once the land is down the smaller X can't be chosen: in
// judged-94fcbfcd-892-s2 the Forest grew Cataclysmic Prospecting from X=5
// (+8.26) to X=6 (-1.54), which kills the bot's own Moraug.
//
// The bigger X counts the land's mana alone, one X for each {X} in the
// cost, rounded up: the mana left over at the X on offer is not known.
func (p *Policy) biggerXIsWorse(st *state, m legal.Move, land *protocol.CardView) bool {
	if !p.cfg.LandBeforeXPricesX || land == nil {
		return false
	}
	mm := p.manaModel(st)
	return p.biggerXIsWorseBy(st, m, len(st.withUntappedLand(land).manaAvailable(mm))-len(st.manaAvailable(mm)))
}

// biggerXIsWorseBy is biggerXIsWorse for gain more mana, at least one,
// from any source: a land drop, or a rock's net mana (rock_before_x.go).
func (p *Policy) biggerXIsWorseBy(st *state, m legal.Move, gain int) bool {
	cp := decode[castParams](m.Params)
	xs := 1
	card := st.castSource(cp.InstanceID)
	if p.stealXBounded(card, len(cp.OptionalCosts) > 0) != nil {
		// #8259: the smaller X stays on offer beside the bigger one.
		return false
	}
	if card != nil {
		xs = max(strings.Count(strings.ToUpper(card.ManaCost), "{X}"), 1)
	}
	gain = max(gain, 1)
	bigger, ok := withXValue(m, cp.XValue+(gain+xs-1)/xs)
	if !ok {
		return false
	}
	now, _ := p.valueOf(st, m)
	then, _ := p.valueOf(st, bigger)
	return then < now
}
