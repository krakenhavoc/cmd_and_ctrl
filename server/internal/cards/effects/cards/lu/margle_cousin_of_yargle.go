package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Margle, Cousin of Yargle — Legendary Creature — Frog Noble {3}{G}{W} 5/2
// (Unknown Event, S82 gap8 g054, S8-32):
//
//	"Other creatures you control lose all abilities, can't gain
//	 abilities, and get +2/+2."
//
// One static ability with three parts. The loss is a layer-6 removal
// (CR 613.1f); "can't gain abilities" is a CR 101.2 "can't" that beats
// every grant whatever its timestamp, so the removal row declares
// game.StaticAbility.CantGainAbilities and is applied after every other
// layer-6 effect: an Aura, an equipment or an instant that grants an
// ability later is emptied all the same. A removal still goes before the
// effects of the sources it silences (a lord among your creatures grants
// nothing). The +2/+2 is layer 7c. Margle itself keeps its abilities.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1b7d03d5-4592-4188-9e84-91b974159572",
		Name:         "Margle, Cousin of Yargle",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			{
				Label:             "Other creatures you control lose all abilities and can't gain abilities.",
				Layer:             game.Layer6Ability,
				RemovesAbilities:  true,
				CantGainAbilities: true,
				AppliesTo:         effects.OtherCreaturesYouControl,
				Apply:             func(*game.Characteristic, *game.Card, *game.Game, *game.Card) {},
			},
			{
				Label:     "Other creatures you control get +2/+2.",
				Layer:     game.Layer7PT,
				SubLayer:  game.SubLayer7C_Modify,
				AppliesTo: effects.OtherCreaturesYouControl,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.Power += 2
					c.Toughness += 2
				},
			},
		},
	})
}
