package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Crafter — Legendary Artifact Creature — Human {3}{R}, 3/4 (Unknown
// Event, S82 gap7 batch f073, #6479):
//
//	"Affinity for artifacts
//	 When The Crafter enters the battlefield, create two colorless scrap
//	 artifact tokens. (They have no abilities.)
//	 {T}, Sacrifice an artifact: Create an equipment token named Bling with
//	 "Equipped creature gets +1/+0" and "Equip {1}.""
//
// The Scrap is Farid's token. The sacrifice is a cost paid from any artifact
// the player controls, The Crafter itself included (it is an artifact).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d3c5b218-a00b-4530-a88c-60a2aa83137b",
		Name:         "The Crafter",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		SelfCostModifiers: []game.CostModifier{
			effects.AffinityFor("Affinity for artifacts", effects.Artifact()),
		},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("The Crafter — create two Scrap tokens",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("Scrap artifact"), N: 2})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Sacrifice an artifact: Create an Equipment token named Bling.",
			Purpose: game.Purpose{Tokens: 1, Answers: game.AnswerSacOutlet},
			Cost: effects.Plus(effects.TapCost(),
				effects.SacrificeN(1, "an artifact", effects.Artifact())),
			Effect: effects.Do(effects.CreateToken{Template: effects.BlingEquipmentToken(), N: 1}),
		}},
	})
}
