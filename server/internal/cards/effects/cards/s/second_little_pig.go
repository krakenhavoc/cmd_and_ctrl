package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Second Little Pig — Creature — Boar {1}{W/B}, 2/3 (Alchemy: Wilds of
// Eldraine, S82 GAP7 f132, #6479):
//
//	"{2}{W/B}{W/B}: Second Little Pig perpetually becomes a Boar Spirit with
//	 base power and toughness 4/4 and gains flying. Activate only if Second
//	 Little Pig isn't a Spirit."
//
// Three perpetual changes (S7-04): its creature types are replaced by Boar
// and Spirit (CR 205.1a), its base power and toughness are 4/4 (layer 7b, so
// counters and pumps still add), and it gains flying. The condition is
// read through the layers, so once it is a Spirit the ability cannot be
// activated again.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "680cb2f5-8c1f-4129-a10d-4fcac83ca38c",
		Name:         "Second Little Pig",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{W/B}{W/B}: Second Little Pig perpetually becomes a Boar Spirit with base power and toughness 4/4 and gains flying. Activate only if Second Little Pig isn't a Spirit.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.ManaCost("{2}{W/B}{W/B}"),
			Condition: func(g *game.Game, _, source uuid.UUID) bool {
				c, ok := g.LookupCardForEffect(source)
				return ok && !c.HasSubtypeWord("Spirit")
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if g.AbilitySourceGoneForEffect(item) {
					return nil
				}
				return effects.PerpetuallyModifyCard(ctx, item.SourceCardID,
					append(game.SetBasePTMods(4, 4), game.SetCreatureTypesMod(ctx.TextSubtypes("Boar", "Spirit")...), game.AddKeywordsMod("flying"))...)
			},
		}},
	})
}
