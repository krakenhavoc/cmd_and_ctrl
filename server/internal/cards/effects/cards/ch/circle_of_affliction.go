package cardsch

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Circle of Affliction — Enchantment {1}{B} (Planar Chaos, #5595, S82 gap batch
// d081):
//
//	"As this enchantment enters, choose a color.
//	 Whenever a source of the chosen color deals damage to you, you may pay
//	 {1}. If you do, target player loses 1 life and you gain 1 life."
//
// The colour is stored as the enchantment enters (ChooseColorAsEnters, a
// filter prompt: it selects the sources to watch). The trigger watches
// every damage event dealt to its controller, reads the source's colours the way
// Justice reads a red source (its card wherever it is now, spells included),
// and offers the payment as Sludge Strider does: the target is chosen as the
// trigger goes on the stack, the {1} is paid on resolution, and a decline
// changes nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "69658c2c-2c46-4d62-945e-1a5176869b05",
		Name:         "Circle of Affliction",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseColorAsEnters(game.ColorForFilter, "Circle of Affliction"),
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.On(game.EventDealDamage, circleOfAfflictionDamage,
				"Circle of Affliction — you may pay {1}: target player loses 1 life and you gain 1 life",
				circleOfAfflictionOffer), effects.TargetPlayer("target player")),
		},
	})
}

// circleOfAfflictionDamage is "a source of the chosen color deals damage to
// you": positive damage to the enchantment's controller from an object that
// has the colour stored on the enchantment.
func circleOfAfflictionDamage(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventDealDamage || ev.Amount <= 0 || ev.Target != source.Controller || source.ChosenColor == "" {
		return false
	}
	dealer, ok := g.LookupCardForEffect(ev.Source)
	return ok && dealer.HasColor(source.ChosenColor)
}

func circleOfAfflictionOffer(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	target := effects.TargetedPlayer(ctx)
	return effects.MayPay{
		Chooser:  item.Controller,
		Cost:     "{1}",
		Question: "Circle of Affliction — pay {1} to make target player lose 1 life and gain 1 life?",
		Then:     circleOfAfflictionPaid,
		Carry:    []uuid.UUID{target},
	}.Apply(ctx)
}

var circleOfAfflictionPaid = effects.PayUnlessBranches("pay-unless/s82-gap5-d081-circle-of-affliction-drain",
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		if len(r.Carry) > 0 && r.Carry[0] != uuid.Nil {
			if err := ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), r.Carry[0], -1); err != nil {
				return err
			}
		}
		return effects.GainLife{Player: ctx.Controller(), Amount: 1}.Apply(ctx)
	}, nil)
