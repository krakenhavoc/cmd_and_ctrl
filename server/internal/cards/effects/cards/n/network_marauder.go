package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Network Marauder — Artifact Creature — Robot Pirate {2}{U}, 1/2 (Alchemy:
// Edge of Eternities, S82 GAP7 f123, #6479):
//
//	"When this creature enters and whenever another artifact you control with
//	 mana value 3 or greater enters, all artifact creature cards and
//	 Spacecraft cards you own perpetually get +1/+1.
//	 Warp {1}{U}"
//
// One ability with two triggers: this creature entering, and another artifact
// you control with mana value 3 or greater entering (read as it entered, CR
// 603.10a). The change goes on every artifact creature card and every
// Spacecraft card the controller owns, wherever it is except the stack: hand,
// library, graveyard, exile and the battlefield (S7-04 changes are part of
// the card in every zone). Warp is the engine's keyword (CR 702.185).
//
// No simplification.
func init() {
	const label = "Network Marauder — all artifact creature cards and Spacecraft cards you own perpetually get +1/+1"
	body := func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		spacecraft := ctx.TextSubtype("Spacecraft")
		cards := effects.Gap7F123OwnedCards(g, ctx.Controller(), func(c game.Card) bool {
			return (c.IsArtifact() && c.IsCreature()) || c.HasSubtype(spacecraft)
		})
		return effects.Gap7F122PerpetuallyEach(ctx, cards, game.ModifyPTMod(1, 1))
	}
	effects.Register(effects.Spec{
		OracleID:         "3ad79bf0-f3dd-4433-b727-a3b285ea2412",
		Name:             "Network Marauder",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Warp("{1}{U}")},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, effects.Gap7F123MarauderEntered, label, body),
		},
	})
}
