package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fascist Art Director — Creature — Human Horror {1}{W}{W}, 2/2 (Unhinged):
//
//	"{W}{W}: This creature gains protection from the artist of your choice
//	 until end of turn."
//
// S82 seam S8-35 (#6479, Q17 (a)): the artist is chosen from the card
// database's illustrators as the ability resolves, and the protection
// (game.ProtectionQualityArtist) is from every source whose printing
// credits that artist (CR 702.16). A token, a copy and an ability of a
// source with no printing have art by no one. A Director that left the
// battlefield and came back is a new object and gains nothing (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c82e07e9-8e91-4f4c-a749-ebe97d9acf73",
		Name:         "Fascist Art Director",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{W}{W}: This creature gains protection from the artist of your choice until end of turn.",
			Cost:    effects.ManaCost("{W}{W}"),
			Purpose: game.Purpose{Answers: game.AnswerProtect, SurvivesSourceOnly: true},
			Effect: func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				ctx := effects.NewContext(g, item)
				effects.ChooseArtistThen(ctx, "Fascist Art Director — choose an artist", ctx.ItemTail(fascistArtDirectorArtistChosen))
				return nil
			},
		}},
	})
}

// fascistArtDirectorArtistChosen grants the protection. An on-disk key:
// never renamed, never reused.
var fascistArtDirectorArtistChosen = effects.CardTail("then/fascist-art-director-artist-chosen", func(ctx *effects.Context, o game.TailOutcome) error {
	if o.Tail.Word == "" || !effects.SourceIsStillThisPermanent(ctx.Game, ctx.Item) {
		return nil
	}
	return effects.GrantKeywordUntilEOT{
		Target:   ctx.Source(),
		Keywords: []string{game.ProtectionFromArtist(o.Tail.Word)},
		Label:    "Fascist Art Director — protection from " + o.Tail.Word,
	}.Apply(ctx)
})
