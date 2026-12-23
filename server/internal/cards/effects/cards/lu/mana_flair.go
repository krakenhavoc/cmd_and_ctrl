package cardslu

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mana Flair — Instant {1}{R} (Unhinged):
//
//	"Add {R} for each nonland permanent with art by the artist of your
//	 choice."
//
// S82 seam S8-35 (#6479, Q17 (a)): the artist is chosen from the card
// database's illustrators as the spell resolves, and every nonland
// permanent on the battlefield (any controller's) with art by them is
// counted then. A token or a copy has no printing, so art by no one. A
// spell that adds mana is not a mana ability (CR 605.1a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e7144395-a68e-4e8b-9daa-a8eeb01f876a",
		Name:         "Mana Flair",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue, ManaOnly: true},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			effects.ChooseArtistThen(ctx, "Mana Flair — choose an artist", ctx.ItemTail(manaFlairArtistChosen))
			return nil
		},
	})
}

// manaFlairArtistChosen adds the mana. An on-disk key.
var manaFlairArtistChosen = effects.CardTail("then/mana-flair-artist-chosen", func(ctx *effects.Context, o game.TailOutcome) error {
	if o.Tail.Word == "" {
		return nil
	}
	n := len(effects.PermanentsWithArtBy(ctx.Game, o.Tail.Word, func(c *game.Card) bool { return !c.IsLand() }))
	if n == 0 {
		return nil
	}
	return ctx.Game.AddManaForEffect(ctx.Controller(), ctx.Source(), strings.Repeat("{R}", n))
})
