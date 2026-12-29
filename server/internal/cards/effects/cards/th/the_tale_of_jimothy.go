package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Tale of Jimothy — {B}{G} Enchantment — Saga (Unknown Event playtest,
// S82 GAP10 seam S10-03, #6479):
//
//	"(As this Saga enters and after your draw step, add a lore counter.
//	 Sacrifice after III.)
//	 The Tale of Jimothy can be your commander. If it is, Jimothy is also
//	 your commander.
//	 I — Create Jimothy, a legendary 2/1 green Raccoon with "Whenever a card
//	 is put into your graveyard from your library, put a +1/+1 counter on
//	 Jimothy."
//	 II, III — Surveil 1."
//
// "Can be your commander" is deck construction, read from the oracle text
// (deck.isLegalCommander, CR 903.3a). Jimothy is a token the card's own text
// describes in full (S9-01, Q18 (a)). "If it is, Jimothy is also your
// commander" is read as chapter I resolves: when the Tale is its
// controller's commander (the designation, CR 903.3, rides the card in
// every zone, so a Tale that left the battlefield in response still
// answers), the Jimothy it creates is created a commander too
// (game.Card.IsCommander on the template: the S10-03 token commander). It
// stays one for as long as it exists: its combat damage is commander damage
// (CR 903.10a) and "your commander" reads it. A Tale an opponent controls is
// not that player's commander, so the Jimothy they create is not one. A copy
// of Jimothy is not a commander (a token copy takes copiable values only,
// CR 707.2).
//
// Jimothy's trigger is one per card its controller owns that arrives in
// their graveyard from their library, by any route (a mill or a surveil).
//
// No simplification.
func init() {
	const oracle = "80811b65-6476-49d0-8aea-37c4af3de537"
	jimothy := effects.RegisterSelfDefinedToken(oracle, effects.TokenTemplate{
		Slug: "the-tale-of-jimothy-jimothy",
		Card: game.Card{Name: "Jimothy", TypeLine: "Legendary Token Creature — Raccoon", Power: 2, Toughness: 1, Colors: []string{"G"}},
		Text: "Whenever a card is put into your graveyard from your library, put a +1/+1 counter on Jimothy.",
		Triggered: []game.TriggeredAbility{
			effects.GraveyardMovesOnly(effects.OnAny(effects.LibraryToGraveyardKinds, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.CardPutIntoYourGraveyardFromYourLibrary(ev, source, g, nil)
			}, "Jimothy — put a +1/+1 counter on Jimothy", effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1}))),
		},
	})
	surveil := effects.Do(effects.Surveil{N: 1})
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "The Tale of Jimothy",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.ChapterTrigger(1, effects.SagaChapterLabel("The Tale of Jimothy", 1, "create Jimothy, a legendary 2/1 green Raccoon"),
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					tok := ctx.TextToken(jimothy)
					if tale, ok := g.LookupCardForEffect(item.SourceCardID); ok && tale.CommanderForEffect() && tale.CommanderPlayer() == item.Controller {
						tok.IsCommander = true
					}
					return g.CreateTokenForEffect(item.Controller, tok, 1)
				}),
			effects.ChapterTrigger(2, effects.SagaChapterLabel("The Tale of Jimothy", 2, "surveil 1"), surveil),
			effects.ChapterTrigger(3, effects.SagaChapterLabel("The Tale of Jimothy", 3, "surveil 1"), surveil),
		},
	})
}
