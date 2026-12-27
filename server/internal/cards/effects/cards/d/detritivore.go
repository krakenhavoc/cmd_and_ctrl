package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Detritivore — Creature — Lhurgoyf {2}{R}{R}, */* (Time Spiral, #5595, S82 gap
// batch d082):
//
//	"Detritivore's power and toughness are each equal to the number of nonbasic
//	 land cards in your opponents' graveyards.
//	 Suspend X—{X}{3}{R}. X can't be 0.
//	 Whenever a time counter is removed from this card while it's exiled,
//	 destroy target nonbasic land."
//
// The characteristic-defining ability (CR 604.3) counts the nonbasic land cards
// in every opponent's graveyard, as Consuming Aberration counts their cards.
// Suspend X is SuspendX (Aeon Chronicler). The destroy trigger works from exile,
// once per time counter removed, and takes a target nonbasic land chosen as it
// goes on the stack.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "ba5fa5ca-f72d-49dd-9f86-e6e1292f5bf0",
		Name:           "Detritivore",
		Completeness:   effects.CompletenessFull,
		SpecialActions: []game.SpecialAction{effects.SuspendX("{X}{3}{R}")},
		Purpose:        game.Purpose{Answers: game.AnswerRemove},
		Static: []game.StaticAbility{{
			Label:     "Detritivore's power and toughness are each equal to the number of nonbasic land cards in your opponents' graveyards.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7A_CDA,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := 0
				for _, p := range g.Seats {
					if p == nil || !g.IsOpponent(source.Controller, p.ID) || p.Graveyard == nil {
						continue
					}
					for _, card := range p.Graveyard.Cards {
						if card.IsLand() && !card.HasSupertype("basic") {
							n++
						}
					}
				}
				c.Power, c.Toughness = n, n
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverACounterIsRemovedFromThis(game.CounterTime,
				"Detritivore — destroy target nonbasic land", effects.DestroyFirstLegalCardTarget, game.ZoneExile),
				effects.TargetPermanent("target nonbasic land", effects.NonbasicLand())),
		},
	})
}
