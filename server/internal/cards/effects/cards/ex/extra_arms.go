package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Extra Arms — Enchantment — Aura {4}{R} (Scourge, S82 older-set gap d027,
// #5608):
//
//	"Enchant creature
//	 Whenever enchanted creature attacks, it deals 2 damage to any target."
//
// Songbirds' Blessing's attack watch on the enchanted creature with a target
// chosen as the trigger goes on the stack. The damage is dealt by the creature
// that attacked, as it is or as it last was (CR 608.2h), not by the Aura or by a
// creature the Aura has moved to since.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1470f614-88eb-4d3c-bc4f-270dfb512b6c",
		Name:         "Extra Arms",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(
				effects.WheneverEnchantedCreatureAttacks("Extra Arms — enchanted creature deals 2 damage to any target",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						if _, ok := ctx.TriggeringPermanent(); !ok {
							return nil
						}
						attacker := ctx.Trigger().Object.Ref()
						return g.DamageInstanceForEffect(func() error {
							for _, t := range ctx.LegalTargets() {
								if err := (effects.DealDamage{SourceObject: &attacker, Target: t.ID, Amount: 2}).Apply(ctx); err != nil {
									return err
								}
							}
							return nil
						})
					}), effects.TargetAny()),
				effects.ForTargets(effects.DamageToTarget(0, 2))),
		},
	})
}
