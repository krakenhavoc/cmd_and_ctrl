package game

import "github.com/google/uuid"

// manifest_exile.go — S82 GAP11 seam S11-10 (#6479): "exile … in a face-down
// pile, shuffle that pile, then manifest those cards" (The Good Time
// Sleuth). The cloak twin of CloakShuffledFromExileForEffect (Expose the
// Culprit, cloak_exile.go): the pile is put in a random order from the
// player's shuffle stream, then each card is manifested one at a time
// (CR 701.40e), entering face down under the player's control as a 2/2
// (CR 701.40a), so nobody but its controller (CR 708.5) can tell which
// manifested creature is which card. A card a replacement kept out stays in
// exile as it was (CR 701.40f).

// ManifestShuffledFromExileForEffect manifests the cards `ids`, all in
// exile, in a random order, under playerID's control, and returns the
// permanents that entered.
//
// Caller must hold g.mu.
func (g *Game) ManifestShuffledFromExileForEffect(playerID uuid.UUID, ids []uuid.UUID) ([]uuid.UUID, error) {
	pile := append([]uuid.UUID(nil), ids...)
	if len(pile) > 1 {
		r := g.randForLocked(rngStream{kind: rngStreamShuffle, player: playerID})
		r.Shuffle(len(pile), func(i, j int) { pile[i], pile[j] = pile[j], pile[i] })
	}
	var out []uuid.UUID
	for _, id := range pile {
		if z := g.findCardZoneLocked(id); z == nil || z.Kind != ZoneExile {
			continue
		}
		entered, err := g.putOntoBattlefieldFromZoneLocked([]uuid.UUID{id}, ZoneExile, ZoneEntryOptions{
			Controller: playerID,
			FaceDown:   FaceDownManifested,
		})
		if err != nil {
			return out, err
		}
		out = append(out, entered...)
	}
	return out, nil
}
