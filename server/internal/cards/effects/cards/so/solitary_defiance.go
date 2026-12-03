package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Solitary Defiance — Enchantment {2}{U} (Alchemy: Outlaws of Thunder
// Junction, S82 GAP7 batch f111, #6479):
//
//	"As long as you control exactly one creature, that creature has
//	 vigilance and ward {2}.
//	 Whenever a creature you control attacks alone, seek two nonland cards,
//	 then discard a card."
//
// Both grants read the board live: the lone creature has vigilance (layer
// 6) and ward {2} (a triggered ability granted to it), and loses both when
// a second creature arrives. The attack trigger fires when the declaration
// has exactly one attacker (CR 506.5); the seek is two different nonland
// cards (seek.go, seam S7-03), and then its controller discards a card of
// their choice.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "606f3a9f-148a-4cd5-b364-376857d4e195",
		Name:         "Solitary Defiance",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 2, Discards: 1},
		Static: []game.StaticAbility{{
			Layer:     game.Layer6Ability,
			Label:     "As long as you control exactly one creature, that creature has vigilance.",
			AppliesTo: effects.S82F111ExactlyOneCreature,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				if !effects.EotHasAbility(c.Abilities, "vigilance") {
					c.Abilities = append(c.Abilities, "vigilance")
				}
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WardGranted(effects.WardMana("{2}"), "Solitary Defiance — the only creature you control has ward {2}", effects.S82F111ExactlyOneCreature),
			effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.AttackDeclaredByYou(ev, source.Controller) && game.AttackedAlone(g)
			}, "Solitary Defiance — seek two nonland cards, then discard a card",
				effects.Do(
					effects.Seek{N: 2, Match: effects.SeekNonland},
					effects.DiscardCards{N: 1},
				)),
		},
	})
}
