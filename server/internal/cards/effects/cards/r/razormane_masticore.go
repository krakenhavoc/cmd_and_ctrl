package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Razormane Masticore — Artifact Creature — Masticore {5}, 5/5 (Duel Decks:
// Elspeth vs. Tezzeret, S82 OLD gap batch c019, #5578):
//
//	"First strike
//	 At the beginning of your upkeep, sacrifice this creature unless you
//	 discard a card.
//	 At the beginning of your draw step, you may have this creature deal 3
//	 damage to target creature."
//
// Masticore's upkeep discard (OldB472UpkeepSacrificeUnlessDiscard) and a
// draw-step trigger that is optional and targets: "you may" is asked as it
// resolves (CR 603.5) and the target is chosen as the trigger goes on the
// stack. The damage is dealt by the Masticore as it last existed (CR 608.2h).
//
// No simplification.
func init() {
	const name = "Razormane Masticore"
	effects.Register(effects.Spec{
		OracleID:        "ee45b588-b424-49d3-9e37-270f2ae9490d",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike"},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep(name+" — sacrifice this creature unless you discard a card",
				effects.OldB472UpkeepSacrificeUnlessDiscard(name)),
			effects.Optional(
				effects.Targeting(
					effects.On(game.EventBeginDrawStep, effects.ByYou, name+" — you may have it deal 3 damage to target creature",
						effects.B33DamageChosenTargetFromSource(3)),
					effects.TargetCreature("target creature")),
				name+" — deal 3 damage to the target creature?"),
		},
	})
}
