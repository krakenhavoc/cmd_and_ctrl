package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Stronghold Overseer — Creature — Demon {3}{B}{B}{B}, 5/5 (Time Spiral, #5596):
//
//	"Flying
//	 Shadow (This creature can block or be blocked by only creatures with
//	 shadow.)
//	 {B}{B}: Creatures with shadow get +1/+0 until end of turn and creatures
//	 without shadow get -1/-0 until end of turn."
//
// Flying and shadow are the engine keywords. Both halves of the ability read the
// battlefield as it resolves (CR 611.2c) through the layers: the creatures with
// shadow get +1/+0 and every other creature, the Overseer's controller's and
// the opponents' alike, gets -1/-0, so a creature that gains shadow afterwards
// is not pumped. Each half is a layer 7c change that ends at cleanup.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "bb77b63f-e679-463c-b983-4f2a4ef7bafe",
		Name:            "Stronghold Overseer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "shadow"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{B}{B}: Creatures with shadow get +1/+0 until end of turn and creatures without shadow get -1/-0 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.ManaCost("{B}{B}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if err := (effects.BoostUntilEOT{Match: effects.And(effects.Creature(), effects.HasKeyword("shadow")), Power: 1, Label: "Stronghold Overseer — shadow creatures +1/+0 until end of turn"}).Apply(ctx); err != nil {
					return err
				}
				return effects.BoostUntilEOT{Match: effects.And(effects.Creature(), effects.WithoutKeyword("shadow")), Power: -1, Label: "Stronghold Overseer — creatures without shadow -1/-0 until end of turn"}.Apply(ctx)
			},
		}},
	})
}
