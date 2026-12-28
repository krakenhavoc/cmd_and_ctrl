package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Time Elemental — Creature — Elemental {2}{U}, 0/2 (Legends, S82 OLD batch 868,
// #5639):
//
//	"When this creature attacks or blocks, at end of combat, sacrifice it and it
//	 deals 5 damage to you.
//	 {2}{U}{U}, {T}: Return target permanent that isn't enchanted to its owner's
//	 hand."
//
// One trigger as it is declared as an attacker or a blocker (Fog Elemental's),
// which schedules a delayed trigger for the beginning of that combat's end of
// combat step (CR 511.2). The delayed trigger sacrifices the Elemental if it is
// still the same object under its controller's control (CR 400.7, 701.21a) and
// then deals 5 damage to that controller; the damage is dealt as the Elemental
// last existed (CR 608.2h), so it is dealt even when the Elemental is already
// gone. The bounce is Banishing Knack's, with "isn't enchanted" read as no Aura
// attached to the target, both as the ability is activated and as it resolves.
//
// No simplification.
func init() {
	const label = "Time Elemental — at end of combat, sacrifice it and it deals 5 damage to you"
	effects.Register(effects.Spec{
		OracleID:     "d89075a3-4413-4796-a055-eef51fddb7f3",
		Name:         "Time Elemental",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventAttack, game.EventBlock}, effects.ThisAttacksOrBlocks, label,
				func(g *game.Game, item *game.StackItem) error {
					return effects.ScheduleDelayedTrigger{At: game.StepEndCombat, Label: label, Body: timeElementalBody}.Apply(effects.NewContext(g, item))
				}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{U}{U}, {T}: Return target permanent that isn't enchanted to its owner's hand.",
			Purpose: game.Purpose{RemovesByBounce: true},
			Cost:    effects.Plus(effects.ManaCost("{2}{U}{U}"), effects.TapCost()),
			Targets: effects.TargetPermanent("target permanent that isn't enchanted", effects.B15NotEnchanted()),
			Effect:  effects.BounceTheTargetToHand,
		}},
	})
}

// timeElementalBody is the delayed trigger: sacrifice the source if it is still
// that object (CR 400.7) and its controller still controls it, then it deals 5
// damage to the controller of the ability. A registered key (ADR 0041 phase 3),
// never renamed and never reused.
var timeElementalBody = game.SimpleDelayedBody("time-elemental/sacrifice-and-damage-at-end-of-combat", func(g *game.Game, item *game.StackItem) error {
	if err := effects.SacrificeDelayedTriggerSource(g, item); err != nil {
		return err
	}
	if g.PlayerByIDForEffect(item.Controller) == nil {
		return nil
	}
	return g.DealDamageToPlayerForEffect(item.SourceCardID, item.Controller, 5)
})
