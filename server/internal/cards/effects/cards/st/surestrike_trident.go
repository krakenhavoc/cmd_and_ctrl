package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Surestrike Trident — Artifact — Equipment {2} (Darksteel, S82 OLD gap batch d068,
// #5605):
//
//	"Equipped creature has first strike and "{T}, Unattach Surestrike Trident: This
//	 creature deals damage equal to its power to target player or planeswalker."
//	 Equip {4}"
//
// Razor Boomerang's grant (the equipped creature taps and the Equipment unattaches
// as the cost, UnattachTheGrantor) with Burning Anger's damage equal to the
// creature's power, read as the ability resolves, or as it last was if the creature
// has left. Both the keyword and the ability go to the host while the Trident is on it.
//
// No simplification.
func init() {
	const grant = "surestrike-trident/power-damage"
	const text = "{T}, Unattach Surestrike Trident: This creature deals damage equal to its power to target player or planeswalker."
	effects.Register(effects.Spec{
		OracleID:     "bf09b97b-9387-4b94-a3fc-00080881f052",
		Name:         "Surestrike Trident",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Activated: []effects.ActivatedAbility{{
				Label:   text,
				Purpose: game.Purpose{Answers: game.AnswerRemove},
				Cost:    effects.Plus(effects.TapCost(), effects.UnattachTheGrantor()),
				Targets: effects.TargetPlayerOrPlaneswalker(),
				Effect:  effects.SourceDealsDamageEqualToItsPowerToTarget,
			}},
			Text: text,
		}},
		Static: []game.StaticAbility{
			effects.GrantToAttached("first strike"),
			effects.GrantAbilitiesToAttached(grant),
		},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{4}")},
	})
}
