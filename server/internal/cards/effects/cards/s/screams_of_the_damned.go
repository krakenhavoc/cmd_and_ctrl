package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Screams of the Damned — Enchantment {3}{B}{B} (Odyssey, S82 gap batch d020,
// #5613):
//
//	"{1}{B}, Exile a card from your graveyard: This enchantment deals 1 damage to
//	 each creature and each player."
//
// Pestilence's damage (B23DamageEachCreatureAndEachPlayer), paid with mana and
// a graveyard card the activator names.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "831bb507-aaf0-4e6a-98d9-f010f96aff96",
		Name:         "Screams of the Damned",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{B}, Exile a card from your graveyard: This enchantment deals 1 damage to each creature and each player.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 1}},
			Cost:    effects.Plus(effects.ManaCost("{1}{B}"), effects.ExileFromGraveyard(1, "a card", nil)),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.B23DamageEachCreatureAndEachPlayer(effects.NewContext(g, item), 1)
			},
		}},
	})
}
