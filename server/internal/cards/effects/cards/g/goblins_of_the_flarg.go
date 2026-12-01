package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Goblins of the Flarg — Creature — Goblin Warrior {R}, 1/1 (The Dark, S82
// OLD b862, #5638):
//
//	"Mountainwalk
//	 When you control a Dwarf, sacrifice this creature."
//
// Floodgate's state trigger (CR 603.8) over "you control a Dwarf": any
// Dwarf, the Goblins' controller's, read through the layers ("Dwarf" is a
// word of the card's text, CR 612.2). It triggers once for as long as the
// condition holds, and sacrifices the Goblins as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "3a620d92-ec92-4733-8c05-7fa1b956bab6",
		Name:            "Goblins of the Flarg",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"mountainwalk"},
		Triggered: []game.TriggeredAbility{
			effects.WhenState("Goblins of the Flarg — sacrifice it while you control a Dwarf",
				func(g *game.Game, source *game.Card, controller uuid.UUID) bool {
					dwarf := source.TextSubtype("Dwarf")
					return effects.CountControlled(g, controller, func(c game.Card) bool { return c.HasSubtype(dwarf) }) > 0
				},
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					return effects.SacrificePermanent{Target: ctx.Source()}.Apply(ctx)
				}))),
		},
	})
}
