package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sly Spy — Creature — Human Spy {2}{B}, 2/2 (Unstable, S82 gap7 f027):
//
//	"Whenever this creature deals combat damage to a player, roll a
//	 six-sided die. That player loses life equal to the result."
//
// The damaged player rides the roll as carried data, so a table waiting on a
// die question is a restore point. The life loss is the roll's result with
// its modifier (CR 706.2); it is a loss, not damage.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f531d6e6-4d79-425b-afc2-51530c474712",
		Name:         "Sly Spy",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return ev.Kind == game.EventDealDamage && ev.Combat && ev.Amount > 0 && ev.Source == source.InstanceID &&
					g.PlayerByIDForEffect(ev.Target) != nil
			}, "Sly Spy — roll a six-sided die; that player loses life equal to the result",
				func(g *game.Game, item *game.StackItem) error {
					return effects.RollDice{Sides: 6, N: 1, Then: slySpyRolled, TailCarry: []uuid.UUID{item.Trigger.Event.Target}}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// slySpyRolled is the life loss. An on-disk key.
var slySpyRolled = effects.CardTail("dice/sly-spy-life-loss", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 || len(o.Tail.Carry) == 0 {
		return nil
	}
	n := effects.DiceResult(o)
	if n <= 0 {
		return nil
	}
	return ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), o.Tail.Carry[0], -n)
})
