package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Secret Base — Land (Unstable, S82 gap7 f169, #6479):
//
//	"{T}: Add {C}.
//	 {T}: Add one mana of any color. Spend this mana only to cast a spell that
//	 shares a watermark with this land."
//
// The restriction is computed as the mana is made, from the watermark of this
// land's printing (game.PrintedFacts.Watermark, S7-10): the mana may be spent
// only on a cast (not an ability) of a spell whose card's printing has that same
// watermark (game.ManaRestrictSpellWatermarkIs). A land with no watermark, as a
// copy of this land is, makes mana nothing can spend, never free mana (the weaker
// reading); a spell with no printing or no watermark shares none.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1017088c-08a3-45d9-a7f7-01fb2f309717",
		Name:         "Secret Base",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{
			{
				Cost:     effects.ManaAbilityCost{Tap: true},
				Produced: "{C}",
				Label:    "Add {C}",
			},
			{
				Cost:     effects.ManaAbilityCost{Tap: true},
				Produced: "{W|U|B|R|G}",
				Label:    "Add one mana of any color. Spend this mana only to cast a spell that shares a watermark with this land",
				RestrictionsFunc: func(g *game.Game, _, source uuid.UUID) []string {
					watermark := ""
					if c, ok := g.LookupCardForEffect(source); ok {
						watermark = c.PrintedWatermark()
					}
					return []string{effects.ManaRestrictCast, game.ManaRestrictSpellWatermarkIs(watermark)}
				},
			},
		},
	})
}
