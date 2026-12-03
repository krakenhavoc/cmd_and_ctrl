package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Assemble the Team — Sorcery {B}{G} (Alchemy: Brothers' War):
//
//	"Search the top third of your library, rounded up, for a card. Put that
//	 card into your hand, then shuffle."
//
// The top ceil(N/3) cards of an N-card library are looked at (only the
// searcher sees them), the caster takes one, and then the whole library is
// shuffled, which hides what was seen. An empty library does nothing but
// shuffle. The card is mandatory: with at least one card in the top third the
// player takes exactly one.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d95997cc-5a80-4551-ad9f-3d6d34b319c5",
		Name:         "Assemble the Team",
		Completeness: effects.CompletenessFull,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			player := ctx.Controller()
			p := ctx.Game.PlayerByIDForEffect(player)
			if p == nil || p.Library == nil {
				return nil
			}
			n := (len(p.Library.Cards) + 2) / 3
			if n == 0 {
				return ctx.Game.ShuffleLibraryForEffect(player)
			}
			return effects.TakeFromLibraryToHand{
				Player: player,
				Cards:  ctx.Game.LookAtTopOfLibraryForEffect(player, n),
				Max:    1,
				Label:  "Assemble the Team — search the top third of your library for a card",
				Key:    effects.OldF092AssembleTheTeamTake,
			}.Apply(ctx)
		},
	})
}
