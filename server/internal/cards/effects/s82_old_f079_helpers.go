package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// F079ShadeToken is Throw Shade's 1/1 black and red Shade creature token with
// haste and "{B}: This token gets +1/+1 until end of turn."
func F079ShadeToken() game.Card { return TokenFromCatalog(printedF079ShadeToken) }

// printedF079ShadeToken is the token as PRINTED — the ability included,
// registered in TokenTemplates. No printed token card is in the dump; the key
// is the slug, an on-disk identity that is never renamed.
func printedF079ShadeToken() TokenTemplate {
	return TokenTemplate{
		Slug: "shade-black-red",
		Card: game.Card{
			Name:      "Shade",
			TypeLine:  "Token Creature — Shade",
			Power:     1,
			Toughness: 1,
			Colors:    []string{"B", "R"},
			Keywords:  []string{"haste"},
		},
		Text: "Haste\n{B}: This token gets +1/+1 until end of turn.",
		Activated: []game.ActivatedAbilityShape{{
			Label:   "{B}: This token gets +1/+1 until end of turn.",
			Cost:    game.AbilityCost{Mana: "{B}"},
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Effect:  ThisGetsUntilEndOfTurn(1, 1, "Shade — +1/+1 until end of turn"),
		}},
	}
}

// LandCardPutIntoAGraveyard is "a land card is put into a graveyard from
// anywhere" as an event condition (Centaur Vinecrasher, Tragda, the Burner):
// the move's destination is a graveyard it did not come from, and the card is a
// land card (never a token, which is not a card). Watch EventZoneMove,
// EventMill and EventDiscardCard: a mill and a discard emit their own events
// instead of a zone move.
func LandCardPutIntoAGraveyard(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.NewZone != game.ZoneGraveyard || ev.OldZone == game.ZoneGraveyard || ev.CardID == uuid.Nil {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsLand() && !c.IsToken()
}
