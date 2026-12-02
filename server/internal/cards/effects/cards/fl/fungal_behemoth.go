package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fungal Behemoth — Creature — Fungus {3}{G}, */* (Time Spiral, #5595, S82 gap
// batch d082):
//
//	"Fungal Behemoth's power and toughness are each equal to the number of +1/+1
//	 counters on creatures you control.
//	 Suspend X—{X}{G}{G}. X can't be 0.
//	 Whenever a time counter is removed from this card while it's exiled, you may
//	 put a +1/+1 counter on target creature."
//
// The characteristic-defining ability (CR 604.3) sums the +1/+1 counters on the
// creatures its controller controls, its own included; counter changes
// re-derive the layers. Suspend X is SuspendX (Aeon Chronicler). The trigger
// works from exile, once per time counter removed, takes a target creature as it
// goes on the stack and asks "you may" as it resolves (Naya Sojourners).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "844f1fb4-81d2-4a2a-9de7-20e6bf37d77b",
		Name:           "Fungal Behemoth",
		Completeness:   effects.CompletenessFull,
		SpecialActions: []game.SpecialAction{effects.SuspendX("{X}{G}{G}")},
		Static: []game.StaticAbility{{
			Label:     "Fungal Behemoth's power and toughness are each equal to the number of +1/+1 counters on creatures you control.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7A_CDA,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := 0
				for _, p := range g.BattlefieldCardsForEffect() {
					if p.Controller == source.Controller && p.IsCreature() {
						n += p.Counters[game.CounterPlusOne]
					}
				}
				c.Power, c.Toughness = n, n
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.Optional(effects.WheneverACounterIsRemovedFromThis(game.CounterTime,
				"Fungal Behemoth — you may put a +1/+1 counter on target creature", effects.PlusOneCounterOnTheTarget, game.ZoneExile),
				"Fungal Behemoth — put a +1/+1 counter on the target creature?"),
				effects.TargetCreature("target creature")),
		},
	})
}
