package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Oracle — Vanguard (Vanguard, hand +1, life +9):
//
//	"{0}: Untap target attacking creature you control and remove it from combat."
//
// A vanguard card in its owner's command zone (CR 902.7, ADR 0232). The target is an attacking creature its owner controls: it is untapped, then removed from combat (CR 506.4).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cfb8a8cc-293a-4b78-8ae8-5bdbfb61f5a6",
		Name:         "Oracle",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{0}: Untap target attacking creature you control and remove it from combat.",
			Zones:   effects.VanguardZone,
			Cost:    effects.ManaCost("{0}"),
			Targets: effects.TargetCreature("target attacking creature you control", effects.AttackingCreature(), effects.YouControl()),
			Effect:  oracleVanguardUntapAndRemove,
		}},
	})
}

// oracleVanguardUntapAndRemove untaps the target attacker, then removes it
// from combat, if it is still an attacking creature on the battlefield.
func oracleVanguardUntapAndRemove(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	id, ok := effects.B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	if err := g.UntapTargetForEffect(id); err != nil {
		return nil
	}
	_ = g.RemoveFromCombatForEffect(id)
	return nil
}
