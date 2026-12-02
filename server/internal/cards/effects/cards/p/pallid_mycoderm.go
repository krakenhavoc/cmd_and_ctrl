package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pallid Mycoderm — Creature — Fungus {3}{W}, 2/4 (Time Spiral, #5595, S82 gap
// batch d083):
//
//	"At the beginning of your upkeep, put a spore counter on this creature.
//	 Remove three spore counters from this creature: Create a 1/1 green Saproling
//	 creature token.
//	 Sacrifice a Saproling: Each creature you control that's a Fungus or a
//	 Saproling gets +1/+1 until end of turn."
//
// Thallid Devourer's spore counter and Saproling row, with Nemata's pump over a
// set fixed as the ability resolves (CR 611.2c): the creatures you control that
// are a Fungus or a Saproling then, the sacrificed Saproling no longer one.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e76a1371-76c8-46dd-ba43-87fb0ab940d4",
		Name:         "Pallid Mycoderm",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.S82OldB853SporeUpkeep("Pallid Mycoderm")},
		Activated: []effects.ActivatedAbility{
			effects.S82OldB853SaprolingRow(),
			{
				Label:   "Sacrifice a Saproling: Each creature you control that's a Fungus or a Saproling gets +1/+1 until end of turn.",
				Purpose: game.Purpose{Answers: game.AnswerPump | game.AnswerSacOutlet},
				Cost:    effects.SacrificeN(1, "a Saproling", effects.HasSubtype("Saproling")),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.BoostUntilEOT{Match: effects.And(effects.Creature(), effects.YouControl(), effects.Or(effects.HasSubtype("Fungus"), effects.HasSubtype("Saproling"))), Power: 1, Toughness: 1,
						Label: "Pallid Mycoderm — Fungus and Saproling creatures you control get +1/+1 until end of turn"}.Apply(effects.NewContext(g, item))
				},
			},
		},
	})
}
