package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ethereal Escort — Creature — Spirit {2}{W}, 3/3 (Alchemy: Innistrad:
// Midnight Hunt, S82 GAP7 f125, #6479):
//
//	"Lifelink
//	 Whenever this creature enters or attacks, choose a card in your hand. It
//	 perpetually gains lifelink."
//
// One ability, two triggers (it entering, it attacking). The choice is any
// card in the controller's hand (the card need not be a creature), made as the
// ability resolves; an empty hand asks nothing. The keyword goes on the card
// itself and follows it through every zone (S7-04, Card.PerpetualKeywords).
//
// No simplification.
func init() {
	const label = "Ethereal Escort — choose a card in your hand; it perpetually gains lifelink"
	effects.Register(effects.Spec{
		OracleID:        "6d17016c-9d66-49c9-aa00-915cd61fd530",
		Name:            "Ethereal Escort",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"lifelink"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOrAttacks(label, effects.Gap7ChooseInHand("choose-cards/gap7-f125-ethereal-escort-lifelink", label,
				func(game.Card) bool { return true },
				func(g *game.Game, id uuid.UUID) error { return g.GainKeywordPerpetuallyForEffect(id, "lifelink") })),
		},
	})
}
