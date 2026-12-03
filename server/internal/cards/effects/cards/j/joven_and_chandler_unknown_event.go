package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Joven and Chandler — Legendary Creature — Human Rogue {3}{R}{R}, 3/3
// (Unknown Event playtest, gap7 f061, #6479):
//
//	"Backup 2 (When this creature enters, put two +1/+1 counters on target
//	 creature. If that's another creature, it gains the following abilities
//	 until end of turn.)
//	 Haste
//	 Whenever this creature deals combat damage to an opponent, destroy target
//	 artifact that player controls."
//
// Backup (CR 702.165) grants haste and the combat-damage trigger, a bundle in
// Spec.Grants that the creature also has itself. The target is chosen as the
// trigger goes on the stack, among the artifacts the damaged player controls
// (Rustmouth Ogre's read, without the "may"), and checked again as it
// resolves (CR 608.2b).
//
// No simplification.
const jovenAndChandlerGrant = "joven-and-chandler/combat-damage"

func init() {
	effects.Register(effects.Spec{
		OracleID:        "86b47725-1764-4716-993d-e4dfcea2346c",
		Name:            "Joven and Chandler",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Grants: []effects.AbilityGrant{{
			Key:       jovenAndChandlerGrant,
			Triggered: []game.TriggeredAbility{jovenAndChandlerHit()},
			Text:      "Whenever this creature deals combat damage to an opponent, destroy target artifact that player controls.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.Backup("Joven and Chandler", 2, jovenAndChandlerGrant, "haste"),
			jovenAndChandlerHit(),
		},
	})
}

func jovenAndChandlerHit() game.TriggeredAbility {
	return effects.Targeting(effects.On(game.EventDealDamage, effects.ThisDealtCombatDamageToAnOpponent,
		"Joven and Chandler — destroy target artifact that player controls", effects.DestroyFirstLegalTarget),
		effects.ControlledByThatPlayer(effects.TargetPermanent("target artifact that player controls", effects.Artifact())))
}
