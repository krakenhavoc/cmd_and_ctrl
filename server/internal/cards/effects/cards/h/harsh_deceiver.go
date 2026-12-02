package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Harsh Deceiver — Creature — Spirit {3}{W}, 1/4 (Champions of Kamigawa,
// #5603):
//
//	"{1}: Look at the top card of your library.
//	 {2}: Reveal the top card of your library. If it's a land card, untap this
//	 creature and it gets +1/+1 until end of turn. Activate only once each
//	 turn."
//
// The first row looks (CR 701.20): only the controller learns the card, and
// nothing moves. The second reveals it to the table; a land card untaps the
// Harsh Deceiver (only while it is the permanent that was activated, CR 400.7)
// and pumps it until the cleanup step. Beetleform Mage's once-per-turn gate
// (CR 602.5b) is on the second row only, so the look can be repeated.
//
// No simplification.
func init() {
	const revealLabel = "{2}: Reveal the top card of your library. If it's a land card, untap this creature and it gets +1/+1 until end of turn. Activate only once each turn."
	effects.Register(effects.Spec{
		OracleID:     "d83bf132-e67e-4af0-b236-4f7a32fa3dec",
		Name:         "Harsh Deceiver",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}: Look at the top card of your library.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.ManaCost("{1}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				g.LookAtTopOfLibraryForEffect(item.Controller, 1)
				return nil
			},
		}, {
			Label:     revealLabel,
			Purpose:   game.Purpose{Answers: game.AnswerPump},
			Cost:      effects.ManaCost("{2}"),
			Condition: effects.OncePerTurnActivation(revealLabel),
			Effect: func(g *game.Game, item *game.StackItem) error {
				revealed := g.RevealTopOfLibraryForEffect(item.Controller, item.SourceCardID, 1, "Harsh Deceiver — reveal the top card of your library")
				if len(revealed) == 0 {
					return nil
				}
				if c, ok := g.LookupCardForEffect(revealed[0]); !ok || !c.IsLand() {
					return nil
				}
				if err := effects.UntapThisPermanentEffect(g, item); err != nil {
					return err
				}
				return effects.ThisGetsUntilEndOfTurn(1, 1, "Harsh Deceiver — +1/+1 until end of turn")(g, item)
			},
		}},
	})
}
