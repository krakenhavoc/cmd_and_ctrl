package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam11_04_helpers.go is the card side of S82 seam S11-04 (#6479):
// "<permanent>'s artist becomes the artist of your choice until end of
// turn" and "<permanent>'s expansion symbol becomes the symbol of your
// choice until end of turn" (Brushstroke Paintermage, Greater Morphling).
// The choice is the S8-35 word prompt over a closed vocabulary (the
// artists, or the sets, the card database knows), asked as the ability
// resolves (CR 608.2d); the answer is laid over the permanent's printing
// by game.SetPrintingOverrideForEffect, which the turn-end sweep clears.

// ChooseSetThen asks the effect's controller to choose a Magic set (an
// expansion symbol) as the effect resolves and runs `then` with the set's
// label (game.SetChoiceLabel) as its Word.
func ChooseSetThen(ctx *Context, reason string, then game.KeyedTail) {
	ctx.Game.QueueWordPromptForEffect(game.WordPrompt{
		Chooser: ctx.Controller(), Source: ctx.Source(), Reason: reason,
		Vocabulary: game.WordVocabularySet, Then: then,
	})
}

// ArtistBecomesChosenUntilEOT is "<permanent>'s artist becomes the artist
// of your choice until end of turn" for the permanent `id`: the artist is
// asked now, and a permanent that has left by the answer is not changed.
func ArtistBecomesChosenUntilEOT(ctx *Context, id uuid.UUID, name string) {
	ChooseArtistThen(ctx, name+" — choose an artist", WithCarry(ctx.ItemTail(artistBecomesChosen), id))
}

// SymbolBecomesChosenUntilEOT is "<permanent>'s expansion symbol becomes
// the symbol of your choice until end of turn" for the permanent `id`.
func SymbolBecomesChosenUntilEOT(ctx *Context, id uuid.UUID, name string) {
	ChooseSetThen(ctx, name+" — choose an expansion symbol", WithCarry(ctx.ItemTail(symbolBecomesChosen), id))
}

// artistBecomesChosen credits the carried permanent's art to the chosen
// artist until end of turn. An on-disk key: never renamed, never reused.
var artistBecomesChosen = CardTail("then/s11-04-artist-becomes-chosen", func(ctx *Context, o game.TailOutcome) error {
	if o.Tail.Word == "" {
		return nil
	}
	ctx.Game.SetPrintingOverrideForEffect(TailCarry0(o), game.PrintingOverride{Artist: o.Tail.Word})
	return nil
})

// symbolBecomesChosen gives the carried permanent the chosen set's
// expansion symbol until end of turn. An on-disk key.
var symbolBecomesChosen = CardTail("then/s11-04-symbol-becomes-chosen", func(ctx *Context, o game.TailOutcome) error {
	code, name, ok := game.ParseSetChoice(o.Tail.Word)
	if !ok {
		return nil
	}
	ctx.Game.SetPrintingOverrideForEffect(TailCarry0(o), game.PrintingOverride{SetCode: code, SetName: name})
	return nil
})
