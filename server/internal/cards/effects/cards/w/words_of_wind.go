package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Words of Wind — Enchantment {2}{U} (Onslaught, #5610):
//
//	"{1}: The next time you would draw a card this turn, each player returns a
//	 permanent they control to its owner's hand instead."
//
// Words of Worship's one-shot draw replacement whose body is Curfew's walk over
// the players in APNAP order: each chooses one permanent they control (not asked
// with exactly one, nothing with none), and the chosen permanents return
// together after the last choice (CR 608.2e). The replaced draw's handle rides
// the carry and is finished after the return.
//
// No simplification.
func init() {
	wordsOfWindPicked = effects.RegisterPermanentsPick("prompt-run/old-d055-words-of-wind-return", effects.PermanentsDef{
		ThenRun: func(ctx *effects.Context, picked game.PromptedPicks, r game.RunDone) error {
			lists := effects.UnpackIDLists(r.Carry)
			var rest, chosen, handle []uuid.UUID
			if len(lists) > 0 {
				rest = lists[0]
			}
			if len(lists) > 1 {
				chosen = lists[1]
			}
			if len(lists) > 2 {
				handle = lists[2]
			}
			return wordsOfWindAskNext(ctx, rest, append(chosen, picked.Cards()...), handle)
		},
	})
	effects.Register(effects.Spec{
		OracleID:     "523d3e3d-8fdf-44f8-868d-7b00995e4577",
		Name:         "Words of Wind",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.OldD055WordsAbility("each player returns a permanent they control to its owner's hand", wordsOfWindBody)},
	})
}

// wordsOfWindBody is the replacement's body. An on-disk key.
var wordsOfWindBody = game.RegisterNextDrawBody("old-d055/words-of-wind", func(g *game.Game, drawer, source uuid.UUID, _ int, done game.DrawDone) error {
	return wordsOfWindAskNext(effects.KeyedContext(g, drawer, source), effects.ApnapPlayers(g), nil, []uuid.UUID{done.Park(g)})
})

// wordsOfWindPicked is one player's pick answered: the next player is asked,
// or the chosen permanents return together. Set in init because the answer asks
// the next player, which names the key again. An on-disk key.
var wordsOfWindPicked effects.PermanentsThen

// wordsOfWindAskNext picks for the first player in `order` who has a real
// choice, carrying the players still to ask, the permanents picked so far and
// the replaced draw's handle.
func wordsOfWindAskNext(ctx *effects.Context, order, chosen, handle []uuid.UUID) error {
	g := ctx.Game
	for i, p := range order {
		mine, _, _ := effects.OldD055OwnPermanentCandidates(g, p)
		switch len(mine) {
		case 0:
			continue
		case 1:
			chosen = append(chosen, mine[0])
			continue
		}
		return effects.ChoosePermanents{
			Player:     p,
			Of:         []uuid.UUID{p},
			Question:   "Words of Wind — return a permanent you control to its owner's hand",
			Candidates: effects.OldD055OwnPermanentCandidates,
			Keyed:      wordsOfWindPicked,
			Carry:      effects.PackIDLists(order[i+1:], chosen, handle),
		}.Apply(ctx)
	}
	if err := (effects.ReturnAllToHand{Cards: chosen}).Apply(ctx); err != nil {
		return err
	}
	return effects.OldD055FinishParkedDraw(g, effects.PackIDLists(nil, nil, handle))
}
