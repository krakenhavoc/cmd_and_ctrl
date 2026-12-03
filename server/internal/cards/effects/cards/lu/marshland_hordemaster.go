package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Marshland Hordemaster — Creature — Lizard Warlock {B}{R}, 2/2 (Alchemy:
// Bloomburrow, S82 GAP7 f117, #6479):
//
//	"Whenever this creature or another Lizard you control enters, this
//	 creature perpetually gains battle cry.
//	 Whenever this creature or another Lizard you control dies, target
//	 opponent loses 1 life and you gain 1 life."
//
// Each entering Lizard (itself included) adds one more perpetual grant of
// battle cry, a bundle this card registers (ADR 0093, S7-04): every
// instance of battle cry triggers on its own (CR 702.91b), so two grants
// give each other attacker +2/+0. The death trigger reads the dying
// Lizard's last-known controller (CR 603.10a) and targets an opponent.
//
// No simplification.
const marshlandHordemasterBattleCry = "marshland-hordemaster/battle-cry"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "dcd91d2b-8cf2-411b-8fa1-e199590c8838",
		Name:         "Marshland Hordemaster",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       marshlandHordemasterBattleCry,
			Triggered: []game.TriggeredAbility{effects.BattleCry("Marshland Hordemaster")},
			Text:      "Battle cry",
		}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, effects.Gap7F117LizardEntered,
				"Marshland Hordemaster — this creature perpetually gains battle cry",
				effects.Do(effects.PerpetuallyModifySelf{Mods: []game.Mod{game.GrantAbilitiesMod(marshlandHordemasterBattleCry)}})),
			effects.Targeting(effects.On(game.EventLTB, effects.Gap7F117LizardDied,
				"Marshland Hordemaster — target opponent loses 1 life and you gain 1 life",
				effects.TargetOpponentLosesOneYouGainOne), effects.TargetPlayer("target opponent", effects.Opponent())),
		},
	})
}
