package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Diviner's Wand — Kindred Artifact — Wizard Equipment {3} (Morningtide, #5592):
//
//	"Equipped creature has "Whenever you draw a card, this creature gets +1/+1
//	 and gains flying until end of turn" and "{4}: Draw a card."
//	 Whenever a Wizard creature enters, you may attach this Equipment to it.
//	 Equip {3}"
//
// Two ADR 0093 grants (Wolfhunter's Quiver's shape): the draw trigger is the
// equipped creature's own, so the pump is that creature's and does nothing once
// it has left the battlefield, and the {4} draw is its own activated ability.
// The attach trigger is Stormrider Rig's with the Wizard test, for a Wizard of
// any player.
//
// No simplification.
func init() {
	const (
		drawKey = "diviners-wand/draw-pump"
		cardKey = "diviners-wand/draw-card"
		pump    = "Whenever you draw a card, this creature gets +1/+1 and gains flying until end of turn."
		draw    = "{4}: Draw a card."
	)
	effects.Register(effects.Spec{
		OracleID:     "c08ce0ec-e3fc-4fc3-a7b0-ce8e8fd079c0",
		Name:         "Diviner's Wand",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{
			{
				Key: drawKey,
				Triggered: []game.TriggeredAbility{effects.WheneverYouDraw("Diviner's Wand — this creature gets +1/+1 and gains flying until end of turn",
					effects.ThisCreatureUntilEOT("Diviner's Wand — +1/+1 and flying", 1, 1, "flying"))},
				Text: pump,
			},
			{
				Key: cardKey,
				Activated: []effects.ActivatedAbility{{
					Label:   draw,
					Purpose: game.Purpose{Draws: 1, Answers: game.AnswerValue},
					Cost:    effects.ManaCost("{4}"),
					Effect: func(g *game.Game, item *game.StackItem) error {
						return effects.DrawCards{N: 1}.Apply(effects.NewContext(g, item))
					},
				}},
				Text: draw,
			},
		},
		Static:    []game.StaticAbility{effects.GrantAbilitiesToAttached(drawKey, cardKey)},
		Triggered: []game.TriggeredAbility{effects.OldD057AttachToAnEnteringSubtype("Diviner's Wand", "Wizard")},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{3}")},
	})
}
