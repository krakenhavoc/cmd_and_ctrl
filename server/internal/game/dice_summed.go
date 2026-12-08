package game

import "github.com/google/uuid"

// dice_summed.go — "the next time you would roll a six-sided die, instead
// roll two six-sided dice and use the total of those results" (The Big
// Idea, #6479 S9-03; CR 614.1a, 706.2).
//
// The replacement is a one-use ScopedEffect record (ModRollTwoSummedNext)
// on the dice roll's window, as Squid Fire Knight's shield is: it applies
// to the next roll by its player of one or more d6, turns one of those d6
// into two summed, and is spent. A second record waiting at the same time
// turns another d6 of the same roll into a pair (each replacement applies
// once to the event, CR 614.5); a roll with no single d6 left waits for
// the next. The record has no "this turn": it lasts until it is used (CR
// 611.2a).
//
// The pair is one die of the roll as far as everything else is concerned:
// it is announced as one EventRollDie whose result is the total, so
// "whenever you roll a 6" sees a total of 6, a "choose one of those rolls to
// ignore" offers the total, and the card's tail is told the total. The
// planar die has no numerical result (CR 706.7, 901.9d), so it has no total
// and is left alone. A reroll in the modify window (CR 706.2b) of such a die
// repeats what was rolled instead: two dice, and their total
// (diceRollPause.Pairs, rerollDiceLocked).

// ModRollTwoSummedNext is "the next time <Player> would roll a six-sided
// die, instead roll two six-sided dice and use the total of those
// results". One-use: the record is dropped as it applies. An on-disk
// identity: never renamed, never reused.
const ModRollTwoSummedNext ModKind = "rollTwoSummedNext"

// rollTwoSummedAppliesLocked is its AppliesTo: a roll of d6 by the named
// player, not of the planar die, with a d6 not yet summed.
func rollTwoSummedAppliesLocked(m Mod, ev *ReplacementEvent) bool {
	return ev.Kind == RepEventRollDice && ev.RollSides == 6 && !ev.RollPlanar && ev.RollCount > ev.rollSummed &&
		m.Player != uuid.Nil && ev.RollPlayer == m.Player
}

// applyRollTwoSummedLocked is its Replace: one more of the roll's d6 is a
// pair, and the record is spent.
//
// Caller must hold g.mu (write).
func (g *Game) applyRollTwoSummedLocked(e ScopedEffect, ev *ReplacementEvent) {
	ev.rollSummed++
	seq := e.Seq
	g.dropScopedEffectsLocked(func(_ int, x ScopedEffect) bool { return x.Seq == seq })
}

// RollTwoSummedNextTimeForEffect registers The Big Idea's replacement for
// `player`: the next time they would roll a six-sided die, they roll two and
// use the total. Reports whether a record was written.
//
// Caller must hold g.mu (write).
func (g *Game) RollTwoSummedNextTimeForEffect(source, player uuid.UUID, label string) bool {
	if player == uuid.Nil {
		return false
	}
	return g.RegisterScopedRuleEffectForEffect(source, ScopeGame, player,
		[]Mod{{Kind: ModRollTwoSummedNext, Player: player}}, IndefiniteDuration(), label)
}

// dropDie removes die i of the rolls, and its pair mark.
func (p *diceRollPause) dropDie(i int) {
	if i < 0 || i >= len(p.Rolls) {
		return
	}
	rolls := make([]int, 0, len(p.Rolls)-1)
	rolls = append(rolls, p.Rolls[:i]...)
	p.Rolls = append(rolls, p.Rolls[i+1:]...)
	if i < len(p.Pairs) {
		pairs := make([]bool, 0, len(p.Pairs)-1)
		pairs = append(pairs, p.Pairs[:i]...)
		p.Pairs = append(pairs, p.Pairs[i+1:]...)
	}
}
