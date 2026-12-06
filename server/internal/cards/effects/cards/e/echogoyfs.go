package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Echogoyfs — Creature — Lhurgoyf {U}, */1+* (Alchemy: Reality Fracture;
// S82 GAP7 batch f191, #6479):
//
//	"Double team
//	 Actualize — Echogoyfs's power is equal to the number of spells you've
//	 cast this game that weren't from your starting deck and its toughness is
//	 equal to that number plus 1."
//
// Actualize is an ability word (CR 207.2c): the ability is the sentence
// after the dash, a characteristic-defining ability (CR 604.3, layer 7a).
// The count is Player.SpellsNotFromStartingDeckCast, kept as each cast
// completes by S7-06's provenance (a conjured card, a card from outside the
// game and another player's card count; a copy is not cast), so it never
// goes down. The duplicate double team conjures is a new card but reads the
// same count, since the count is the controller's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "e733e56d-9bef-4bd1-b8d8-2a28e58f550f",
		Name:            "Echogoyfs",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordDoubleTeam},
		Static: []game.StaticAbility{{
			Label:    "Actualize — Echogoyfs's power is equal to the number of spells you've cast this game that weren't from your starting deck and its toughness is equal to that number plus 1.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7A_CDA,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.InstanceID == source.InstanceID
			},
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := g.SpellsNotFromStartingDeckCastForEffect(source.Controller)
				c.Power = n
				c.Toughness = n + 1
			},
		}},
	})
}
