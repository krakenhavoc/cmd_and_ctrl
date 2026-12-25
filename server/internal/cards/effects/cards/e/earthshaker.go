package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Earthshaker — Creature — Spirit {4}{R}{R}, 4/5 (Champions of Kamigawa, S82
// #5603):
//
//	"Whenever you cast a Spirit or Arcane spell, this creature deals 2 damage
//	 to each creature without flying."
//
// The cast trigger is the Kirin cycle's (ChkB1SpiritOrArcane: a creature type
// or a spell type on the spell's type line). The damage is dealt by the
// Earthshaker to every creature without flying as it resolves, its own
// controller's and itself included, as one instance (CR 120.2); it is a
// partial board wipe, declared as one.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "944904a4-aab6-4ad9-96d7-6a3e47c118ca",
		Name:         "Earthshaker",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.WheneverYouCast(effects.ChkB1SpiritOrArcane(), "Earthshaker — 2 damage to each creature without flying",
				func(g *game.Game, item *game.StackItem) error {
					return effects.DamageEachMatching(effects.NewContext(g, item), effects.And(effects.Creature(), effects.WithoutKeyword("flying")), 2)
				}),
				game.Purpose{Answers: game.AnswerRemove, Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 2, Partial: true, SparesKeyword: "flying"}}),
		},
	})
}
