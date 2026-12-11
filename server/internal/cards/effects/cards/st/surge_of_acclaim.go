package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Surge of Acclaim — Instant {1}{U} (Alchemy: Aetherdrift, S82 GAP7 batch
// f106, #6479):
//
//	"Choose one. If you have max speed, choose both instead.
//	 • Seek a card with start your engines!
//	 • Seek a nonland card.
//	 Jump-start"
//
// The count is the conditional mode count (OrUpToIf): both bullets when
// the caster has max speed as the spell is cast (CR 601.2b, 702.179e),
// otherwise one. The first seek (seek.go, seam S7-03) is read on the card
// in the library: a card with the keyword "start your engines!". Jump-start
// is the shared alternative cost (cast from the graveyard, discarding a
// card).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "75f77d67-6702-4311-870c-0209d3a687b6",
		Name:             "Surge of Acclaim",
		Completeness:     effects.CompletenessFull,
		Purpose:          game.Purpose{Tutors: 1, Answers: game.AnswerValue},
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.Cmdr2S39JumpStart("{1}{U}")},
		Modes: effects.ChooseOne(
			effects.ModeDoing("Seek a card with start your engines!", nil,
				func(_ *game.StackItem, ctx *effects.Context, _ int) error {
					return effects.Seek{N: 1, Match: func(c game.Card) bool { return game.HasKeyword(&c, effects.StartYourEngines) }}.Apply(ctx)
				}),
			effects.ModeDoing("Seek a nonland card.", nil,
				func(_ *game.StackItem, ctx *effects.Context, _ int) error {
					return effects.Seek{N: 1, Match: effects.SeekNonland}.Apply(ctx)
				}),
		).OrUpToIf(2, effects.YouHaveMaxSpeedForModes),
	})
}
