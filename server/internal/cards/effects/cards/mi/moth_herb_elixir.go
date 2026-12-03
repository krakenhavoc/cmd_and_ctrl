package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Moth Herb Elixir — Artifact {2} (Unknown Event playtest, gap7 f064, #6479):
//
//	"{T}: Put an acquired taste counter on this artifact.
//	 {T}, Sacrifice this artifact: You draw two cards and lose 4 life. Then you gain
//	 1 life for each acquired taste counter on this artifact."
//
// Sacrificing the Elixir is a cost, so the second ability reads the counters it
// last had from its departure record (CR 608.2h, Wickersmith's Tools' read), and
// they are the acquired taste counters only. The draw and the loss come first
// and the gain after, as printed (CR 608.2c): the gain happens even if the draw
// emptied the library and lost the game only at the next check.
//
// No simplification.
const acquiredTasteCounter = "acquired taste"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "d331db6a-21ff-4dec-aa6a-e30bf925ca32",
		Name:         "Moth Herb Elixir",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{T}: Put an acquired taste counter on this artifact.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.TapCost(),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.CounterOnThis{Kind: acquiredTasteCounter, N: 1}.Apply(effects.NewContext(g, item))
				},
			},
			{
				Label:   "{T}, Sacrifice this artifact: You draw two cards and lose 4 life. Then you gain 1 life for each acquired taste counter on this artifact.",
				Purpose: game.Purpose{Answers: game.AnswerValue, Draws: 2},
				Cost:    effects.Plus(effects.TapCost(), effects.SacrificeThis()),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					n := 0
					if info, ok := g.LastKnownPermanentForEffect(item.SourceCardID); ok {
						n = info.Counters[acquiredTasteCounter]
					}
					if err := (effects.DrawCards{N: 2}).Apply(ctx); err != nil {
						return err
					}
					if err := g.ChangePlayerLifeForEffect(item.SourceCardID, ctx.Controller(), -4); err != nil {
						return err
					}
					if n <= 0 {
						return nil
					}
					return effects.GainLife{Player: ctx.Controller(), Amount: n}.Apply(ctx)
				},
			},
		},
	})
}
