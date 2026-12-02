package cardsst

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Strongarm Tactics — Sorcery {1}{B} (Onslaught, S82, #5610):
//
//	"Each player discards a card. Then each player who didn't discard a
//	 creature card this way loses 4 life."
//
// Creeping Dread's fan-out: every player with a hand is asked to discard in
// turn order, and once the last discard has landed the continuation looks at
// the cards as they sit in the graveyards. Every player still in the game
// who did not discard a creature card loses 4 life, a player with an empty
// hand included (CR 701.9b: they discarded nothing). The spell is the run's
// carry, for the life loss's source.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "04ec6f72-8b7e-487b-b075-84276cd6ecfd",
		Name:         "Strongarm Tactics",
		Completeness: effects.CompletenessFull,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return ctx.Game.EachPlayerDiscardsThenKeyedForEffect(uuid.Nil,
				game.DiscardPrompt{Source: item.SourceCardID, N: 1, Question: "Strongarm Tactics — discard a card"},
				strongarmTacticsLoseLife, []uuid.UUID{item.SourceCardID})
		},
	})
}

// strongarmTacticsLoseLife is "each player who didn't discard a creature card
// this way loses 4 life". An on-disk key: never renamed, never reused.
var strongarmTacticsLoseLife = game.RegisterPromptRunThen("prompt-run/s82-old-d052-strongarm-tactics-lose-life", func(g *game.Game, r game.RunDone) error {
	var source uuid.UUID
	if len(r.Carry) > 0 {
		source = r.Carry[0]
	}
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		discardedCreature := false
		for _, id := range r.Discards().By(p.ID) {
			if c, ok := g.LookupCardForEffect(id); ok && c.HasCardType("creature") {
				discardedCreature = true
			}
		}
		if discardedCreature {
			continue
		}
		if err := g.ChangePlayerLifeForEffect(source, p.ID, -4); err != nil {
			return err
		}
	}
	return nil
})
