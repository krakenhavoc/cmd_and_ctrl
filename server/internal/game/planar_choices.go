package game

import (
	"maps"

	"github.com/google/uuid"
)

// planar_choices.go is a face-up planar card's per-player memory of a
// choice (S82 #5473): Two Streams Facility's
//
//	"Whenever you planeswalk to Two Streams Facility and at the beginning
//	 of the first upkeep of the game, each player chooses green anchor or
//	 red waterfall.
//	 Each player who last chose green anchor may play an additional land
//	 during each of their turns.
//	 Creatures controlled by players who last chose red waterfall get
//	 +2/+0 and have haste.
//	 Whenever chaos ensues, each player who last chose green anchor
//	 chooses red waterfall, and vice versa."
//
// The record is Card.PlanarChoices on the face-up card: plain data, one
// word per player, written as each player answers and read by the
// card's statics (a layer predicate, ConditionalLandPlays.PlanarChoice).
// It outlives the choosing, and it ends with the object: a planar card
// turned face down is a new object (CR 901.7a), so planeswalking away
// clears it and a later planeswalk back starts with nobody having chosen.

// SetPlanarChoiceForEffect records that `player` last chose `choice` for
// the face-up planar card `plane`, replacing any earlier choice. False,
// and nothing written, when the card is not face up.
//
// Caller must hold g.mu (write).
func (g *Game) SetPlanarChoiceForEffect(plane, player uuid.UUID, choice string) bool {
	c, ok := g.planarFaceUpByIDLocked(plane)
	if !ok || player == uuid.Nil {
		return false
	}
	if c.PlanarChoices == nil {
		c.PlanarChoices = map[string]string{}
	}
	c.PlanarChoices[player.String()] = choice
	g.layerVersion.Add(1)
	return true
}

// PlanarChoiceOf is what `player` last chose for this planar card, or ""
// when they have not chosen since it was turned face up.
func PlanarChoiceOf(c *Card, player uuid.UUID) string {
	if c == nil || c.PlanarChoices == nil {
		return ""
	}
	return c.PlanarChoices[player.String()]
}

// PlanarChoiceForEffect is PlanarChoiceOf for the face-up planar card
// `plane`, or "" when it is not face up.
//
// Caller must hold g.mu.
func (g *Game) PlanarChoiceForEffect(plane, player uuid.UUID) string {
	c, ok := g.planarFaceUpByIDLocked(plane)
	if !ok {
		return ""
	}
	return PlanarChoiceOf(c, player)
}

// planarFaceUpByIDLocked is the face-up planar card with this instance
// ID, or ok false. Caller must hold g.mu.
func (g *Game) planarFaceUpByIDLocked(id uuid.UUID) (*Card, bool) {
	if g.PlanarFaceUp == nil || id == uuid.Nil {
		return nil, false
	}
	for i := range g.PlanarFaceUp.Cards {
		if g.PlanarFaceUp.Cards[i].InstanceID == id {
			return &g.PlanarFaceUp.Cards[i], true
		}
	}
	return nil, false
}

// copyPlanarChoices is a deep copy for clone and the snapshot.
func copyPlanarChoices(m map[string]string) map[string]string {
	if len(m) == 0 {
		return nil
	}
	return maps.Clone(m)
}
