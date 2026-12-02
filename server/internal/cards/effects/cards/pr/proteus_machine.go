package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Proteus Machine — Artifact Creature — Shapeshifter {3}, 2/2 (Scourge, S82
// gap batch d029, #5608):
//
//	"Morph {0}
//	 When this creature is turned face up, it becomes the creature type of
//	 your choice. (This effect lasts indefinitely.)"
//
// Its controller chooses a creature type as the trigger resolves; the
// permanent's creature types become that one alone (CR 205.3d) with no
// duration, so it lasts for as long as the permanent stays the same object
// (CR 611.2a, 400.7), as Mild-Mannered Librarian's does.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "c3acf94e-3adc-4397-a736-3f6072a5967d",
		Name:             "Proteus Machine",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{0}")},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisIsTurnedFaceUp("Proteus Machine — it becomes the creature type of your choice", func(g *game.Game, item *game.StackItem) error {
				effects.ChooseCreatureTypeTail(g, item.Controller, item.SourceCardID, "Proteus Machine — choose a creature type",
					game.KeyedTail{Ref: proteusMachineTypeChosen, Player: item.Controller, Source: item.SourceCardID})
				return nil
			}),
		},
	})
}

// proteusMachineTypeChosen is the tail after the choice: the Machine becomes
// that creature type, indefinitely. An on-disk key: never renamed, never
// reused.
var proteusMachineTypeChosen = effects.CreatureTypeChosen("then/proteus-machine-type-chosen", func(ctx *effects.Context, t string, o game.TailOutcome) error {
	self := o.Tail.Source
	if _, ok := ctx.Game.LookupCardForEffect(self); !ok {
		return nil
	}
	return effects.ScopedEffectFor{
		Target:   self,
		Mods:     []game.Mod{game.SetCreatureTypesMod(ctx.TextSubtype(t))},
		Duration: ctx.Game.PinnedTo(game.IndefiniteDuration(), self),
		Label:    "Proteus Machine — becomes a " + t,
	}.Apply(ctx)
})
