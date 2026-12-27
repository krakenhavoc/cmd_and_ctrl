package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Who // What // When // Where // Why — a split card with FIVE halves, each
// an Instant (Unsanctioned, S82 gap batch f049, #6479):
//
//	Who {X}{W}: Target player gains X life.
//	What {2}{R}: Destroy target artifact.
//	When {2}{U}: Counter target creature spell.
//	Where {3}{B}: Destroy target land.
//	Why {1}{G}: Destroy target enchantment.
//
// The split rules are read over every half (game.IsSplitCard needs two or
// more): the player chooses one half to cast (CR 709.3), and in every other
// zone the card has all five halves' characteristics (CR 709.4). Each half
// registers under its face's catalog key, "<oracle>" and "<oracle>#1" to
// "<oracle>#4", as There // They're // Their does for three. The halves are
// Stream of Life, Shatter, Essence Scatter, Stone Rain and Demystify.
//
// No simplification.
func init() {
	const oracle = "adfe1b07-dd82-4c39-a7a6-ded0b1c39761"
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "Who",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Purpose:      effects.ForTargets(game.TargetPurpose{Slot: 0, LifeGainPerX: 1}),
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.TargetPlayerGainsLife(ctx.X())(item, ctx)
		},
	})
	effects.Register(effects.Spec{
		OracleID:     oracle + "#1",
		Name:         "What",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetPermanent("target artifact", effects.Artifact()),
		OnResolve:    effects.DestroyTheTargetPermanent,
	})
	effects.Register(effects.Spec{
		OracleID:     oracle + "#2",
		Name:         "When",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetSpell("target creature spell", effects.Creature()),
		OnResolve:    effects.CounterTheTargetSpell,
	})
	effects.Register(effects.Spec{
		OracleID:     oracle + "#3",
		Name:         "Where",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("target land", effects.Land()),
		OnResolve:    effects.DestroyTheTargetPermanent,
	})
	effects.Register(effects.Spec{
		OracleID:     oracle + "#4",
		Name:         "Why",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetPermanent("target enchantment", effects.Enchantment()),
		OnResolve:    effects.DestroyTheTargetPermanent,
	})
}
