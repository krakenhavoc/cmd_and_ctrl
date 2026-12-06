package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Keeper of the Yellow Hat — Legendary Creature — Human Wizard {W}{U}, 1/1 (Unknown Event,
// S82 gap7 batch f263, #6479):
//
//	"You can't cast The Keeper of the Yellow Hat during your first seven turns of the game.
//	 (Keep track if you're playing with this!)
//	 When The Keeper of the Yellow Hat enters, create a legendary artifact equipment token named
//	 Yellow Hat with equip {2} and 'Equipped creature gets +4/+4 and gains lifelink.'"
//
// The plan filed it under "a player's clothing" for the word "Hat"; the card asks nothing of the
// player's body. The cast ban is Serra Avenger's: read off the caster's own count of turns begun
// (an extra turn counts), so a cast on another player's turn is untouched. The engine keeps the
// count, so the reminder to keep track is moot.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "94df7ab5-bc30-4825-b4bc-ea757cdc08f7",
		Name:         "The Keeper of the Yellow Hat",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		CastCondition: func(g *game.Game, controller uuid.UUID, _ game.Card) bool {
			return !effects.IsWithinYourFirstTurns(g, controller, 7)
		},
		CastConditionLabel: "You can't cast The Keeper of the Yellow Hat during your first seven turns of the game.",
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("The Keeper of the Yellow Hat — create a legendary Yellow Hat Equipment token",
				effects.Do(effects.CreateToken{Template: effects.YellowHatEquipmentToken(), N: 1})),
		},
	})
}
