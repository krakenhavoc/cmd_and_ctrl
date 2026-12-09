package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Graphic Violence — Instant {2}{G} (Unhinged):
//
//	"All creatures with art by the artist of your choice get +2/+2 and gain
//	 trample until end of turn."
//
// S82 seam S8-35 (#6479, Q17 (a)): the artist is chosen from the card
// database's illustrators as the spell resolves, and the affected
// creatures (any controller's) are fixed then (CR 611.2c). A token or a
// copy has no printing, so art by no one.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2fc1d037-d371-4936-bc82-0b72897fa77f",
		Name:         "Graphic Violence",
		Purpose:      game.Purpose{Answers: game.AnswerPump | game.AnswerCombatGrant},
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			effects.ChooseArtistThen(ctx, "Graphic Violence — choose an artist", ctx.ItemTail(graphicViolenceArtistChosen))
			return nil
		},
	})
}

// graphicViolenceArtistChosen pumps the creatures with art by the chosen
// artist. An on-disk key: never renamed, never reused.
var graphicViolenceArtistChosen = effects.CardTail("then/graphic-violence-artist-chosen", func(ctx *effects.Context, o game.TailOutcome) error {
	if o.Tail.Word == "" {
		return nil
	}
	ids := effects.PermanentsWithArtBy(ctx.Game, o.Tail.Word, (*game.Card).IsCreature)
	for _, id := range ids {
		if err := (effects.BoostUntilEOT{Target: id, Power: 2, Toughness: 2, Label: "Graphic Violence — +2/+2"}).Apply(ctx); err != nil {
			return err
		}
	}
	for _, id := range ids {
		if err := (effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"trample"}, Label: "Graphic Violence — trample"}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})
