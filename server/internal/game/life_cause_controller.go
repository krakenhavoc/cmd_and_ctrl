package game

import "github.com/google/uuid"

// life_cause_controller.go — who controls the spell or ability that causes a
// life change (S82 gap batch d074: Rain of Gore, "if a spell or ability would
// cause its controller to gain life").
//
// A life event names the card it came from (ReplacementEvent.Source), not the
// player who controlled the spell or ability, and the two differ whenever a
// player resolves an ability whose source someone else controls. The item
// that is resolving knows its controller, so an event whose source is the
// resolving item's source takes that controller; any other source (the lifelink
// credit of a creature dealing damage) takes the controller of its card as it
// is now.

// LifeCauseControllerForEffect is the controller of the spell or ability that
// causes a life event from `source`: the resolving item's controller when
// `source` is that item's source (CR 608.2), else the current controller of
// the source card. It is the zero ID for no source or one that is in no zone.
//
// Caller must hold g.mu (a read lock is enough).
func (g *Game) LifeCauseControllerForEffect(source uuid.UUID) uuid.UUID {
	if source == uuid.Nil {
		return uuid.Nil
	}
	if r := g.resolving; r != nil && r.item != nil && r.item.SourceCardID == source {
		return r.item.Controller
	}
	if z, pos := g.locateCardLocked(source); z != nil && pos >= 0 && pos < len(z.Cards) {
		return z.Cards[pos].Controller
	}
	return uuid.Nil
}
