package legal

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// own_combat_value.go is #7816 (the owner's decision of 2026-12-24): in the
// seat's own combat, with nothing on the stack, a value instant (Brainstorm,
// Thrill of Possibility, Sphinx's Revelation) answers nothing. The seat's
// postcombat main phase is still to come and the cast is as good there. An
// opponent's combat and end step keep #2877's class.

// ownCombatIdle reports whether a value cast can wait for a main phase of
// this turn: it is the seat's own turn (whoever makes its decisions, CR
// 723.1), a combat step, the stack is empty, a main phase is still ahead
// (Fatespinner can skip it), and the seat has no floating mana it would lose
// first (CR 106.4: firebending's lasts until end of combat).
func ownCombatIdle(g *game.Game, seat uuid.UUID) bool {
	if !isActiveSeat(g, seat) || game.PhaseOf(g.Turn.Step) != game.PhaseCombat || len(stackEntries(g)) > 0 {
		return false
	}
	p := playerByID(g, seat)
	return p != nil && len(p.ManaPool) == 0 && g.MainPhaseAheadThisTurnForEffect()
}

// ownCombatValueVerdict is v, or false for a value-only cast (castValueOnly)
// with no verdict of its own where it can wait (ownCombatIdle). It keeps v
// where the fight could matter to the cast:
//
//   - it targets a permanent: Hunter's Insight, Ophidian Eye and Done
//     declare `value`, and are played before blocks or before damage;
//   - what it gives counts creatures a fight can remove (combatCounts):
//     Keep Watch's attackers, Folk Medicine's creatures.
func (w *answerWindow) ownCombatValueVerdict(g *game.Game, valueOnly, combatCounts bool, targets []game.TargetRef, v *bool) *bool {
	if v != nil || !w.ownCombatIdle || !valueOnly || combatCounts {
		return v
	}
	for _, t := range targets {
		if t.Kind == game.TargetCard && battlefieldCardByID(g, t.ID) != nil {
			return v
		}
	}
	no := false
	return &no
}

// castCombatCounts reports whether any part of a cast announcement (the
// card, a chosen mode, the alternative cost) declares CountsFightCreatures.
func castCombatCounts(own game.Purpose, modeSpec *game.ModeSpec, modes []int, offer *game.AlternativeCost) bool {
	if own.CountsFightCreatures || (offer != nil && offer.Purpose.CountsFightCreatures) {
		return true
	}
	if modeSpec == nil {
		return false
	}
	for _, i := range modes {
		if i >= 0 && i < len(modeSpec.Options) && modeSpec.Options[i].Purpose.CountsFightCreatures {
			return true
		}
	}
	return false
}
