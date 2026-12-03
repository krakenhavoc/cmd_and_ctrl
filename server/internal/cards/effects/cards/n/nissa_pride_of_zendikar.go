package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Nissa, Pride of Zendikar — Legendary Planeswalker — Nissa {1}{G}{G},
// loyalty 3 (Mystery Booster playtest, S82 GAP7 batch f238, seam S7-22,
// #6479):
//
//	"Gruulfriends — Nissa, Pride of Zendikar can be your commander. If she
//	 is, a Chandra card can also be your commander.
//	 +1: Add one mana of any color.
//	 −1: Create a 2/2 green Elemental creature token.
//	 −X: Put X +1/+1 counters on each Elemental you control and X loyalty
//	 counters on each Chandra planeswalker you control."
//
// Gruulfriends is a deck-construction rule (CR 903.3a): the deck checker
// accepts Nissa as a commander and a Chandra card beside her
// (deck/commander_variants.go).
//
// The +1 is a loyalty ability, so not a mana ability (CR 605.1a): it uses
// the stack and adds the mana as it resolves. The −X is a loyalty cost of X
// (LoyaltyMinusX, CR 107.3a); each Elemental and each Chandra planeswalker
// is read as it resolves. Nissa is not a Chandra, so her own loyalty is
// untouched unless an effect has made her one.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d3f5aa29-6683-4b7e-923f-14c13f6e7125",
		Name:            "Nissa, Pride of Zendikar",
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 3,
		XMatters:        true,
		Activated: []effects.ActivatedAbility{
			{
				Label: "+1: Add one mana of any color.",
				Cost:  effects.LoyaltyCost(1),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.AddMana{Player: item.Controller, Produced: "{W|U|B|R|G}"}.Apply(effects.NewContext(g, item))
				},
			},
			{
				Label:   "−1: Create a 2/2 green Elemental creature token.",
				Cost:    effects.LoyaltyCost(-1),
				Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1},
				Effect:  effects.Do(effects.CreateToken{Template: effects.TokenCard("2/2 green Elemental"), N: 1}),
			},
			{
				Label: "−X: Put X +1/+1 counters on each Elemental you control and X loyalty counters on each Chandra planeswalker you control.",
				Cost:  effects.LoyaltyMinusX(),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					x := ctx.X()
					if x <= 0 {
						return nil
					}
					for _, c := range effects.SubtypePermanentsYouControl(g, item.Controller, ctx.TextSubtype("Elemental")) {
						if err := effects.NothingIfGone(g.AddCounterByForEffect(item.Controller, c.InstanceID, game.CounterPlusOne, x)); err != nil {
							return err
						}
					}
					for _, c := range effects.SubtypePermanentsYouControl(g, item.Controller, "Chandra") {
						if !c.IsPlaneswalker() {
							continue
						}
						if err := effects.NothingIfGone(g.AddCounterByForEffect(item.Controller, c.InstanceID, game.CounterLoyalty, x)); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	})
}
