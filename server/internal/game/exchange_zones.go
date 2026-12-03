package game

import "github.com/google/uuid"

// exchange_zones.go — "exchange cards in your hands, cards in your libraries,
// and cards in your graveyards" with a player (Mirror Mirror, Everythingamajig,
// gap7 f047/f048 #6479; CR 701.12, 400.3).
//
// The two players' zones swap contents: each card moves to the same zone of the
// other player, keeping its owner (CR 108.3) and its place in the order. A card
// in a hand is known to its holder only; a library's cards are known to nobody
// and a graveyard's to everyone, as they were. An exchange between a player and
// themself, or with a player who has left, does nothing.

// ExchangeHandsLibrariesAndGraveyardsForEffect swaps `a`'s and `b`'s hands,
// libraries and graveyards. It reports whether anything was exchanged.
//
// Caller must hold g.mu in write mode (resolution frame).
func (g *Game) ExchangeHandsLibrariesAndGraveyardsForEffect(a, b uuid.UUID) bool {
	if a == b {
		return false
	}
	pa, pb := g.playerByIDLocked(a), g.playerByIDLocked(b)
	if pa == nil || pb == nil || pa.Eliminated || pb.Eliminated {
		return false
	}
	swap := func(x, y *Zone) {
		if x == nil || y == nil {
			return
		}
		x.Cards, y.Cards = y.Cards, x.Cards
	}
	swap(pa.Hand, pb.Hand)
	swap(pa.Library, pb.Library)
	swap(pa.Graveyard, pb.Graveyard)
	for _, p := range []*Player{pa, pb} {
		if p.Hand == nil {
			continue
		}
		for i := range p.Hand.Cards {
			p.Hand.Cards[i].KnownBy = map[uuid.UUID]bool{p.ID: true}
		}
		if p.Library != nil {
			for i := range p.Library.Cards {
				p.Library.Cards[i].KnownBy = nil
			}
		}
	}
	g.layerVersion.Add(1)
	return true
}
