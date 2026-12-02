package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Chlorophant — Creature — Elemental {G}{G}{G}, 1/1 (Odyssey, S82 gap batch d012,
// #5613):
//
//	"At the beginning of your upkeep, you may put a +1/+1 counter on this
//	 creature.
//	 Threshold — As long as there are seven or more cards in your graveyard, this
//	 creature has \"At the beginning of your upkeep, you may put another +1/+1
//	 counter on this creature.\""
//
// At threshold it has two upkeep triggers, each its own optional counter. The
// second is a layer 6 grant on itself, read live; it is gone again below
// threshold.
//
// No simplification.
func init() {
	const key = "chlorophant/threshold-upkeep"
	const text = "At the beginning of your upkeep, you may put another +1/+1 counter on this creature."
	effects.Register(effects.Spec{
		OracleID:     "ad80d9a8-187f-4ecf-94be-e23ac3a57179",
		Name:         "Chlorophant",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.AtYourUpkeep("Chlorophant — put a +1/+1 counter on this creature", effects.PutACounterOnThis(game.CounterPlusOne)),
				"Chlorophant — put a +1/+1 counter on it?"),
		},
		Grants: []effects.AbilityGrant{{
			Key: key,
			Triggered: []game.TriggeredAbility{
				effects.Optional(effects.AtYourUpkeep("Chlorophant — put another +1/+1 counter on this creature", effects.PutACounterOnThis(game.CounterPlusOne)),
					"Chlorophant — put another +1/+1 counter on it?"),
			},
			Text: text,
		}},
		Static: []game.StaticAbility{effects.OldD012ThresholdSelfGrant(key, text, "creature")},
	})
}
