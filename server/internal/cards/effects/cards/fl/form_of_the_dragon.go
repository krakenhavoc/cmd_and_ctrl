package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Form of the Dragon — Enchantment {4}{R}{R}{R} (From the Vault: Dragons, #5589):
//
//	"At the beginning of your upkeep, this enchantment deals 5 damage to any
//	 target.
//	 At the beginning of each end step, your life total becomes 5.
//	 Creatures without flying can't attack you."
//
// Three abilities, three registered rows. The upkeep trigger is Keldon
// Marauders' damage body on any target; the end-step trigger fires on every
// player's end step and sets its controller's life total to 5 (a gain or a
// loss by the difference, CR 118.5); and the static is Moat's restriction
// narrowed to attacks on the controller, judged on the attacker's keywords
// at declaration.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7b389f2b-fddc-46fb-85d5-4470565323f3",
		Name:         "Form of the Dragon",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(effects.AtYourUpkeep("Form of the Dragon — 5 damage to any target",
				effects.SourceDealsDamageToEachLegalTarget(5)), effects.TargetAny()), effects.ForTargets(effects.DamageToTarget(0, 5))),
			effects.On(game.EventBeginEndStep, effects.AnyPlayer, "Form of the Dragon — your life total becomes 5",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					return effects.B31LifeBecomes(ctx, ctx.Controller(), 5)
				}))),
		},
		Static: []game.StaticAbility{effects.CreaturesMatchingCantAttackYou("Creatures without flying can't attack you.",
			game.PermanentQuery{Types: []string{"creature"}, WithoutKeyword: "flying"})},
	})
}
