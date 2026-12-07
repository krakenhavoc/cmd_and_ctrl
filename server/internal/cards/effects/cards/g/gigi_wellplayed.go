package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gigi Wellplayed — Legendary Creature — Human Performer {4}{Z}, 3/4
// (Unknown Event playtest, S82 gap8 g034, seam S8-19, #6479):
//
//	"({Z} is rainbow mana, one mana from any source that could add two or
//	 more colors of mana. This card is all colors.)
//	 At the beginning of combat on your turn, flip a coin until you lose a
//	 flip.
//	 Whenever a player wins a coin flip, create a Treasure token."
//
// The {Z} in its cost is S8-19's rainbow mana. "This card is all colors"
// is the card's colour, which the deck importer reads from Scryfall (all
// five). The flips and the Treasure trigger are Zndrsplt's shapes
// (BbdFlipUntilYouLose, BbdAPlayerWonACoinFlip): any player's won flip, and
// only the flipper can win one (CR 705.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f572db2d-f429-4a62-b8fb-ba9ca07ffd8d",
		Name:         "Gigi Wellplayed",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtBeginningOfYourCombat("Gigi Wellplayed — flip a coin until you lose a flip",
				effects.BbdFlipUntilYouLose("Gigi Wellplayed — call the coin flip (flip until you lose)")),
			effects.On(game.EventFlipCoin, effects.BbdAPlayerWonACoinFlip, "Gigi Wellplayed — create a Treasure token",
				effects.Do(effects.CreateToken{Template: effects.TreasureToken(), N: 1})),
		},
	})
}
