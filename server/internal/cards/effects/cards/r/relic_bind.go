package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Relic Bind — Enchantment — Aura {2}{U} (Legends, S82 OLD batch 869):
//
//	"Enchant artifact an opponent controls
//	 Whenever enchanted artifact becomes tapped, choose one —
//	 • This Aura deals 1 damage to target player or planeswalker.
//	 • Target player gains 1 life."
//
// Contaminated Ground's "becomes tapped" watch (CR 701.26a) on a modal trigger
// (CR 700.2): each bullet names its own target. The Aura is the damage source
// and "you" is the Aura's controller. The enchant clause is an artifact an
// opponent controls when the Aura is cast; afterwards it stays on the artifact
// if control changes (CR 303.4).
//
// No simplification.
func init() {
	const label = "Relic Bind — choose one"
	trig := effects.On(game.EventTapCard, effects.EnchantedPermanentBecameTapped, label,
		func(*game.Game, *game.StackItem) error { return nil })
	trig.Watches = []game.EventKind{game.EventTapCard, game.EventAttack}
	trig.Modes = effects.ChooseOne(
		effects.ModeWithPurpose(effects.ModeDoing("This Aura deals 1 damage to target player or planeswalker.",
			effects.TargetPlayerOrPlaneswalker(),
			func(item *game.StackItem, ctx *effects.Context, occ int) error {
				for _, t := range ctx.ModeTargets(occ) {
					if !ctx.IsTargetLegal(t) {
						continue
					}
					d := effects.DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: 1}
					if ref, ok := ctx.SourceRef(); ok {
						d.SourceObject = &ref
					}
					return d.Apply(ctx)
				}
				return nil
			}),
			effects.ForTargets(effects.DamageToTarget(0, 1))),
		effects.ModeDoing("Target player gains 1 life.",
			effects.TargetPlayer("target player"),
			func(item *game.StackItem, ctx *effects.Context, occ int) error {
				for _, t := range ctx.ModeTargets(occ) {
					if !ctx.IsTargetLegal(t) {
						continue
					}
					return effects.GainLife{Player: t.ID, Amount: 1}.Apply(ctx)
				}
				return nil
			}),
	)
	effects.Register(effects.Spec{
		OracleID:     "35b9f327-d1f6-47d1-aefa-6f70f407b4bc",
		Name:         "Relic Bind",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("enchant artifact an opponent controls", effects.Artifact(), effects.OpponentControls()),
		Triggered:    []game.TriggeredAbility{trig},
	})
}
