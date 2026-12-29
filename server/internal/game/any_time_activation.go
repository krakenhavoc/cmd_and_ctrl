package game

import (
	"errors"

	"github.com/google/uuid"
)

// any_time_activation.go — an activated ability that needs no priority
// (S82 GAP12, #6479): ActivatedAbility.AnyTime.
//
//	_____            "{1}: This card's name becomes the card name of
//	                  your choice. Activate anywhere, anytime."
//	Stroopwafel Cafe  the top card's Food ability, "any time you could
//	                  activate a mana ability" (owner answer Q34).
//
// CR 117.1b lets a player activate an ability only while holding
// priority, and CR 602.2 has the ability's controller activate it then.
// "Anytime" is the card's own exception, and Q34 gives the Food ability the
// window CR 605.3a gives a mana ability (whenever a player has priority, or
// is asked for a mana payment, even mid-resolution), which in this engine
// is any time the game is active: activate_mana_ability takes no priority
// gate. So the one exception is the priority gate: an AnyTime row may be
// activated by a player who does not hold priority, while the game is
// active. It is otherwise the ordinary catalog activation
// (activateCatalogAbilityLocked), so the zone (CR 113.6), the owner (CR
// 108.4), the costs, the targets and split second (CR 702.61a) are its.
//
// After it, CR 117.3c: a player who activates an ability receives
// priority. When another seat held priority it moves to the activator,
// and the round of passes begins again (grantPriorityLocked), so nothing
// resolves on passes made before the ability existed. While nobody holds
// priority (the untap and cleanup steps, a block declaration, a
// resolution waiting on an answer) the ability simply waits on the stack
// for the next time priority is granted, as a trigger put there then does.

// ErrNotAnyTime refuses an activation without priority of a row that is
// not "activate anytime".
var ErrNotAnyTime = errors.New("game: this ability can be activated only while you hold priority")

// AnyTimeRowForEffect reports whether row `index` (or the row `ref` names)
// of `cardID` is an AnyTime row: the question the action layer asks before
// it lets an activation past the priority gate. Takes the read lock.
func (g *Game) AnyTimeRowForEffect(cardID uuid.UUID, index int, ref string) bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.anyTimeRowLocked(cardID, index, ref)
}

// anyTimeRowLocked is AnyTimeRowForEffect under the caller's lock.
func (g *Game) anyTimeRowLocked(cardID uuid.UUID, index int, ref string) bool {
	source, _ := g.findCardAndZoneLocked(cardID)
	if source == nil {
		return false
	}
	rows, origins := activatedAbilityRows(source, true)
	if staleAbilityRef(ref, index, len(rows), origins) || index < 0 || index >= len(rows) {
		return false
	}
	return rows[index].AnyTime
}

// ActivateAnyTime activates an AnyTime row for a player who need not hold
// priority (the action layer sends every AnyTime row here, held priority or
// not), reveals the card when it was in a hand or a library (CR 602.2a),
// then hands that player priority (CR 117.3c) when another seat
// held it. Refused with ErrNotAnyTime, nothing paid, for any other row.
// Caller must NOT hold g.mu.
func (g *Game) ActivateAnyTime(playerID, cardID uuid.UUID, index int, params ActivateAbilityParams) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateActive {
		return ErrGameNotActive
	}
	g.RecomputeLayersIfStaleLocked()
	if !g.anyTimeRowLocked(cardID, index, params.Ref) {
		return ErrNotAnyTime
	}
	// #9885: an AnyTime row needs no priority, but it still uses the
	// stack, and the waiting triggers go on it first (CR 117.5).
	if err := g.refuseWhileTriggersWaitLocked(); err != nil {
		return err
	}
	_, from := g.findCardAndZoneLocked(cardID)
	if err := g.activateCatalogAbilityLocked(playerID, cardID, index, params); err != nil {
		return err
	}
	// CR 602.2a: an ability activated from a hidden zone reveals the card
	// that has it. A card a cost has moved since is wherever it went now.
	if from == ZoneLibrary || from == ZoneHand {
		if _, now := g.findCardAndZoneLocked(cardID); now == from {
			g.RevealForEffect(RevealSpec{Player: playerID, Source: cardID, Cards: []uuid.UUID{cardID}, Reason: "activated from a hidden zone"})
		}
	}
	g.priorityToAnyTimeActivatorLocked(playerID)
	return nil
}

// priorityToAnyTimeActivatorLocked moves priority to `player` when another
// seat holds it and no resolution is open. Caller must hold g.mu (write).
func (g *Game) priorityToAnyTimeActivatorLocked(player uuid.UUID) {
	ph := g.Turn.PriorityHolder
	if ph < 0 || ph >= len(g.Seats) || g.resolutionOpen {
		return
	}
	if g.Seats[ph] != nil && g.Seats[ph].ID == player {
		return
	}
	for i, p := range g.Seats {
		if p != nil && p.ID == player && !p.Eliminated {
			g.grantPriorityLocked(i)
			return
		}
	}
}
