package cardsfl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Foundry Groundbreaker — Creature — Human Artificer {3}{G}, 3/4 (Year of the
// Brothers' War, Arena Alchemy; #6479):
//
//	"When Foundry Groundbreaker enters, sacrifice a land. Then conjure two
//	 cards named Mishra's Foundry onto the battlefield tapped."
//
// The sacrifice is mandatory and asked at resolution (a floor of one), and
// "then" is not conditional on it: a controller with no land to sacrifice still
// conjures the two Foundries. The conjure rides the sacrifice's continuation, so
// a table waiting on the pick is a restore point; the Foundries come in tapped
// (ConjureSpec.Tapped) through the ordinary entry pipeline.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1a79cd7b-1d92-417d-949f-3b807772591f",
		Name:         "Foundry Groundbreaker",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Foundry Groundbreaker — sacrifice a land, then conjure two cards named Mishra's Foundry onto the battlefield tapped",
				foundryGroundbreakerEnters),
		},
	})
}

func foundryGroundbreakerEnters(g *game.Game, item *game.StackItem) error {
	if len(effects.PermanentsControlledByMatching(g, item.Controller, effects.Land())) == 0 {
		return foundryGroundbreakerConjure(effects.NewContext(g, item))
	}
	return effects.MustSacrificeOne(g, item, "Foundry Groundbreaker — sacrifice a land", effects.Land(), foundryGroundbreakerSacrificed)
}

// foundryGroundbreakerSacrificed is "then conjure two cards named Mishra's
// Foundry onto the battlefield tapped". An on-disk key: never renamed, never
// reused.
var foundryGroundbreakerSacrificed = effects.RegisterSacrificedOne("prompt-run/foundry-groundbreaker-conjure", func(ctx *effects.Context, _ uuid.UUID) error {
	return foundryGroundbreakerConjure(ctx)
})

func foundryGroundbreakerConjure(ctx *effects.Context) error {
	return effects.CheckConjure("Foundry Groundbreaker", effects.Conjure{
		Names: []string{"Mishra's Foundry", "Mishra's Foundry"}, Zone: game.ZoneBattlefield, Tapped: true,
	}).Apply(ctx)
}
