package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Karlach, Tiefling Zealot — Legendary Creature — Tiefling Barbarian {1}{R}{W},
// 4/4 (Alchemy Horizons: Baldur's Gate, S82 GAP7 f139, #6479), a
// specialized Karlach, Raging Tiefling (S7-07):
//
//	"First strike, haste
//	 When this card specializes from your graveyard, return it from your
//	 graveyard to the battlefield. It perpetually gains "This creature can't
//	 block."
//	 When this card specializes from any zone, create a 2/2 white Knight
//	 creature token. Creatures you control get +1/+1 and gain haste until end of turn."
//
// The first trigger watches the specialization from a graveyard and gives the
// returned card the can't-block bundle perpetually (S7-04); the second
// watches it from every zone it could have been in (CR 113.6). The token is made first, so it is one of the creatures you control that get +1/+1 and haste (the set is fixed as the effect begins, CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "bffd6043-6bc6-4125-8df0-1c49e1a189cd",
		Name:            "Karlach, Tiefling Zealot",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike", "haste"},
		Triggered: []game.TriggeredAbility{
			effects.Gap7KarlachReturn("Karlach, Tiefling Zealot"),
			effects.Gap7KarlachFromAnyZone(effects.WhenThisSpecializes("Karlach, Tiefling Zealot — create a 2/2 white Knight creature token; creatures you control get +1/+1 and gain haste until end of turn", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if err := (effects.CreateToken{Controller: ctx.Controller(), Template: effects.TokenCard("2/2 white Knight"), N: 1}).Apply(ctx); err != nil {
					return err
				}
				yours := effects.And(effects.Creature(), effects.YouControl())
				if err := (effects.BoostUntilEOT{Match: yours, Power: 1, Toughness: 1, Label: "Karlach, Tiefling Zealot — +1/+1"}).Apply(ctx); err != nil {
					return err
				}
				return effects.GrantKeywordUntilEOT{Match: yours, Keywords: []string{"haste"}, Label: "Karlach, Tiefling Zealot — haste"}.Apply(ctx)
			})),
		},
	})
}
