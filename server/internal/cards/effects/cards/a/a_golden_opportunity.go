package cardsa

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A Golden Opportunity — Enchantment — Saga {2}{G} (Alchemy: Wilds of
// Eldraine, S8-31, #6479):
//
//	"(As this Saga enters and after your draw step, add a lore counter.
//	 Sacrifice after III.)
//	 I — Conjure a card named Gilded Goose onto the battlefield.
//	 II, III — You may tap an untapped Bird you control and sacrifice an
//	 artifact. If you do, conjure a card named Golden Egg onto the
//	 battlefield."
//
// "II, III" is two chapter abilities with one text (CR 714.2c). The
// payment is one optional pair made as the chapter resolves: the
// controller is asked only when they control both an untapped Bird and an
// artifact, picks the Bird (picking none declines), taps it, then picks
// the artifact and sacrifices it (an artifact Bird may be both); Golden
// Egg is conjured only once the artifact has really left (CR 608.2c).
//
// No simplification.
func init() {
	const name = "A Golden Opportunity"
	goose := effects.CheckConjure(name, effects.Conjure{Names: []string{"Gilded Goose"}, Zone: game.ZoneBattlefield})
	effects.CheckConjure(name, effects.Conjure{Names: []string{"Golden Egg"}, Zone: game.ZoneBattlefield})
	effects.Register(effects.Spec{
		OracleID:     "4e0854f8-de38-4574-9fc9-b340c88b2945",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.ChapterTrigger(1, effects.SagaChapterLabel(name, 1, "conjure a card named Gilded Goose onto the battlefield"), effects.Do(goose)),
			effects.ChapterTrigger(2, effects.SagaChapterLabel(name, 2, "you may tap an untapped Bird you control and sacrifice an artifact; if you do, conjure a card named Golden Egg"), aGoldenOpportunityPay),
			effects.ChapterTrigger(3, effects.SagaChapterLabel(name, 3, "you may tap an untapped Bird you control and sacrifice an artifact; if you do, conjure a card named Golden Egg"), aGoldenOpportunityPay),
		},
	})
}

// aGoldenOpportunityBird is an untapped Bird.
var aGoldenOpportunityBird = effects.And(effects.HasSubtype("Bird"), effects.Untapped())

// aGoldenOpportunityPay offers the payment: the Bird pick has a floor of
// zero, which is the "you may".
func aGoldenOpportunityPay(g *game.Game, item *game.StackItem) error {
	birds := effects.PermanentsControlledByMatching(g, item.Controller, aGoldenOpportunityBird)
	if len(birds) == 0 || len(effects.PermanentsControlledByMatching(g, item.Controller, effects.Artifact())) == 0 {
		return nil
	}
	return effects.ChoosePermanents{
		Question: "A Golden Opportunity — you may tap an untapped Bird you control and sacrifice an artifact; if you do, conjure a card named Golden Egg (choose the Bird, or none to decline)",
		Candidates: func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
			out := effects.PermanentsControlledByMatching(g, of, aGoldenOpportunityBird)
			if len(out) == 0 {
				return nil, 0, 0
			}
			return out, 0, 1
		},
		Keyed: aGoldenOpportunityTapped,
	}.Apply(effects.NewContext(g, item))
}

// aGoldenOpportunityTapped taps the chosen Bird and asks for the artifact.
// An on-disk key.
var aGoldenOpportunityTapped = effects.RegisterPermanentsPick("prompt-run/a-golden-opportunity-bird", effects.PermanentsDef{
	Then: func(ctx *effects.Context, picked game.PromptedPicks) error {
		birds := picked.Cards()
		if len(birds) != 1 {
			return nil
		}
		if err := effects.TapEach(ctx, birds); err != nil {
			return err
		}
		return effects.MustSacrificeOne(ctx.Game, ctx.Item, "A Golden Opportunity — sacrifice an artifact", effects.Artifact(), aGoldenOpportunityEgg)
	},
})

// aGoldenOpportunityEgg conjures Golden Egg once the artifact has left.
// An on-disk key.
var aGoldenOpportunityEgg = effects.RegisterSacrificedOne("prompt-run/a-golden-opportunity-egg", func(ctx *effects.Context, _ uuid.UUID) error {
	return effects.Conjure{Names: []string{"Golden Egg"}, Zone: game.ZoneBattlefield}.Apply(ctx)
})
