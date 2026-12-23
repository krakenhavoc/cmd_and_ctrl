package game

import "github.com/google/uuid"

// turned_up_targets.go: what a creature's "when this is turned face up"
// trigger could target now, for the face-down cast that keeps it (#7585).

// TurnedUpTargetsForEffect is the objects card's own turned-face-up
// triggers (CR 708.8) could target if they went on the stack now under
// controller, each once, in the order the target walk finds them. Nil for
// a card with no such trigger, for a trigger with no target, and for one
// with nothing to target. It reads each trigger's fixed statement only: a
// statement built from the event (TargetsFrom) or a mode is not known
// until the trigger goes on the stack. Caller must hold g.mu.
func (g *Game) TurnedUpTargetsForEffect(controller uuid.UUID, card *Card) []uuid.UUID {
	if card == nil {
		return nil
	}
	var out []uuid.UUID
	seen := map[uuid.UUID]bool{}
	for _, t := range triggersOf(card) {
		if t.Targets == nil || !watchesTurnedFaceUp(t) {
			continue
		}
		src := TargetSource{Controller: controller, Object: card}
		for _, id := range g.legalTargetsLocked(src, t.Targets).Cards {
			if !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	return out
}

func watchesTurnedFaceUp(t TriggeredAbility) bool {
	for _, k := range t.Watches {
		if k == EventTurnedFaceUp {
			return true
		}
	}
	return false
}
