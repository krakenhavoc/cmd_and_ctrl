package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rootha, Ardent Artisan // Next Iteration — Legendary Creature — Orc
// Artificer {R}{G}, 2/3 // Sorcery {X}{R} (Alchemy: Foundations remix, a
// preparation card, CR 722; S82 GAP7 f204, #6479):
//
//	"Sacrifice an artifact: Rootha becomes prepared. Activate only as a sorcery
//	 and only once each turn."
//
//	Next Iteration — "Conjure a random artifact card with mana value X plus 1
//	 onto the battlefield."
//
// The activation is a sorcery-speed, once-each-turn ability (Barbarian Bully's
// condition) whose cost sacrifices an artifact; becoming prepared is the engine's
// (BecomePrepared, CR 722.3a). The prepare spell's artifact is a random card of
// the C2 catalog with mana value X plus 1 (S7-17, game/random_catalog_card.go).
//
// No simplification.
func init() {
	const id = "b057c80c-a0ef-4880-b82e-debc7309e124"
	const label = "Sacrifice an artifact: Rootha becomes prepared. Activate only as a sorcery and only once each turn."
	effects.Register(effects.Spec{
		OracleID:     id,
		Name:         "Rootha, Ardent Artisan",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:        label,
			Cost:         effects.SacrificeN(1, "an artifact", effects.Artifact()),
			SorcerySpeed: true,
			Condition:    effects.OncePerTurnActivation(label),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.BecomePrepared{Target: item.SourceCardID}.Apply(effects.NewContext(g, item))
			},
		}},
	})
	effects.Register(effects.Spec{
		OracleID:     id + "#1",
		Name:         "Next Iteration",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			_, err := effects.ConjureRandomCardFor(ctx, ctx.Controller(), game.ZoneBattlefield, false,
				game.CatalogCardFilter{CardType: "artifact", ManaValue: ctx.X() + 1, HasManaValue: true})
			return err
		},
	})
}
