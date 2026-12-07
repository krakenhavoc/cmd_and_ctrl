package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Form of the Stax Player — {5}{W} Enchantment (Unknown Event, GAP8 batch
// g010, #6479):
//
//	"At the beginning of your upkeep, create a random token that's a copy of
//	 one of the following: Aven Mindcensor, Drannith Magistrate, Ghostly
//	 Prison, Hushbringer, Smokestack, or Thalia, Guardian of Thraben.
//	 When Form of the Stax Player leaves the battlefield, sacrifice each
//	 token created with it."
//
// The card is drawn from the keyed pick stream over the six catalog entries
// and the token copies its catalog template (CR 707.2, seam S8-03). Each
// token is linked to the Form OBJECT that made it (Card.CreatedWith, CR
// 607.1d, Tetravus's link), so the leaves trigger sacrifices exactly those,
// and only the ones its controller still controls (CR 701.21a). No
// simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "91f17e03-e68e-4376-ba1c-cfc04785416f",
		Name:         "Form of the Stax Player",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Form of the Stax Player — create a random token that's a copy of one of six stax cards",
				func(g *game.Game, item *game.StackItem) error {
					return effects.CreateLinkedTokenCopyOfRandomOneOf(effects.NewContext(g, item), []string{
						"d9517c5d-66d0-4178-96fb-a8c04f311ad8", // Aven Mindcensor
						"aadd10d0-6dd0-4bdc-8d93-ff08e29a5863", // Drannith Magistrate
						"e828b189-0e8f-43b8-b909-4c23e742e028", // Ghostly Prison
						"3d21f710-6bbc-41ae-a8e5-02debe3e02bd", // Hushbringer
						"fda61506-ed79-47fd-badd-639185297913", // Smokestack
						"9b7f1d05-707c-4ed3-9f0e-8ced1232c2ee", // Thalia, Guardian of Thraben
					})
				}),
			effects.WhenThisLeaves("Form of the Stax Player — sacrifice each token created with it", effects.SacrificeTokensCreatedWithSource),
		},
	})
}
