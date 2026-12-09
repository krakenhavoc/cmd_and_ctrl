package game

import "github.com/google/uuid"

// exiled_turn_face_down.go — S82 GAP11 seam S11-10 (#6479): cards already in
// exile turned face down afterwards. Memory Test: "target opponent exiles
// cards from the bottom of their library until they exile five nonland
// cards, then turns those nonland cards face down", and its visit's "then
// look at them" (LookAtFaceDownExileForEffect).
//
// The cards land FaceDownPermitted, the face-down exile whose knowers are
// only the players an effect lets look (CR 406.3a: a face-down card in exile
// is one nobody may look at unless an instruction allows it), which is the
// kind Hostile Negotiations' unseen piles take for the same reason. The
// owner's link to the source (Card.ExiledWith, CR 607.2a) is untouched, so
// "the exiled face-down cards" are read back through ExiledWithForEffect.
// No func reachable from Game.

// TurnExiledFaceDownForEffect turns each card of `ids` that is face up in
// exile face down, so no player may look at it, and returns the ids it
// turned. A card not in exile, or already face down, is left alone.
//
// Caller must hold g.mu (write).
func (g *Game) TurnExiledFaceDownForEffect(ids []uuid.UUID) []uuid.UUID {
	if g.Exile == nil {
		return nil
	}
	var turned []uuid.UUID
	for _, id := range ids {
		for i := range g.Exile.Cards {
			c := &g.Exile.Cards[i]
			if c.InstanceID != id {
				continue
			}
			if !c.FaceDown {
				g.applyFaceDownLandingLocked(g.Exile, id, FaceDownPermitted, nil)
				g.Exile.Cards[i].effective = nil
				turned = append(turned, id)
			}
			break
		}
	}
	return turned
}
