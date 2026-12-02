package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Thallid Germinator — Creature — Fungus {2}{G}, 2/2 (Time Spiral, #5596):
//
//	"At the beginning of your upkeep, put a spore counter on this creature.
//	 Remove three spore counters from this creature: Create a 1/1 green
//	 Saproling creature token.
//	 Sacrifice a Saproling: Target creature gets +1/+1 until end of turn."
//
// Thallid's spore engine with a Saproling sacrifice outlet (Thallid Devourer's)
// pumping a target creature: the Saproling is sacrificed as a cost (CR 602.2b,
// 118.3), and the pump goes on the target if it is still legal as the ability
// resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "262bc269-3e70-46ae-b0a3-5f8030a6971a",
		Name:         "Thallid Germinator",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.S82OldB853SporeUpkeep("Thallid Germinator")},
		Activated: []effects.ActivatedAbility{
			effects.S82OldB853SaprolingRow(),
			{
				Label: "Sacrifice a Saproling: Target creature gets +1/+1 until end of turn.",
				Purpose: game.Purpose{Answers: game.AnswerPump | game.AnswerSacOutlet, Targets: game.ForTargets(game.TargetPurpose{
					Slot: 0, UntilEndOfTurn: game.TargetBenefit, Pump: &game.Pump{Power: 1, Toughness: 1},
				})},
				Cost:    effects.SacrificeN(1, "a Saproling", effects.HasSubtype("Saproling")),
				Targets: effects.TargetCreature("target creature"),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.BoostTheTargetUntilEOT(1, 1, "Thallid Germinator — +1/+1 until end of turn")(item, effects.NewContext(g, item))
				},
			},
		},
	})
}
