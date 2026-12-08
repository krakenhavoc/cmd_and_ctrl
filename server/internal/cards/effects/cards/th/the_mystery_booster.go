package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Mystery Booster (Unknown Event playtest card; S82 GAP9 h014, seam
// S9-07):
//
//	Rulebreaker companion — A deck with this commander or companion can
//	have ONLY cards from any Mystery Booster set and playtest cards of any
//	color identity, as well as any basic land cards.
//	Whenever The Mystery Booster attacks, look at the top fifteen cards of
//	your library. You may cast a Mystery Booster or playtest spell from
//	among them without paying its mana cost. Put the rest on the bottom in
//	a random order.
//
// The deck rule, as a commander and as a companion's condition, is the
// deck checker's (deck/deck_by_printing.go), judged on the printing each
// row names. The attack trigger is Velomachus Lorehold's look-and-cast over
// fifteen cards; "a Mystery Booster or playtest spell" is the printing of
// the card cast (PermissionFilter.MysteryBoosterOrPlaytestOnly: a Mystery
// Booster set, or Scryfall's playtest promo type).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a5cd0907-4889-4fe3-b86d-c0d2df4d7674",
		Name:         "The Mystery Booster",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("The Mystery Booster — look at the top fifteen cards, you may cast a Mystery Booster or playtest spell from among them free, the rest on the bottom in a random order",
				func(g *game.Game, item *game.StackItem) error {
					return effects.LookAtTopAndOfferFreeCast(g, item.Controller, item.SourceCardID, theMysteryBoosterCast, 15,
						effects.FreeCastSpell{Filter: game.PermissionFilter{MysteryBoosterOrPlaytestOnly: true}})
				}),
		},
	})
}

// theMysteryBoosterCast is the look-and-cast pick's keyed continuation. An
// on-disk key: never renamed, never reused.
var theMysteryBoosterCast = effects.RegisterFreeLibraryCastOffer("choose-cards/the-mystery-booster-cast", "The Mystery Booster")
