package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// opponent_clauses_required.go — the REQUIRED sibling of
// opponent_clauses.go's "up to one" per-opponent clauses (#4128).

// ForNthOpponent binds a clause to the chooser's n-th opponent (1-based)
// after them in turn order, REQUIRED while that seat holds a live
// opponent (game.TargetSpec.OpponentSlot). The candidate gate is the
// engine's, not a closure, so the legal set, the announce check and the
// CR 608.2b re-check all ask "does THAT player control it?".
func ForNthOpponent(n int, spec *game.TargetSpec) *game.TargetSpec {
	spec.OpponentSlot = n
	return spec
}

// ForNthPlayer is ForNthOpponent for a card that says "for each PLAYER"
// (Guff Rewrites History): the n-th seat after the chooser's, a teammate's
// included (#8732).
func ForNthPlayer(n int, spec *game.TargetSpec) *game.TargetSpec {
	spec.SlotEachPlayer = true
	return ForNthOpponent(n, spec)
}

// PerOpponentRequiredClauses is "for each opponent, <verb> target <noun>
// that player controls" (Blatant Thievery): one REQUIRED clause per
// possible opponent. A seat that is not at the table, or whose player
// has been eliminated, is not an opponent, so its clause is not required
// (see game/opponent_slot.go); a live opponent with nothing legal to
// target makes the spell uncastable (CR 601.2c).
func PerOpponentRequiredClauses(noun string, what ...CardPredicate) *game.TargetSpec {
	return perOpponentClausesOf(false, noun, what...)
}

// PerOpponentClausesWhereLegal is PerOpponentRequiredClauses for a TRIGGER
// whose ruling skips an opponent with nothing legal to target and requires
// a target from every other one (Sylvan Primordial, #9738;
// game.TargetSpec.SlotSkipsEmpty). Use it only where a ruling says so.
func PerOpponentClausesWhereLegal(noun string, what ...CardPredicate) *game.TargetSpec {
	return perOpponentClausesOf(true, noun, what...)
}

func perOpponentClausesOf(skipsEmpty bool, noun string, what ...CardPredicate) *game.TargetSpec {
	var out []*game.TargetSpec
	for n := 1; n <= game.MaxOpponents; n++ {
		clause := ForNthOpponent(n, TargetPermanent(
			"target "+noun+" controlled by the "+NthOpponentWords[n]+" opponent after you in turn order", what...))
		clause.SlotSkipsEmpty = skipsEmpty
		out = append(out, clause)
	}
	return Clauses(out[0], out[1:]...)
}
