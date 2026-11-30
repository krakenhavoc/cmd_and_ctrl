package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Erg Raiders — Creature — Human Warrior {1}{B}, 2/3 (Arabian Nights, S82 OLD batch 893, #5641):
//
//	"At the beginning of your end step, if this creature didn't attack this turn, it deals 2
//	 damage to you unless it came under your control this turn."
//
// The intervening "if" (CR 603.4) is that this very object was not declared as an attacker this
// turn. "Came under your control this turn" is the summoning-sickness flag, which is set whenever a
// permanent enters or changes controller and cleared at its controller's next untap (CR 302.6), so
// at its controller's end step it says exactly that. Neither can change once the end step has begun,
// so the resolution rechecks the attack and deals the damage from the Raiders, or from its last
// known self if it has gone.
//
// No simplification.
func init() {
	const label = "Erg Raiders — 2 damage to you if it didn't attack this turn"
	effects.Register(effects.Spec{
		OracleID:     "7feba745-7d27-4225-bc9d-9b7a8692872d",
		Name:         "Erg Raiders",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginEndStep,
				func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					return ev.Actor == source.Controller && !g.AttackedThisTurn(source.InstanceID) && !source.SummonedThisTurn
				}, label,
				func(g *game.Game, item *game.StackItem) error {
					if effects.SourceIsStillThisPermanent(g, item) && g.AttackedThisTurn(item.SourceCardID) {
						return nil
					}
					return effects.DealDamage{Source: item.SourceCardID, Target: item.Controller, Amount: 2}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
