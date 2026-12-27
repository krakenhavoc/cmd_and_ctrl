package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Roiling Horror — Creature — Horror {3}{B}{B}, */* (Time Spiral, #5595, S82 gap
// batch d084):
//
//	"Roiling Horror's power and toughness are each equal to your life total minus
//	 the life total of an opponent with the most life.
//	 Suspend X—{X}{B}{B}{B}. X can't be 0.
//	 Whenever a time counter is removed from this card while it's exiled, target
//	 player loses 1 life and you gain 1 life."
//
// The characteristic-defining ability (CR 604.3) is re-derived as life totals
// change (DependsOnLifeTotal, Serra Ascendant's hint) and may be negative (an
// opponent far ahead kills it, CR 704.5f); an eliminated seat is no opponent.
// Suspend X is SuspendX (Aeon Chronicler). The drain works from exile, once per
// time counter removed, on a target player chosen as it goes on the stack.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "52be9dd0-72f4-408b-ae3b-17a0362c2681",
		Name:           "Roiling Horror",
		Completeness:   effects.CompletenessFull,
		SpecialActions: []game.SpecialAction{effects.SuspendX("{X}{B}{B}{B}")},
		Static: []game.StaticAbility{{
			Label:              "Roiling Horror's power and toughness are each equal to your life total minus the life total of an opponent with the most life.",
			Layer:              game.Layer7PT,
			SubLayer:           game.SubLayer7A_CDA,
			DependsOnLifeTotal: true,
			AppliesTo:          effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				mine, most := 0, 0
				if p := g.PlayerByIDForEffect(source.Controller); p != nil {
					mine = p.Life
				}
				first := true
				for _, p := range g.Seats {
					if p == nil || !g.IsOpponent(source.Controller, p.ID) || p.Eliminated {
						continue
					}
					if first || p.Life > most {
						most, first = p.Life, false
					}
				}
				c.Power, c.Toughness = mine-most, mine-most
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverACounterIsRemovedFromThis(game.CounterTime,
				"Roiling Horror — target player loses 1 life and you gain 1 life", effects.DrainTargetPlayerOne, game.ZoneExile),
				effects.TargetPlayer("target player")),
		},
	})
}
