package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sunstrike Legionnaire — Creature — Human Soldier {1}{W}, 1/2 (Legions, #5609):
//
//	"This creature doesn't untap during your untap step.
//	 Whenever another creature enters, untap this creature.
//	 {T}: Tap target creature with mana value 3 or less."
//
// Battered Golem's untap-step restriction and untap trigger, the trigger
// watching every other creature entering under any player's control and
// untapping unconditionally; Master Decoy's tapper with a mana value 3 or
// less target.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:              "e554646f-27c0-49b3-a92c-2191e87d87b7",
		Name:                  "Sunstrike Legionnaire",
		Completeness:          effects.CompletenessFull,
		UntapStepRestrictions: []game.UntapStepRestriction{effects.DoesntUntapDuringYourUntapStep()},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, effects.OldD037AnotherCreatureEntered, "Sunstrike Legionnaire — untap this creature", effects.B31UntapSelf),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Tap target creature with mana value 3 or less.",
			Purpose: effects.TapsCreature(),
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target creature with mana value 3 or less", effects.ManaValueLE(3)),
			Effect:  effects.TapChosenPermanent,
		}},
	})
}
