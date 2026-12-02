package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lightning Crafter — Creature — Goblin Shaman {3}{R}, 3/3 (Morningtide, #5592):
//
//	"Champion a Goblin or Shaman (When this enters, sacrifice it unless you exile
//	 another Goblin or Shaman you control. When this leaves the battlefield, that
//	 card returns to the battlefield.)
//	 {T}: This creature deals 3 damage to any target."
//
// Boggart Mob's champion helper (CR 702.72), here over either type (the helper
// reads "Goblin or Shaman" as two words), and Shock-on-a-stick's tap ping.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d0f81e9c-b890-4fa1-9f7e-868dff33b6a7",
		Name:         "Lightning Crafter",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{lightningCrafterChampion.Trigger("Lightning Crafter")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: This creature deals 3 damage to any target.",
			Cost:    effects.TapCost(),
			Targets: effects.TargetAny(),
			Purpose: effects.ForTargets(effects.DamageToTarget(0, 3)),
			Effect:  effects.SourceDealsDamageToEachLegalTarget(3),
		}},
	})
}

// lightningCrafterChampion is the champion pick, keyed. An on-disk key: never
// renamed, never reused.
var lightningCrafterChampion = effects.NewChampion("Lightning Crafter", "Goblin or Shaman", "choose-cards/old-d058-lightning-crafter-champion", game.TailRef{})
