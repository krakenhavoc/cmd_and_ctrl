package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mistform Wall — Creature — Illusion Wall {2}{U}, 1/4 (Onslaught, S82 gap batch
// d047, #5610):
//
//	"This creature has defender as long as it's a Wall.
//	 {1}: This creature becomes the creature type of your choice until end of turn."
//
// The shared Mistform type change, and a layer 6 grant of defender (CR 613.1f) that
// asks every layer pass whether the creature is a Wall (a creature type, set in layer
// 4 first): turned into a Goblin it can attack, turned back or named Wall it cannot.
//
// No simplification.
func init() {
	const name = "Mistform Wall"
	effects.Register(effects.Spec{
		OracleID:     "02c4abd0-9a68-4a85-954b-3f64666c1f8d",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{effects.KeywordGrant(func(target *game.Card, g *game.Game, source *game.Card) bool {
			return effects.SelfCreature(target, g, source) && target.HasSubtypeWord("Wall")
		}, "defender")},
		Activated: []effects.ActivatedAbility{effects.MistformTypeAbility(name)},
	})
}
