package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Recall — Sorcery {X}{X}{U} (Legends, S82 OLD batch 883, #5639):
//
//	"Discard X cards, then return a card from your graveyard to your hand for
//	 each card discarded this way. Exile Recall."
//
// The caster picks X cards to discard as the spell resolves (a smaller hand
// discards all of it, CR 701.9b), and then picks as many cards from their
// graveyard, the discarded ones among them, to return. Recall is exiled in place
// of going to the graveyard, so it is never a card to return.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4158f397-4ee4-4f53-90f2-3b64bfe4f9b8",
		Name:         "Recall",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.OldB883Recall(item, ctx, ctx.X())
		},
	})
}
