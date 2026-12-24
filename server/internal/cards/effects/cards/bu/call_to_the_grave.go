package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Call to the Grave — Enchantment {4}{B} (Magic 2012, S82 OLD gap batch c018,
// #5573):
//
//	"At the beginning of each player's upkeep, that player sacrifices a
//	 non-Zombie creature of their choice.
//	 At the beginning of the end step, if no creatures are on the battlefield,
//	 sacrifice this enchantment."
//
// Ruthless Winnower's upkeep edict over non-Zombies, and Withering Wisps's
// end-step sacrifice. The first fires on every player's upkeep and that player
// chooses (a creature that can't be sacrificed is not offered; with none,
// nothing happens). The second is an intervening "if" (CR 603.4): it triggers
// only while no creature is on the battlefield, and does nothing if one has
// appeared as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "db5a4c25-5ae5-4a04-be79-bdee39b9152c",
		Name:         "Call to the Grave",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Triggered: []game.TriggeredAbility{
			effects.TriggerEdictOf(game.EdictEventActor, effects.AtEachUpkeep("Call to the Grave — that player sacrifices a non-Zombie creature of their choice",
				effects.UpkeepThatPlayerSacrificesANonSubtype("Call to the Grave", "Zombie"))),
			effects.On(game.EventBeginEndStep, func(_ game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B23NoCreaturesOnBattlefield(g)
			}, "Call to the Grave — no creatures: sacrifice it", effects.B23SacrificeSelfWhenNoCreatures),
		},
	})
}
