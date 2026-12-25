package cardsto

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Turbocharged Escape — Sorcery {3}{W}{W} (Alchemy: Aetherdrift, S82 GAP7
// f119, #6479):
//
//	"Destroy all non-Vehicle creatures. Then choose a Vehicle you control. It
//	 perpetually becomes an artifact creature."
//
// The wipe first; then you choose among the Vehicles you control as the spell
// goes on (a lone one is not asked), and that card gets the creature type for
// good (S7-04): it is an artifact creature on the battlefield and in every
// other zone, with its printed power and toughness.
//
// No simplification.
var turbochargedEscapeBecomes = effects.Gap7ChooseAmong("choose-cards/gap7-f119-turbocharged-escape-vehicle",
	"Turbocharged Escape — choose a Vehicle you control; it perpetually becomes an artifact creature",
	game.ZoneBattlefield,
	func(g *game.Game, item *game.StackItem) []uuid.UUID {
		var ids []uuid.UUID
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Controller == item.Controller && c.HasSubtype("Vehicle") {
				ids = append(ids, c.InstanceID)
			}
		}
		return ids
	},
	func(g *game.Game, id uuid.UUID) error {
		return g.PerpetuallyModifyForEffect(id, "Turbocharged Escape", game.AddTypesMod("Artifact", "Creature"))
	})

func init() {
	effects.Register(effects.Spec{
		OracleID:     "d9e3d52a-4b5f-499b-90e3-dd0712d13feb",
		Name:         "Turbocharged Escape",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy, SparesSubtype: "Vehicle"}},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := (effects.DestroyAllMatching{Match: effects.And(effects.Creature(), effects.Not(effects.Subtype("Vehicle")))}).Apply(ctx); err != nil {
				return err
			}
			return turbochargedEscapeBecomes(ctx.Game, item)
		},
	})
}
