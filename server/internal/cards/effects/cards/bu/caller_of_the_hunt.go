package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Caller of the Hunt — Creature — Human {2}{G}, */* (Mercadian Masques,
// S82 OLD batch 687, #5619, seam #5458):
//
//	"As an additional cost to cast this spell, choose a creature type.
//	 Caller of the Hunt's power and toughness are each equal to the number
//	 of creatures of the chosen type on the battlefield."
//
// The type is Selective Snare's cast-time choice (Spec.ChoosesCreatureTypeAsCast,
// CastSpellParams.ChosenCreatureType, CR 601.2b), stamped on the spell as
// Card.NamedTribe. The permanent the spell becomes keeps it (CR 400.7d: an
// ability of a permanent can reference information about the spell that
// became it), so "the chosen type" is the one named as it was cast. A
// Caller put onto the battlefield without being cast has no chosen type and
// is 0/0.
//
// Its size is a characteristic-defining ability (CR 604.3, layer 7a): the
// creatures of the chosen type on the battlefield, every controller's,
// itself included when it has that type; a changeling has every type
// (CR 702.73a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                  "2ad60059-7a29-40a8-b595-3932f1222d33",
		Name:                      "Caller of the Hunt",
		Completeness:              effects.CompletenessFull,
		ChoosesCreatureTypeAsCast: true,
		Static: []game.StaticAbility{{
			Label:     "Caller of the Hunt's power and toughness are each equal to the number of creatures of the chosen type on the battlefield.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7A_CDA,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := 0
				if t := source.NamedTribe; t != "" {
					n = effects.CmdrB5CountBattlefield(g, source.Controller, func(x game.Card) bool { return x.IsCreature() && x.HasSubtype(t) })
				}
				c.Power, c.Toughness = n, n
			},
		}},
	})
}
