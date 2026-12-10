package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// _____ — Creature — Shapeshifter {1}{U}, 1/1 (Unhinged, S82 GAP12, #6479):
//
//	"{1}: This card's name becomes the card name of your choice. Activate
//	 anywhere, anytime."
//
// "Anywhere" is every zone the card can be in: the battlefield, a hand, a
// library, a graveyard, exile, the command zone and the stack (CR 113.6: an
// ability works where it says it does). "Anytime" is the row's AnyTime bit
// (game/any_time_activation.go): it needs no priority, and its activator
// receives priority afterwards (CR 117.3c). Off the battlefield and the stack
// the card has no controller, so its owner activates it (CR 108.4); a card
// in a hand or a library is revealed as it is (CR 602.2a). It is an ordinary
// activated ability otherwise: it uses the stack, and split second stops it
// (CR 702.61a).
//
// "The card name of your choice" is a name in the Oracle card reference (CR
// 201.4), chosen as the ability resolves and checked against the card
// database. "This card's name becomes" it: the change belongs to the CARD,
// in every zone and through every zone change, so it is a perpetual name
// change (game/perpetual_name.go): layer 3 (CR 612.8), it has only that
// name, and a later activation replaces it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4e536142-4ebe-4062-887b-5dd123c41d39",
		Name:         "_____",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}: This card's name becomes the card name of your choice. Activate anywhere, anytime.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.ManaCost("{1}"),
			Zones:   BlankEveryZone(),
			AnyTime: true,
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				g.QueueCardNamePromptKeyedForEffect(game.CardNamePrompt{
					Chooser:        ctx.Controller(),
					Source:         ctx.Source(),
					Reason:         "_____ — choose a card name; this card's name becomes it",
					OracleCardName: true,
				}, ctx.ItemTail(blankNamed))
				return nil
			},
		}},
	})
}

// BlankEveryZone is "anywhere": every zone of the game a card can be in.
func BlankEveryZone() []game.ZoneKind {
	return []game.ZoneKind{
		game.ZoneBattlefield, game.ZoneHand, game.ZoneLibrary, game.ZoneGraveyard,
		game.ZoneExile, game.ZoneCommand, game.ZoneStack,
	}
}

// blankNamed is "this card's name becomes" the chosen name: keyed. The card
// is found wherever it is now.
var blankNamed = effects.CardTail("card-name/s82-gap12-blank", func(ctx *effects.Context, o game.TailOutcome) error {
	return ctx.Game.PerpetuallyModifyForEffect(ctx.Source(), "_____", game.SetNameMod(o.Tail.Word))
})
