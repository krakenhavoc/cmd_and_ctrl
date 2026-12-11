package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Framed! — Instant {1}{U} (Unhinged):
//
//	"Choose an artist. Tap all untapped permanents with art by that artist
//	 or untap all tapped permanents with art by that artist."
//
// S82 seam S8-35 (#6479, Q17 (a)): the artist is chosen from the card
// database's illustrators, then which of the two the spell does; the
// permanents (any controller's) are the ones with art by that artist as
// the choice is made (CR 611.2c). A token or a copy has no printing, so
// art by no one.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e7ff05e7-f5ce-4bfd-9d2f-71883032752b",
		Name:         "Framed!",
		Purpose:      game.Purpose{Answers: game.AnswerRestrict},
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			effects.ChooseArtistThen(ctx, "Framed! — choose an artist", ctx.ItemTail(framedArtistChosen))
			return nil
		},
	})
}

// framedArtistChosen asks tap or untap. An on-disk key: never renamed,
// never reused.
var framedArtistChosen = effects.CardTail("then/framed-artist-chosen", func(ctx *effects.Context, o game.TailOutcome) error {
	if o.Tail.Word == "" {
		return nil
	}
	return effects.PickOption{
		Question: "Framed! — tap or untap the permanents with art by " + o.Tail.Word,
		Options: []game.ChoiceOption{
			{Label: "Tap all untapped permanents with art by " + o.Tail.Word},
			{Label: "Untap all tapped permanents with art by " + o.Tail.Word},
		},
		ThenKey: framedTapOrUntap,
		Words:   []string{o.Tail.Word},
	}.Apply(ctx)
})

// framedTapOrUntap taps or untaps them. An on-disk key.
var framedTapOrUntap = effects.OptionPickThen("option-pick/framed-tap-or-untap", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Index < 0 || len(r.Words) == 0 {
		return nil
	}
	tap := r.Index == 0
	for _, id := range effects.PermanentsWithArtBy(ctx.Game, r.Words[0], func(c *game.Card) bool { return c.Tapped != tap }) {
		var err error
		if tap {
			err = ctx.Game.TapTargetForEffect(id)
		} else {
			err = ctx.Game.UntapTargetForEffect(id)
		}
		if err != nil {
			return err
		}
	}
	return nil
})
