package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lona, Tracker of the Known — Legendary Creature — Elf Ranger {1}{G} 1/1
// (Unknown Event playtest, S82 GAP9 h022):
//
//	"Spells you cast that have been printed in at least five different
//	 English language Magic releases cost {W}, {U}, {B}, {R}, or {G} less
//	 to cast.
//	 Lona gets +1/+1 for each nonland permanent you control that has been
//	 printed in at least five different English language Magic releases."
//
// S9-12's chosen-colour reduction (game.CostModifier.UnitChosenColor): the
// caster chooses the colour as the total cost is determined (CR 601.2f)
// and announces it on cast_spell's reduction_color; one mana of that
// colour comes off, or one generic mana when the cost requires none of it
// (CR 118.7b). "Printed in at least five different English language Magic
// releases" is PrintedFacts.PrintingSets, the number of different sets
// with an English printing of the card (Card.PrintedInAtLeastSets); a
// token was never printed, so it never counts.
func init() {
	reduction := effects.CostsLess(1, "Spells you cast that have been printed in at least five different English language Magic releases cost {W}, {U}, {B}, {R}, or {G} less to cast.",
		effects.YourSpell(), func(q game.CostQuery) bool { return q.Card.PrintedInAtLeastSets(lonaReleases) })
	reduction.UnitChosenColor = true
	effects.Register(effects.Spec{
		OracleID:      "405a055a-2b16-42aa-be34-4299a80d7ec5",
		Name:          "Lona, Tracker of the Known",
		Completeness:  effects.CompletenessFull,
		CostModifiers: []game.CostModifier{reduction},
		Static: []game.StaticAbility{{
			Label:     "Lona gets +1/+1 for each nonland permanent you control that has been printed in at least five different English language Magic releases.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7C_Modify,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := effects.CountPermanentsYouControl(g, source, func(c *game.Card) bool {
					return !c.IsLand() && c.PrintedInAtLeastSets(lonaReleases)
				})
				c.Power += n
				c.Toughness += n
			},
		}},
	})
}

const lonaReleases = 5
