package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Switchgrass Grazer — Creature — Horse Mount {2}{R}{R}, 4/4 (Alchemy:
// Outlaws of Thunder Junction, S82 GAP7 f129, #6479):
//
//	"Haste
//	 Whenever Switchgrass Grazer attacks, it deals 1 damage to any target. If
//	 Switchgrass Grazer is saddled and a creature was dealt damage this way,
//	 that creature perpetually gains "This creature can't block" and "Damage
//	 isn't removed from this creature during cleanup steps."
//	 Saddle 1"
//
// The two gained abilities are bundles this card registers (ADR 0093), granted
// perpetually (S7-04): a can't-block static, and the cleanup exemption
// (AbilityGrant.DamageStaysThroughCleanup), which the cleanup step reads off
// the creature's composite ability key. "Was dealt damage this way" is read
// off the damage actually marked, so a prevented point of damage gives
// nothing. Saddled is read as the trigger resolves.
//
// No simplification.
func init() {
	const (
		cantBlock   = "switchgrass-grazer/cant-block"
		damageStays = "switchgrass-grazer/damage-stays"
	)
	effects.Register(effects.Spec{
		OracleID:        "c18cbb31-5976-4f9b-818b-deb052593f75",
		Name:            "Switchgrass Grazer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Activated:       []effects.ActivatedAbility{effects.Saddle(1)},
		Grants: []effects.AbilityGrant{
			{Key: cantBlock, Static: []game.StaticAbility{effects.RestrictSelf(game.CantBlock)}, Text: "This creature can't block."},
			{Key: damageStays, DamageStaysThroughCleanup: true, Text: "Damage isn't removed from this creature during cleanup steps."},
		},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverThisAttacks("Switchgrass Grazer — it deals 1 damage to any target; if it's saddled and a creature was dealt damage this way, that creature perpetually gains \"This creature can't block\" and \"Damage isn't removed from this creature during cleanup steps.\"",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.FirstLegalTarget(ctx)
					if !ok {
						return nil
					}
					if t.Kind == game.TargetCard {
						if c, found := g.LookupCardForEffect(t.ID); found && c.IsCreature() {
							// "If a creature was dealt damage this way": the keyed
							// tail is told how much was really dealt (CR 120.3).
							return g.DealDamageToCreatureKeyedForEffect(ctx.Source(), t.ID, 1, ctx.ItemTail(switchgrassGrazerDealt))
						}
					}
					return effects.DealDamage{Source: ctx.Source(), Target: t.ID, Amount: 1}.Apply(ctx)
				}),
				effects.TargetAny()),
		},
	})
}

// switchgrassGrazerDealt is the clause after the damage: with the Grazer
// saddled and the creature really dealt damage, the creature perpetually
// gains the two abilities. An on-disk key.
var switchgrassGrazerDealt = effects.CardTail("switchgrass-grazer/damaged-creature", func(ctx *effects.Context, o game.TailOutcome) error {
	if o.Amount <= 0 || len(o.IDs) == 0 {
		return nil
	}
	self, ok := ctx.Game.LookupCardForEffect(ctx.Source())
	if !ok || !self.Saddled {
		return nil
	}
	return effects.PerpetuallyModifyCard(ctx, o.IDs[0], game.GrantAbilitiesMod("switchgrass-grazer/cant-block"), game.GrantAbilitiesMod("switchgrass-grazer/damage-stays"))
})
