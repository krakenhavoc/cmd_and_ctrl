package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// First Little Pig — Creature — Boar {1}{G/W}, 2/2 (Alchemy: Wilds of
// Eldraine, S82 GAP7 f101, #6479):
//
//	"{1}{G/W}: Exile target artifact or enchantment. Activate only once."
//
// "Activate only once" is the OnlyOnce bit (CR 602.5b): once per object, so a
// Pig that leaves and comes back may do it again (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ab711f51-71a8-4607-9e9b-aba2cb5d72b7",
		Name:         "First Little Pig",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:    "{1}{G/W}: Exile target artifact or enchantment. Activate only once.",
			Purpose:  game.Purpose{Answers: game.AnswerRemove, RemovesByExile: true},
			Cost:     effects.ManaCost("{1}{G/W}"),
			OnlyOnce: true,
			Targets:  effects.TargetPermanent("target artifact or enchantment", effects.Or(effects.Artifact(), effects.Enchantment())),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := effects.FirstLegalTarget(ctx)
				if !ok || t.Kind != game.TargetCard {
					return nil
				}
				return effects.ExileTarget{Target: t.ID}.Apply(ctx)
			},
		}},
	})
}
