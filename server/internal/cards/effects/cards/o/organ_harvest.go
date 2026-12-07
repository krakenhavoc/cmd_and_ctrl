package cardso

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Organ Harvest — Sorcery {B} (Unglued, S82 GAP7 f269, #6479):
//
//	"Your team may sacrifice any number of creatures. For each creature
//	 sacrificed this way, you add {B}{B}."
//
// This table has no team play (PLAN.md: a four-player free-for-all, as
// OldD088TeammatesOf), so a player's team is the player alone: the
// controller chooses any number of the creatures they control, all are
// sacrificed together, and the controller adds {B}{B} for each that left.
// The mana empties at the end of the step (CR 106.4).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d0180a42-b7eb-4ea2-9f13-e6cf573f8004",
		Name:         "Organ Harvest",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ChoosePermanents{
				Question: "Organ Harvest — sacrifice any number of creatures; add {B}{B} for each",
				Keyed:    organHarvestSacrificed,
				Candidates: func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
					var out []uuid.UUID
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.Controller == of && c.IsCreature() {
							out = append(out, c.InstanceID)
						}
					}
					if len(out) == 0 {
						return nil, 0, 0
					}
					return out, 0, len(out)
				},
			}.Apply(ctx)
		},
	})
}

// organHarvestSacrificed sacrifices the picks together, then adds {B}{B} for
// each. An on-disk key: never renamed, never reused.
var organHarvestSacrificed = effects.RegisterPermanentsPick("prompt-run/organ-harvest-sacrifice", effects.PermanentsDef{
	Sacrifice: true,
	Then: func(ctx *effects.Context, picked game.PromptedPicks) error {
		n := picked.Count()
		if n == 0 {
			return nil
		}
		return effects.AddMana{Produced: strings.Repeat("{B}{B}", n)}.Apply(ctx)
	},
})
