package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// gunk_token_card.go — Gunk, the token card Gunk Slug and The Gunky Runner
// define in their reminder text (S82 seam S8-36, #6479, Q18 (a)):
//
//	"(Gunk is a colorless sorcery card with no mana cost that has cycling
//	 {4}.)"
//
// Every characteristic is given: the name Gunk, no colour, the card type
// sorcery, no mana cost (so it can't be cast by paying one, CR 118.6), and
// the one ability, cycling {4}. It has no other text, so a Gunk that is
// somehow cast does nothing.

// GunkName is the token card's name.
const GunkName = "Gunk"

// DefineGunk files Gunk as a token card defined by the card with oracle ID
// `definedBy`, once however many cards define it, and returns its name for
// CreateTokenCards.
func DefineGunk(definedBy string) string {
	RegisterSelfDefinedTokenCard(definedBy, TokenTemplate{
		Slug:      "gunk",
		Card:      game.Card{Name: GunkName, TypeLine: "Sorcery", Layout: "normal"},
		Activated: ActivatedShapes([]ActivatedAbility{Cycling("{4}")}),
		Text:      "Cycling {4} ({4}, Discard this card: Draw a card.)",
	})
	return GunkName
}
