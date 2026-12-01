package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Angel of Jubilation — Creature — Angel {1}{W}{W}{W}, 3/3 (Avacyn
// Restored, S82 OLD batch 434, #5570):
//
//	"Flying
//	 Other nonblack creatures you control get +1/+1.
//	 Players can't pay life or sacrifice creatures to cast spells or
//	 activate abilities."
//
// The anthem is a layer-7c static (CR 613.4c) over the other creatures
// you control that are not black, black read through the layered view and
// the Angel's word lens (TextColor), as Bad Moon reads it.
//
// The last line is Yasharn's world rule narrowed to creatures: the
// third-set bit PlayersCantPayLifeOrSacrificeCreaturesToCastOrActivate,
// carried by the Angel on itself (game/sacrifice_cost_bar.go). While it is
// on the battlefield no player can pay life as part of casting a spell or
// activating an ability, mana abilities included (CR 605.1a), and no
// creature can pay a sacrifice cost (CR 101.2, CR 118.3); a Treasure or a
// fetch land still can. An effect's "sacrifice a creature" is no cost and
// still happens.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "36c2fc4c-7d8b-47c2-91c3-e356df60b219",
		Name:            "Angel of Jubilation",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Static: []game.StaticAbility{
			effects.B16Anthem(func(target *game.Card, g *game.Game, source *game.Card) bool {
				return effects.OtherCreaturesYouControl(target, g, source) && !target.HasColor(source.TextColor("B"))
			}, 1, 1),
			{
				Label:     "Players can't pay life or sacrifice creatures to cast spells or activate abilities.",
				Layer:     game.Layer6Ability,
				AppliesTo: effects.SelfOnly,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.ThirdRestrictions |= game.PlayersCantPayLifeOrSacrificeCreaturesToCastOrActivate
				},
			},
		},
	})
}
