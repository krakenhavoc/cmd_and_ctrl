package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Standard Procedure — Instant, no mana cost (Unfinity, S82 GAP10 seam
// S10-16, owner answer Q27, #6479):
//
//	"{1}, Reveal Standard Procedure from your hand: Choose an instant or
//	 sorcery card with mana value 3 or less currently legal in the Standard
//	 format. Standard Procedure becomes that card until end of turn."
//
// Built on the owner's Q27 reading (docs/rulings/un-readings.md): it is cast
// as the chosen card (its mana cost, text and types) and stays that card on
// the stack until end of turn or until it leaves the stack; "currently legal
// in Standard" is Scryfall's standard legality at the catalog's last
// refresh.
//
// The ability is activated from the hand (Zones) for {1} and the reveal of
// the card itself (RevealThis). As it resolves the controller chooses a card
// name from the closed list of catalog instant and sorcery cards with mana
// value 3 or less legal in Standard; the card in hand then becomes that card
// until end of turn (game.BecomeCatalogCardUntilEndOfTurnForEffect, the
// S8-25 cast-as object made by an effect). A Standard Procedure that left
// the hand meanwhile is a new object and becomes nothing.
func init() {
	effects.Register(effects.Spec{
		OracleID:        StandardProcedureOracleID,
		Name:            "Standard Procedure",
		Purpose:         game.Purpose{Answers: game.AnswerRemove},
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats:         []string{standardProcedureReading},
		Activated: []effects.ActivatedAbility{{
			Label: "{1}, Reveal Standard Procedure from your hand: Choose an instant or sorcery card with mana value 3 or less currently legal in the Standard format. Standard Procedure becomes that card until end of turn.",
			// It answers nothing as it resolves: it only changes the card in
			// hand, which is then cast as an ordinary spell (ADR 0142).
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Zones:   []game.ZoneKind{game.ZoneHand},
			Cost:    effects.Plus(effects.ManaCost("{1}"), game.AbilityCost{RevealThis: true}),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				g.QueueCatalogCardNameChoiceKeyedForEffect(ctx.Controller(), ctx.Source(),
					"Standard Procedure — choose an instant or sorcery card with mana value 3 or less legal in Standard",
					game.CatalogCardNamesForEffect(standardProcedureFilter), ctx.ItemTail(standardProcedureChosen))
				return nil
			},
		}},
	})
}

// StandardProcedureOracleID is the card's oracle_id.
const StandardProcedureOracleID = "1d22a744-ce18-4612-8de7-1d914d9ba679"

// standardProcedureReading is the owner's Q27 reading, as the card's caveat.
const standardProcedureReading = "Read as the owner ruled: it is cast as the chosen card and stays that card on the stack until end of turn, and Standard legality is Scryfall's at the catalog's last refresh."

// standardProcedureFilter is "an instant or sorcery card with mana value 3
// or less currently legal in the Standard format".
var standardProcedureFilter = game.CatalogCardFilter{
	AnyCardType:          []string{"instant", "sorcery"},
	LessThanManaValue:    4,
	HasLessThanManaValue: true,
	LegalIn:              []string{"standard"},
}

// standardProcedureChosen makes the revealed card the chosen card until end
// of turn. An on-disk key.
var standardProcedureChosen = effects.CardTail("card-name/standard-procedure-becomes", func(ctx *effects.Context, o game.TailOutcome) error {
	t, ok := effects.CatalogTemplateNamed(o.Tail.Word, standardProcedureFilter)
	if !ok {
		return nil
	}
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	ctx.Game.BecomeCatalogCardUntilEndOfTurnForEffect(ref, t)
	return nil
})
