package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Meld Hound — Legendary Creature — Dog {3}{U}{B}{R}, 4/4 (Unknown
// Event, S8-18, #6479):
//
//	"Whenever you cast a creature spell, exile cards from the top of your
//	 library until you exile a creature card. It melds with that spell. You
//	 may give the combined creature spell a new name. (The combined creature
//	 spell has the abilities and creature types of both creatures, their
//	 combined powers and toughnesses, and so on.)"
//
// The exiled creature card is combined into the spell on the stack
// (game.CombineIntoSpellForEffect, game/combined.go): one creature spell with
// both cards' power and toughness added, both mana costs, every type and
// both text boxes, which resolves into one combined creature and separates
// into its cards if it is countered or later leaves the battlefield. A spell
// that has left the stack by the time the trigger resolves takes nothing in,
// and the card stays exiled. The new name is a free-text card-name prompt
// after a yes; it is the combined spell's only name from then on.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4ebbb36e-a6d9-4f6b-aeb6-6a7d0de9fa4e",
		Name:         "The Meld Hound",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.Creature(), "The Meld Hound — exile cards from the top of your library until you exile a creature card; it melds with that spell",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					spell := ctx.Trigger().Event.CardID
					_, hits, err := g.ExileUntilHitsForEffect(item.Controller, 1, func(c game.Card) bool { return c.IsCreature() })
					if err != nil || len(hits) == 0 {
						return err
					}
					if !g.CombineIntoSpellForEffect(spell, hits[0]) {
						return nil
					}
					_, err = g.QueueConfirmKeyedForEffect(game.ConfirmPrompt{
						Chooser:      item.Controller,
						Source:       ctx.Source(),
						Question:     "The Meld Hound — give the combined creature spell a new name?",
						AcceptLabel:  "Name it",
						DeclineLabel: "Keep its names",
					}, meldHoundRename, []uuid.UUID{spell})
					return err
				}),
		},
	})
}

// meldHoundRename is the yes: a card-name prompt whose answer becomes the
// combined spell's name. Carry is the spell. An on-disk key: never renamed,
// never reused.
var meldHoundRename = game.RegisterConfirmThen("confirm/the-meld-hound-new-name", func(g *game.Game, r game.ConfirmAnswer) error {
	if !r.Accepted || len(r.Carry) != 1 {
		return nil
	}
	g.QueueCardNameChoiceKeyedForEffect(r.Chooser, r.Source, "The Meld Hound — the combined creature spell's new name",
		game.KeyedTail{Ref: meldHoundNamed, Carry: r.Carry})
	return nil
})

// meldHoundNamed renames the spell. An on-disk key: never renamed, never
// reused.
var meldHoundNamed = game.RegisterTail("card-name/the-meld-hound-new-name", func(g *game.Game, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 1 {
		g.RenameCombinedSpellForEffect(o.Tail.Carry[0], o.Tail.Word)
	}
	return nil
})
