package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Goblin Tutor — Instant {R} (Unstable, S82 gap7 batch f022):
//
//	"Roll a six-sided die. If you roll a 1, Goblin Tutor has no effect.
//	 Otherwise, search your library for the indicated card, reveal it, put
//	 it into your hand, then shuffle.
//	 2 — A card named Goblin Tutor
//	 3 — An enchantment
//	 4 — An artifact
//	 5 — A creature
//	 6 — An instant or sorcery"
//
// The search is an ordinary one with the row's quality, so the searcher may
// find nothing (CR 701.23b); on a 1 nothing is searched and nothing shuffled.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b026a2da-59e9-4b26-9094-a1cc2a5b95ff",
		Name:         "Goblin Tutor",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1, Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.RollDice{Sides: 6, N: 1, Then: goblinTutorRolled}.Apply(ctx)
		},
	})
}

var goblinTutorRolled = effects.CardTail("dice/goblin-tutor", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 {
		return nil
	}
	var pred func(game.Card) bool
	switch effects.DiceResult(o) {
	case 2:
		pred = func(c game.Card) bool { return c.Name == "Goblin Tutor" }
	case 3:
		pred = func(c game.Card) bool { return c.IsEnchantment() }
	case 4:
		pred = func(c game.Card) bool { return c.IsArtifact() }
	case 5:
		pred = func(c game.Card) bool { return c.IsCreature() }
	case 6:
		pred = func(c game.Card) bool { return c.IsInstant() || c.IsSorcery() }
	default:
		return nil
	}
	return effects.SearchLibrary{
		Player: ctx.Controller(), Predicate: pred, Dest: game.ZoneHand, Limit: 1, Reveal: true, Shuffle: true,
		Reason: "Goblin Tutor — the indicated card",
	}.Apply(ctx)
})
