package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Valko Indorian, Researcher — Legendary Creature — Human Wizard {W}{U}, 2/2
// (Mystery Booster playtest / Un; S82 GAP10 batch j002, seam S10-01, #6479):
//
//	"Rulebreaker — If Valko Indorian, Researcher is your Commander, you may
//	 include all artifacts and enchantments in your deck regardless of color
//	 identity.
//	 Artifacts and enchantments you own everywhere become both types. (This
//	 applies to your library, hand, battlefield, and so on.)
//	 Whenever you cast an artifact or enchantment spell, put a +1/+1 counter
//	 on Valko Indorian."
//
// The Rulebreaker clause is the deck checker's (deck/rulebreaker.go reads the
// sentence off the commander's text). "Everywhere" is three layer-4 statics of
// one sentence (CR 613.1d): permanents you own on the battlefield, spells you
// own on the stack, and cards you own in every other zone of the game (the
// zone layer step, zone_layers.go). Each adds the other type to an artifact or
// an enchantment, so both answer "is it an artifact?" and "is it an
// enchantment?" wherever they are. Cards outside the game are in no zone of
// it, and nothing applies to them.
//
// No simplification.
func init() {
	ownedArtifactOrEnchantment := func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.Owner == source.Controller && (target.IsArtifact() || target.IsEnchantment())
	}
	bothTypes := func(c *game.Characteristic, t *game.Card, g *game.Game, s *game.Card) {
		effects.AddTheArtifactTypeOnce(c, t, g, s)
		effects.AddTheEnchantmentTypeOnce(c, t, g, s)
	}
	const label = "Artifacts and enchantments you own everywhere become both types."
	effects.Register(effects.Spec{
		OracleID:     "d1dbf5f2-4925-45df-a822-fdb1afd841d3",
		Name:         "Valko Indorian, Researcher",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			{Label: label, Layer: game.Layer4Type, AppliesTo: ownedArtifactOrEnchantment, Apply: bothTypes},
			{Label: label, Layer: game.Layer4Type, AffectsZones: effects.SpellsOnTheStack(), AppliesTo: ownedArtifactOrEnchantment, Apply: bothTypes},
			{Label: label, Layer: game.Layer4Type, AffectsZones: effects.CardsOffTheBattlefield(), AppliesTo: ownedArtifactOrEnchantment, Apply: bothTypes},
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.Or(effects.Artifact(), effects.Enchantment()), "Valko Indorian, Researcher — put a +1/+1 counter on Valko Indorian",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.AddCounter{Target: ctx.Source(), Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
				}),
		},
	})
}
