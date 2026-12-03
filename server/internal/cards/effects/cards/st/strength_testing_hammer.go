package cardsst

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Strength-Testing Hammer — Artifact — Equipment {1} (Unfinity, S82 gap7
// f025):
//
//	"Whenever equipped creature attacks, roll a six-sided die. That creature
//	 gets +X/+0 until end of turn, where X is the result. Then if it has the
//	 greatest power or is tied for greatest power among creatures on the
//	 battlefield, draw a card.
//	 Equip {3}"
//
// The attacker rides the roll's tail as carried data (TailCarry), so a table
// waiting on a die question is a restore point. The comparison reads every
// creature on the battlefield, every controller's, after the boost has
// landed; an attacker that has left the battlefield by then has no power to
// compare, gets no boost and draws nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4548d471-e78a-473e-84d4-cd2af64c9d28",
		Name:         "Strength-Testing Hammer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttack,
				func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return effects.AttachedCreatureAttacked(ev, source)
				},
				"Strength-Testing Hammer — roll a six-sided die; the creature gets +X/+0; draw if it has the greatest power",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.RollDice{Sides: 6, N: 1, Then: strengthTestingHammerRolled,
						TailCarry: []uuid.UUID{item.Trigger.Event.CardID}}.Apply(ctx)
				}),
		},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{3}")},
	})
}

// strengthTestingHammerRolled is the rest of the trigger. An on-disk key.
var strengthTestingHammerRolled = effects.CardTail("dice/strength-testing-hammer-rolled", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 || len(o.Tail.Carry) == 0 {
		return nil
	}
	attacker := o.Tail.Carry[0]
	if !effects.OnBattlefield(ctx.Game, attacker) {
		return nil
	}
	if err := (effects.BoostUntilEOT{Target: attacker, Power: effects.DiceResult(o), Label: "Strength-Testing Hammer — +X/+0 until end of turn"}).Apply(ctx); err != nil {
		return err
	}
	if !effects.GreatestPowerOnBattlefield(ctx.Game, attacker) {
		return nil
	}
	return effects.DrawCards{N: 1}.Apply(ctx)
})
