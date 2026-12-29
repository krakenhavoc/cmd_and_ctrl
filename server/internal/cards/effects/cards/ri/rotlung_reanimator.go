package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rotlung Reanimator — Creature — Zombie Cleric {2}{B}, 2/2 (Onslaught, S82, #5610):
//
//	"Whenever this creature or another Cleric dies, create a 2/2 black
//	 Zombie creature token."
//
// Any Cleric, whoever controls it: the dead creature is read as it last
// existed on the battlefield (CR 603.10a), so a creature that was a Cleric
// only through an effect counts, and the Reanimator's own death triggers
// it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "de7f1725-833c-4784-94b1-7a33e36aec94",
		Name:         "Rotlung Reanimator",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.TriggerWithPurpose(effects.On(game.EventLTB, effects.ThisOrAnotherSubtypeDied("Cleric"),
				"Rotlung Reanimator — create a 2/2 black Zombie creature token",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("2/2 black Zombie"), N: 1})),
				game.Purpose{Tokens: 1, CreatureTokens: 1})),
		},
	})
}
