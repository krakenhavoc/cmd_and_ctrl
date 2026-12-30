package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wayward Angel — Creature — Angel Horror {4}{W}{W}, 4/4 (Odyssey, #5613):
//
//	"Flying, vigilance
//	 Threshold — As long as there are seven or more cards in your graveyard, this
//	 creature gets +3/+3, is black, has trample, and has "At the beginning of your
//	 upkeep, sacrifice a creature.""
//
// Printed flying and vigilance. The threshold statics read the graveyard live on
// every recompute: +3/+3 (layer 7c), black in place of white (layer 5) and
// trample (layer 6). The upkeep trigger exists only while threshold holds: it
// fires at the beginning of your upkeep when the graveyard holds seven or more
// cards, and its controller sacrifices a creature of their choice, the Angel
// included.
//
// No simplification.
func init() {
	const label = "Wayward Angel — sacrifice a creature"
	effects.Register(effects.Spec{
		OracleID:        "bf169a7a-e3cf-44b2-83eb-c2597bcf22d9",
		Name:            "Wayward Angel",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "vigilance"},
		Static: effects.OnePrintedEffect("Threshold — As long as there are seven or more cards in your graveyard, this creature gets +3/+3, is black, has trample, and has \"At the beginning of your upkeep, sacrifice a creature.\"",
			effects.FraThresholdSelfPT(3, 3),
			effects.FraThresholdSelfKeywords("trample"),
			game.StaticAbility{
				Label: "Threshold — This creature is black while there are seven or more cards in your graveyard.",
				Layer: game.Layer5Color,
				AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
					return target.InstanceID == source.InstanceID && effects.FraThresholdMet(g, source.Controller)
				},
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
					c.Colors = []string{source.TextColor("B")}
				},
				// #9163: the colour row is the one OnePrintedEffect labels.
				GraveyardCount: game.GraveyardCount{Cards: 7},
			},
		),
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginUpkeep, func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
				return effects.ByYou(ev, source, lki, g) && effects.FraThresholdMet(g, source.Controller)
			}, label, func(g *game.Game, item *game.StackItem) error {
				g.PlayerSacrificesForEffect(item.SourceCardID, item.Controller,
					effects.SacrificeSpec("a creature", effects.Creature()), label)
				return nil
			}),
		},
	})
}
