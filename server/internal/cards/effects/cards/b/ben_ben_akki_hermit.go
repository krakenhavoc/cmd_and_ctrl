package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ben-Ben, Akki Hermit — Legendary Creature — Goblin Shaman {2}{R}{R}, 1/1
// (Champions of Kamigawa, S82 #5603):
//
//	"{T}: Ben-Ben deals damage to target attacking creature equal to the
//	 number of untapped Mountains you control."
//
// The Mountains are counted as the ability resolves (CR 608.2h), in the
// controller's hands: "Mountain" is a land subtype, read through the layers,
// and tapped ones are not counted. Ben-Ben is the source of the damage.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e5b7d0c5-f478-43ef-98fd-7792122ab8f5",
		Name:         "Ben-Ben, Akki Hermit",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Ben-Ben deals damage to target attacking creature equal to the number of untapped Mountains you control.",
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target attacking creature", effects.AttackingCreature()),
			Effect: effects.SourceDealsComputedDamageToEachLegalTarget(func(ctx *effects.Context) int {
				mountain := ctx.TextSubtype("Mountain")
				return effects.CountControlled(ctx.Game, ctx.Controller(), func(c game.Card) bool {
					return !c.Tapped && c.HasSubtypeWord(mountain)
				})
			}),
		}},
	})
}
