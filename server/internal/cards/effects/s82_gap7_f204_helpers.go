package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f204_helpers.go — GAP7 batch f204 (#6479).

// instantOrSorceryCardLeftYourGraveyard is "an instant or sorcery card leaves
// your graveyard", asked of the card as it was in the graveyard (CR 603.10a,
// WasCardInAGraveyard).
func instantOrSorceryCardLeftYourGraveyard(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	c, ok := CardThatLeftYourGraveyard(ev, source, g)
	return ok && WasCardInAGraveyard(c, func(c game.Card) bool { return c.IsInstant() || c.IsSorcery() })
}

// WheneverInstantsOrSorceriesLeaveYourGraveyard is "Whenever one or more instant
// and/or sorcery cards leave your graveyard" (Diabolic Formula): once per batch
// of cards leaving together.
func WheneverInstantsOrSorceriesLeaveYourGraveyard(label string, effect Effect) game.TriggeredAbility {
	return OncePerBatch(OnAny(LeftGraveyardEvents, instantOrSorceryCardLeftYourGraveyard, label, effect))
}

// GreatestManaValueLeavingYourGraveyardInBatch is "the greatest mana value among
// those cards": the instant and sorcery cards of `you` that left a graveyard in
// the same batch as the trigger's event, as they last were (their mana value is
// read where they went). A trigger whose event carries no batch counts its own
// card alone.
func GreatestManaValueLeavingYourGraveyardInBatch(ctx *Context) int {
	tc := ctx.Trigger()
	g := ctx.Game
	you := &game.Card{Controller: ctx.Controller()}
	best := 0
	read := func(ev game.Event) {
		c, ok := CardThatLeftYourGraveyard(ev, you, g)
		if !ok || !WasCardInAGraveyard(c, func(c game.Card) bool { return c.IsInstant() || c.IsSorcery() }) {
			return
		}
		if mv, _ := c.ParsedManaValue(); mv > best {
			best = mv
		}
	}
	if tc.Event.Batch == 0 {
		read(tc.Event)
		return best
	}
	for _, ev := range g.EventsThisTurn() {
		if ev.Batch == tc.Event.Batch {
			read(ev)
		}
	}
	return best
}
