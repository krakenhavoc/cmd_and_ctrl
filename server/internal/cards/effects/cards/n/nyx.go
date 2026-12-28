package cardsn

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Nyx — Plane — Theros (March of the Machine Commander, S82 gap7 f002,
// #6479):
//
//	"Nontoken creatures are enchantments in addition to their other types.
//	 Constellation — Whenever an enchantment you control enters, you gain 1
//	 life.
//	 Whenever chaos ensues, choose a color. Add an amount of mana of that
//	 color equal to your devotion to that color."
//
// A plane (ADR 0216 §6), read from the command zone while it is face up (CR
// 901.7). The static is a layer-4 type addition (CR 613.1d) to every nontoken
// creature on the battlefield, any player's. Constellation triggers for each
// enchantment the planar controller controls as it enters, a nontoken
// creature the static makes one included. The chaos ability (CR 311.7) asks
// for the colour as it resolves (a keyed prompt) and adds that many mana of
// it to the planar controller's pool, devotion read then (CR 700.5).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6552e3dd-ce35-4267-a25e-f5d4dceb8311",
		Name:         "Nyx",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label: "Nontoken creatures are enchantments in addition to their other types.",
			Layer: game.Layer4Type,
			AppliesTo: func(target *game.Card, _ *game.Game, _ *game.Card) bool {
				return target.IsCreature() && !target.IsToken()
			},
			Apply: effects.AddTheEnchantmentTypeOnce,
		}},
		Triggered: []game.TriggeredAbility{
			// #9961: the filter as data, for the trigger-order check.
			effects.WithEntryEnchantment(effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
				return ok && c.IsEnchantment()
			}, "Constellation — Nyx: you gain 1 life", effects.Do(effects.GainLife{Amount: 1}))),
			effects.WheneverChaosEnsues("Nyx — choose a color; add mana of that color equal to your devotion to it",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					effects.ChooseColorTail(game.ColorForMana, g, ctx.Controller(), ctx.Source(),
						"Nyx — choose a color: add mana of it equal to your devotion to it", ctx.ItemTail(nyxColorChosen))
					return nil
				}),
		},
	})
}

// nyxColorChosen adds the mana once the colour is named. An on-disk key:
// never renamed, never reused.
var nyxColorChosen = effects.CardTail("nyx/devotion-mana", func(ctx *effects.Context, o game.TailOutcome) error {
	color := o.Tail.Word
	if color == "" {
		return nil
	}
	n := effects.DevotionTo(ctx.Game, ctx.Controller(), color)
	if n <= 0 {
		return nil
	}
	return ctx.Game.AddManaForEffect(ctx.Controller(), ctx.Source(), strings.Repeat("{"+color+"}", n))
})
