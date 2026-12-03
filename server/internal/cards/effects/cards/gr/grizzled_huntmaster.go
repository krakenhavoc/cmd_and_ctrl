package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Grizzled Huntmaster — Creature — Human Warrior {1}{G}{G}, 4/3 (Alchemy:
// Innistrad; S82 GAP7 batch f185, #6479):
//
//	"When Grizzled Huntmaster enters the battlefield, you may exile a
//	 creature card from your hand. If you do, search your hand and library
//	 for any number of cards with the same name, exile them, then shuffle.
//	 Choose a creature card you own from outside the game. Conjure a
//	 duplicate of that card into your hand for each card exiled from your
//	 hand this way."
//
// The first exile is a pick from your own hand (ChooseFromRevealedHand
// on your hand, optional, exiling). "If you do" is that card having
// reached exile. The search is the extraction search over your hand and
// library (SearchLibrary with AlsoHand, any number, by the exiled card's
// name), then shuffle; your hand is recorded as the search begins, so
// "each card exiled from your hand this way" is the first card plus the
// found cards that were in it. The outside-the-game pick is ADR 0198's
// (a sideboard when the deck seated one, the card database otherwise),
// mandatory and limited to creature cards. Each duplicate (S7-13) is
// that card's printed card; the chosen card itself stays outside the
// game. Declining the first exile ends the ability: no card was exiled
// from your hand, so there is nothing to conjure and no choice is asked.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d50cf74b-d72a-4b15-b759-a5b375c04860",
		Name:         "Grizzled Huntmaster",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Grizzled Huntmaster — you may exile a creature card from your hand", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.ChooseFromRevealedHand{
					Player:   ctx.Controller(),
					Filter:   effects.Creature(),
					Label:    "creature card to exile",
					Look:     true,
					Optional: true,
					Exile:    true,
					Then:     effects.GrizzledHuntmasterExiled,
				}.Apply(ctx)
			}),
		},
	})
}
