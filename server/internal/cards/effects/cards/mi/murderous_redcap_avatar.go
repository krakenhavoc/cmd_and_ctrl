package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Murderous Redcap Avatar — Vanguard (MTGO Vanguard, hand +0, life -2):
//
//	"Whenever a creature you control enters with a counter on it, you may
//	 have it deal damage equal to its power to any target."
//
// A triggered ability of a vanguard (CR 902.7, ADR 0232). It triggers when
// a creature enters under its owner's control already carrying a counter
// (a counter placed later does not count); the damage is the creature's
// power as the ability resolves, from its last known information if it has
// left (CR 608.2h), dealt by the creature. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7e93a3f3-ee5e-4ff0-bd52-90639d8e2811",
		Name:         "Murderous Redcap Avatar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Optional(effects.Targeting(
				effects.On(game.EventETB, creatureEnteredWithACounter,
					"Murderous Redcap Avatar — that creature deals damage equal to its power to any target",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						creature, ok := ctx.TriggeringPermanent()
						if !ok || len(item.Targets) == 0 || ctx.Trigger().Object == nil {
							return nil
						}
						ref := ctx.Trigger().Object.Ref()
						return effects.DealDamage{SourceObject: &ref, Target: item.Targets[0].ID, Amount: creature.Power}.Apply(ctx)
					}),
				effects.TargetAny()),
				"Murderous Redcap Avatar — have it deal damage equal to its power to the target?"),
				effects.ForTargets(game.TargetPurpose{Slot: 0, DamageIsEnteredPower: true})),
		},
	})
}

// creatureEnteredWithACounter is "a creature you control enters with a
// counter on it": the entering creature, under the source's controller,
// with at least one counter of any kind when it arrives.
func creatureEnteredWithACounter(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
	if !ok || !c.IsCreature() {
		return false
	}
	for _, n := range c.Counters {
		if n > 0 {
			return true
		}
	}
	return false
}
