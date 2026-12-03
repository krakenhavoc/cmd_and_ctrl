package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Time Sidewalk — Sorcery {4}{U}{U}{U}{U} (Mystery Booster 2 playtest, S82
// gap7 f171, #6479):
//
//	"Take an extra turn after this one.
//	 If this card is in your opening hand, you may exile it. If you do,
//	 create four Time Walk token cards and shuffle them into your deck."
//
// The second paragraph is a CR 103.6 opening-hand action
// (ExileFromOpeningHand), asked as the mulligans end. The Time Walks are
// token cards (S7-11, game/token_card.go): cards in the library, drawn and
// cast like any Time Walk.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f3b10d09-50d5-4c79-9dff-6c194ac119f1",
		Name:         "Time Sidewalk",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{ExtraTurns: 1},
		OpeningHand:  effects.ExileFromOpeningHand(timeSidewalkExiled),
		OnResolve:    effects.YouTakeAnExtraTurn,
	})
	effects.CheckTokenCards("Time Sidewalk", timeSidewalkWalks)
}

var timeSidewalkWalks = effects.CreateTokenCards{Name: "Time Walk", N: 4, Zone: game.ZoneLibrary, Shuffle: true}

// timeSidewalkExiled is "If you do, create four Time Walk token cards and
// shuffle them into your deck": only once the card is in exile. An
// on-disk key.
var timeSidewalkExiled = effects.CardTail("s82-gap7-f171/time-sidewalk-exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if z := ctx.Game.FindCardZoneForEffect(id); id == ctx.Source() && z != nil && z.Kind == game.ZoneExile {
			return timeSidewalkWalks.Apply(ctx)
		}
	}
	return nil
})
