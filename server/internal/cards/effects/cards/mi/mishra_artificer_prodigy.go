package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mishra, Artificer Prodigy — Legendary Creature — Human Artificer
// {1}{U}{B}{R}, 4/4 (Time Spiral, #5596):
//
//	"Whenever you cast an artifact spell, you may search your graveyard, hand,
//	 and/or library for a card with the same name as that spell and put it onto
//	 the battlefield. If you search your library this way, shuffle."
//
// A may-trigger on your artifact spells (Battery Bearer's cast watch). The name
// is read off the spell that was cast; the search is Say Its Name's three-zone
// and/or search, which shuffles the library only if it was searched. The spell
// itself is on the stack, so it is never a find. A name is a stated quality, so
// the search may come up empty (CR 701.23b).
//
// No simplification.
func init() {
	t := effects.WheneverYouCast(effects.Artifact(), "Mishra, Artificer Prodigy — you may search your graveyard, hand, and/or library for a card with the same name as that spell and put it onto the battlefield",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			spell, ok := g.LookupCardForEffect(ctx.Trigger().Event.CardID)
			if !ok {
				return nil
			}
			name := spell.Name
			return effects.SearchLibrary{
				Player:        item.Controller,
				Predicate:     func(c game.Card) bool { return c.Name == name },
				Dest:          game.ZoneBattlefield,
				Limit:         1,
				Shuffle:       true,
				AlsoGraveyard: true,
				AlsoHand:      true,
				Reason:        "Mishra, Artificer Prodigy — a card named " + name + " from your graveyard, hand or library",
			}.Apply(ctx)
		})
	t.OptionalPrompt = &game.TriggerOptionalPrompt{Question: "Mishra, Artificer Prodigy — search for a card with the same name as the artifact spell?"}
	effects.Register(effects.Spec{
		OracleID:     "b38adaac-3714-4348-9fec-cb2e2ad518b1",
		Name:         "Mishra, Artificer Prodigy",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{t},
	})
}
