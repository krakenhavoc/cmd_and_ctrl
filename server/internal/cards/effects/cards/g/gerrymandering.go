package cardsg

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gerrymandering — Sorcery {2}{G} (Unglued, gap7 f047, #6479):
//
//	"Exile all lands. Give each player a number of those cards chosen at
//	 random equal to the number of those cards the player controlled. Each
//	 player returns those cards to the battlefield under their control."
//
// The lands are exiled in one event; the cards that reached exile (a token
// land ceases to exist and is no card, CR 111.7) are counted by who
// controlled each as it left (last-known information, CR 608.2h). Each player
// in turn order from the caster is dealt that many of the remaining cards at
// random, then each puts theirs onto the battlefield under their control. A
// card another player owns enters under its new controller and stays its
// owner's (CR 108.3).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "15232fee-094f-4a6b-9511-c8e2e7a8c520",
		Name:         "Gerrymandering",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ExileAllMatching{Match: effects.Land(), ThenTail: ctx.ItemTail(gerrymanderingDeal)}.Apply(ctx)
		},
	})
}

// gerrymanderingDeal deals the exiled land cards back at random. An on-disk
// key: never renamed, never reused.
var gerrymanderingDeal = effects.MassTail("mass/gerrymandering-deal", func(ctx *effects.Context, swept []game.Card, _ int) error {
	counts := map[uuid.UUID]int{}
	var pool []uuid.UUID
	for _, c := range swept {
		if c.IsToken() {
			continue
		}
		counts[c.Controller]++
		pool = append(pool, c.InstanceID)
	}
	for _, id := range effects.SeatsFromController(ctx.Game, ctx.Controller()) {
		n := min(counts[id], len(pool))
		if n <= 0 {
			continue
		}
		picked := effects.RandomPick(ctx, slices.Clone(pool), n)
		pool = slices.DeleteFunc(pool, func(x uuid.UUID) bool { return slices.Contains(picked, x) })
		if err := (effects.ReturnFromExileTogether{Targets: picked, Controller: id}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})
