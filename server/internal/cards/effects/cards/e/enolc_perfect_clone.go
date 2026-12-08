package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Enolc, Perfect Clone — Legendary Creature — Shapeshifter, */* (Unknown
// Event playtest; S82 GAP10 batch j002, seam S10-01, #6479):
//
//	"If Enolc is one of two partner commanders, it's a copy of your other
//	 commander except it retains its name. (Including mana cost.)
//	 If Enolc isn't a commander, you may cast it as though it was a copy of
//	 any of your commanders.
//	 Partner (You can have two commanders if both have partner.)"
//
// The first sentence is the deck's: one of two partner commanders is known
// before the game, so the seated card is a copy of the other commander in
// every zone, its mana cost included, with Enolc's name (deck.seatPartnerCopy;
// the name is the exception, CR 707.9b). Partner is its printed keyword, read
// by the deck checker as every partner's is.
//
// The second is the card's own cast-as permission (game/cast_as_self.go): in
// the 99 it may be declared, wherever its owner may begin to cast it, as one
// of its owner's commanders (the closed name prompt over their names), and
// is then that commander on the stack and as the permanent it becomes, as
// every card cast as another is (cast_as.go). A commander Enolc has no such
// permission. Printed with no mana cost, a non-commander Enolc can be cast
// no other way.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d4b9e533-a46a-4d07-acf0-b018153e2d12",
		Name:         "Enolc, Perfect Clone",
		Completeness: effects.CompletenessFull,
		CastAs: []game.CastAsPermission{{
			Label: "Cast as a copy of one of your commanders",
			Text:  "If Enolc isn't a commander, you may cast it as though it was a copy of any of your commanders.",
			Who:   game.CastAsYou,
			To:    game.CastAsYourCommander,
			Self:  true,
		}},
	})
}
