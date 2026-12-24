package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Well Done — Sorcery {2}{R}{R} (Unfinity, S82 f160, #6479):
//
//	"Well Done deals 5 damage to target creature. If that creature is rare
//	 or mythic rare, Well Done deals 3 damage to that creature's controller."
//
// The rarity is the one its printing shows (game.PrintedFacts, S7-10),
// read as the spell resolves and before the damage, so a creature the
// five damage destroys still counts; a creature with no printing (a token,
// a copy) is neither rare nor mythic rare. The controller is read the
// same way, so the three damage goes to whoever controlled it.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "712fadd9-9805-4b08-9167-eeffd7229d7a",
		Name:         "Well Done",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      effects.DamagingUntargetedPlayer(effects.ForTargets(effects.DamageToTarget(0, 5))),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			targets := ctx.LegalTargets()
			if len(targets) == 0 || targets[0].Kind != game.TargetCard {
				return nil
			}
			t := targets[0]
			victim, ok := ctx.Game.LookupCardForEffect(t.ID)
			if !ok {
				return nil
			}
			rare := victim.PrintedRarity() == "rare" || victim.PrintedRarity() == "mythic"
			controller := victim.Controller
			if err := (effects.DealDamage{Source: ctx.Source(), Target: t.ID, Amount: 5}).Apply(ctx); err != nil {
				return err
			}
			if !rare {
				return nil
			}
			return effects.DealDamage{Source: ctx.Source(), Target: controller, Amount: 3}.Apply(ctx)
		},
	})
}
