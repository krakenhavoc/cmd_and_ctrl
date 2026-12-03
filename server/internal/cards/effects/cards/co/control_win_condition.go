package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Control Win Condition — Creature — Whale {4}{U}{U}, */* (Mystery Booster 2
// playtest, S82 gap7 f037, #6479):
//
//	"This spell can't be countered.
//	 Shroud
//	 Control Win Condition's power and toughness are each equal to the number of
//	 turns you've taken this game. (If this is in your deck, please keep track
//	 of your turns. This means you, Mark.)"
//
// "Can't be countered" and shroud are printed. The size is a layer 7a
// characteristic-defining ability reading the controller's own turn count
// (Player.TurnsBegun, the number their current turn is), so it grows each
// time its controller begins a turn and a turn they have not yet begun is not
// counted. The parenthetical is a note to the players, and the engine keeps
// the count itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c95f8a95-9c4d-454c-9f4e-0ca7daa22440",
		Name:            "Control Win Condition",
		Completeness:    effects.CompletenessFull,
		CantBeCountered: true,
		PrintedKeywords: []string{"shroud"},
		Static: []game.StaticAbility{{
			Label:    "Power and toughness are each equal to the number of turns you've taken this game.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7A_CDA,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.InstanceID == source.InstanceID
			},
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := g.TurnsBegunFor(source.Controller)
				c.Power = n
				c.Toughness = n
			},
		}},
	})
}
