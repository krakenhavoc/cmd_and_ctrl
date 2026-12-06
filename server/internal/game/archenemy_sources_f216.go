package game

// archenemy_sources_f216.go — the engine read the Archenemy scheme cards
// of GAP7 batch f216 need (ADR 0231, #6479): a face-up scheme's "You may
// play an additional land on each of your turns" (My Tendrils Run Deep).
// A face-up scheme's static abilities affect the game from the command
// zone (CR 314.4) and its controller is its owner (CR 314.5), so the
// catalog's AdditionalLandPlays counts for that player like a
// permanent's. Plain data and a plain walk; no route from Game to a func.

// schemeLandPlaysLocked is how many extra land plays p's face-up schemes
// give p.
//
// Caller must hold g.mu.
func (g *Game) schemeLandPlaysLocked(p *Player) int {
	if CatalogAdditionalLandPlays == nil {
		return 0
	}
	n := 0
	for _, c := range g.faceUpSchemeSourcesLocked(p) {
		if key := catalogKeyOf(c); key != "" {
			n += CatalogAdditionalLandPlays(key)
		}
	}
	return n
}
