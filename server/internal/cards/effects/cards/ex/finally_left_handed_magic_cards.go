package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Finally! Left-Handed Magic Cards — Plane — Secret Lair (Secret Lair planes,
// S82 gap8 g003, #6479):
//
//	"Each creature's base power is equal to its printed toughness.
//	 Each creature's base toughness is equal to its printed power.
//	 Whenever chaos ensues, draw a card from the bottom of your library."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. The two statics
// are layer 7b effects over every creature on the battlefield, whoever controls
// it, read from the face-up plane: a creature's PRINTED power and toughness are
// the card's own numbers, not what an effect made them (a copy effect's, a
// counter's, an anthem's), so a Clone is judged by the Clone card and a token by
// the characteristics it was created with (a token copy by the values it copied).
// Counters and later layer 7c effects still apply on top. A printed `*` is the
// number the engine holds for it (0). The chaos ability is one draw from the
// bottom of the planar controller's library (game.DrawFromBottomForEffect),
// replacements and draw triggers as for any draw.
//
// No simplification.
func init() {
	creature := func(target *game.Card, _ *game.Game, _ *game.Card) bool { return target.IsCreature() }
	effects.Register(effects.Spec{
		OracleID:     "9befbb7e-a44d-448a-802f-5a0cfa616d91",
		Name:         "Finally! Left-Handed Magic Cards",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			{
				Layer: game.Layer7PT, SubLayer: game.SubLayer7B_Set,
				Label:     "Each creature's base power is equal to its printed toughness.",
				AppliesTo: creature,
				Apply: func(c *game.Characteristic, target *game.Card, _ *game.Game, _ *game.Card) {
					_, toughness := printedPowerAndToughness(target)
					c.Power = toughness
				},
			},
			{
				Layer: game.Layer7PT, SubLayer: game.SubLayer7B_Set,
				Label:     "Each creature's base toughness is equal to its printed power.",
				AppliesTo: creature,
				Apply: func(c *game.Characteristic, target *game.Card, _ *game.Game, _ *game.Card) {
					power, _ := printedPowerAndToughness(target)
					c.Toughness = power
				},
			},
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Finally! Left-Handed Magic Cards — draw a card from the bottom of your library",
				func(g *game.Game, item *game.StackItem) error {
					return g.DrawFromBottomForEffect(item.SourceCardID, item.Controller)
				}),
		},
	})
}

// printedPowerAndToughness is a creature's printed power and toughness: the
// values its card carries before any effect, which for a permanent that a
// copy effect overwrote are the card's own (Card.PrintedSelf) and for a token
// are the characteristics it was made with.
func printedPowerAndToughness(c *game.Card) (power, toughness int) {
	if c.PrintedSelf != nil && !c.IsToken() {
		return c.PrintedSelf.Power, c.PrintedSelf.Toughness
	}
	return c.Power, c.Toughness
}
