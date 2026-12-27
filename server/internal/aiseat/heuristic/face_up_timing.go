package heuristic

import (
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// face_up_timing.go is #9111: the timing rules for casts and activations,
// applied to the turn-face-up special action (CR 702.37e, 708.6) when it
// costs only mana.
//
// valueOfTurnFaceUp prices the flip the same in every window. Casts and
// activations have two timing rules that it never got:
//
//   - Config.FaceUpWaitsForMain: the bot's own upkeep and draw step are
//     not a spend window (waitmain.go, ADR 0126's owner amendment). A land
//     tapped there stays tapped through both main phases, and the same
//     flip is on offer in the main phase beside the turn plan and every
//     sorcery-speed use of that mana. bot250's audit games had the flip
//     taken in 19 of 43 own-upkeep offers. In game 04e9468f (seed
//     25000500–503, round 10) Titania ({4}{G}{G}) and Yedora ({4}{G})
//     were turned up before the draw.
//   - Config.LeftoverFaceUp: at the end step before the bot's turn, with
//     the stack empty, mana that isn't spent empties and the lands untap
//     (ADR 0126 §5). A flip paid from it costs nothing the bot keeps, so
//     it clears LeftoverThreshold, as a cast or activation that costs only
//     mana does. In game a8c43166 (seed 25000300, round 13, seq 2690) the
//     bot passed there with six sources untapped while Ainok Survivalist's
//     megamorph (+1.10) and Body of Knowledge (+1.00) were on offer. On its
//     own turn the same flip would cost that turn's mana.
//
// Only a flip paid in mana alone is covered. One that reveals, sacrifices,
// discards, returns or pays life (the move names the card, or its label
// says "pay N life") keeps its price and its bar. A Treasure cracked for it
// is a card spent, as for a leftover cast (leftover_treasure.go).

// faceUpManaLabel is the run of mana symbols that opens a turn-face-up
// move's label after "Turn face up ": "{1}{G}" of "Turn face up {1}{G}
// (megamorph, +1/+1 counter) Ainok Survivalist", "{X}{X}" of "Turn face up
// {X}{X} Walking Ballista for X=3". It is empty for a label whose cost is
// not mana: "Turn face up — pay 5 life". The label is the enumerator's,
// not card text.
func faceUpManaLabel(label string) string {
	rest, ok := strings.CutPrefix(label, "Turn face up ")
	if !ok {
		return ""
	}
	n := 0
	for strings.HasPrefix(rest[n:], "{") {
		j := strings.IndexByte(rest[n:], '}')
		if j < 2 {
			return ""
		}
		n += j + 1
	}
	return rest[:n]
}

// faceUpManaCost is the mana a turn-face-up move pays, and whether that is
// all it pays.
func faceUpManaCost(m legal.Move) (string, int, bool) {
	if m.Kind != legal.KindSpecialAction {
		return "", 0, false
	}
	sp := decode[specialActionParams](m.Params)
	if sp.Kind != "turn_face_up" || sp.DiscardID != "" || len(sp.ReturnIDs) > 0 ||
		paramsSet(m.Params, []string{"reveal_id", "sacrifice_id"}) {
		return "", 0, false
	}
	cost := faceUpManaLabel(m.Label)
	if cost == "" {
		return "", 0, false
	}
	return cost, sp.XValue, true
}

// faceUpWaitsForMain reports whether m is a turn-face-up paid in mana that
// waits for the bot's main phase (Config.FaceUpWaitsForMain).
func (p *Policy) faceUpWaitsForMain(st *state, m legal.Move) bool {
	if !p.cfg.FaceUpWaitsForMain || !p.beforeMain(st) {
		return false
	}
	cost, x, ok := faceUpManaCost(m)
	return ok && manaValue(cost, x) > 0
}

// leftoverFaceUp reports whether m is a turn-face-up paid in mana at the
// end step before the bot's turn, from mana that needs no Treasure
// (Config.LeftoverFaceUp).
func (p *Policy) leftoverFaceUp(st *state, m legal.Move) bool {
	if !p.cfg.LeftoverFaceUp || !st.beforeMyUntap {
		return false
	}
	cost, x, ok := faceUpManaCost(m)
	if !ok {
		return false
	}
	// manaSpentBy reads the move's cost, which a special action leaves
	// empty: the flip's mana value, its X paid, stands in for it.
	priced := m
	priced.Cost = &legal.MoveCost{Mana: "{" + strconv.Itoa(manaValue(cost, x)) + "}"}
	return !p.leftoverCracksTreasure(st, priced)
}
