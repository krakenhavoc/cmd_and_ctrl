package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Still Life — Enchantment {1}{G}{G} (Odyssey, #5613):
//
//	"{G}{G}: This enchantment becomes a 4/3 Centaur creature in addition to its
//	 other types until end of turn."
//
// Chimeric Staff's animation with fixed numbers: one continuous effect from the
// resolving ability, pinned to this object (CR 611.2a, 400.7), adding the
// creature type and Centaur (layer 4) and setting the base 4/3 (layer 7b). It
// stays an enchantment, and green only if it already was. Nothing happens if it
// has left the battlefield or come back as a new object.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "55159adc-36f0-4088-8930-5d9b45f76365",
		Name:         "Still Life",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{G}{G}: This enchantment becomes a 4/3 Centaur creature in addition to its other types until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerAnimate, EmptyWhen: game.EmptyWithoutCombat},
			Cost:    effects.ManaCost("{G}{G}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				return effects.Cmdr2B13Animate(effects.NewContext(g, item), item.SourceCardID,
					"Still Life — a 4/3 Centaur creature until end of turn", 4, 3, "Centaur", nil)
			},
		}},
	})
}
