package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Turri Island — Plane — Ir (Planechase Anthology, S82 gap7, #6479):
//
//	"Creature spells cost {2} less to cast.
//	 Whenever chaos ensues, reveal the top three cards of your library. Put all
//	 creature cards revealed this way into your hand and the rest into your
//	 graveyard."
//
// A plane (ADR 0216 §6). The static is a cost reduction on every creature spell,
// whoever casts it, priced from the command zone while the plane is face up
// (CR 901.7, CR 601.2f; game.appendPlanarCostModifiersLocked). The chaos ability
// (CR 311.7) is Beast Hunt's body: reveal three, creature cards to the planar
// controller's hand, the rest put (not milled) into their graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1300b5e7-d741-4723-bb15-dabd04cb0c11",
		Name:         "Turri Island",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLess(2, "Creature spells cost {2} less to cast.", effects.CreatureSpell()),
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Turri Island — reveal the top three cards; creatures to your hand, the rest to your graveyard",
				func(g *game.Game, item *game.StackItem) error {
					return effects.Cmdr2B15RevealTopTakeAllMatching(g, item.Controller, item.SourceCardID, 3,
						"Turri Island — the top three cards of your library", effects.Creature())
				}),
		},
	})
}
