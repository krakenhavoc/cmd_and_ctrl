package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// empty_cast.go is Config.RefuseUntargetedEmptyCast (#8414): a spell
// whose every target clause is "up to" and whose whole effect is on what
// they pick does nothing when it is cast with no target.
//
// Finale of Promise ("You may cast up to one target instant card and/or
// up to one target sorcery card from your graveyard each with mana value
// X or less ...") is offered as a bare "Cast Finale of Promise for X=N"
// beside its targeted casts, and with no instant or sorcery in the
// graveyard that bare cast is the only one. It declared no purpose, so it
// took the flat cast price, which climbs with X (+0.6 a point). In
// judged86's T2-07 (seed 8696205, round 5) the bot cast it for X=8, all
// ten of its mana, with only an enchantment in its graveyard, over Beast
// Within on a clamped Polygoyf (+8.05) and Garruk's Uprising. The card
// now declares EmptyWhen "without_targets" (#7613's seam, on the card),
// and with the switch on a cast of it that picks no target is priced at
// emptyReturnValue, below passing, as a float of the mana it spends is.
// A cast with a target keeps its price.
//
// card is the spell the cast announces (castCard): a split card's front
// half, or the face being cast with that face's own purpose
// (FaceCastReadsPurpose, CardFaceView.Purpose). So since #8713 a face
// declares it for itself: Find of Find // Finality, Dust of Grind //
// Dust, an adventure such as Beat a Path. A cast of Finality, which has
// no target, reads its own purpose, not Find's. A fused cast is both
// halves (CR 702.102a), so it is never refused here.

// untargetedEmptyCast reports whether casting card with cp picks no
// target where the card declares that it then does nothing.
func untargetedEmptyCast(cfg Config, card *protocol.CardView, cp castParams) bool {
	return cfg.RefuseUntargetedEmptyCast && card != nil && !card.Unimplemented && card.Purpose != nil &&
		card.Purpose.EmptyWhen == "without_targets" && len(cp.Targets) == 0 && !cp.Fuse
}
