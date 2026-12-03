package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sokenzan — Plane — Kamigawa (March of the Machine Commander, S82 gap7
// f003, #6479):
//
//	"All creatures get +1/+1 and have haste.
//	 Whenever chaos ensues, untap all creatures that attacked this turn.
//	 If it's a main phase, there is an additional combat phase after this
//	 phase, followed by an additional main phase."
//
// A plane (ADR 0216 §6): the static is a layer-7c anthem and a layer-6
// keyword grant over every creature on the battlefield, any player's, read
// from the command zone while the plane is face up (CR 901.7). The chaos
// ability (CR 311.7) untaps every creature that attacked this turn, any
// player's (Relentless Assault's reading), and only in a main phase adds
// the combat and main phases after the current one (CR 505.1a); chaos
// that ensues in any other step only untaps.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c09d304a-87d0-4a2a-bcb2-e81341b2dbf2",
		Name:         "Sokenzan",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.Labelled(effects.B16Anthem(func(target *game.Card, _ *game.Game, _ *game.Card) bool { return target.IsCreature() }, 1, 1),
				"All creatures get +1/+1."),
			effects.KeywordGrant(func(target *game.Card, _ *game.Game, _ *game.Card) bool { return target.IsCreature() }, "haste"),
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Sokenzan — untap all creatures that attacked this turn; in a main phase, an additional combat phase and main phase",
				sokenzanChaos),
		},
	})
}

// sokenzanChaos untaps the attackers, then adds the phases if the turn is
// in a main phase as the ability resolves.
func sokenzanChaos(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	if err := (effects.UntapCreaturesThatAttackedThisTurn{}).Apply(ctx); err != nil {
		return err
	}
	if s := g.Turn.Step; s != game.StepPrecombatMain && s != game.StepPostcombatMain {
		return nil
	}
	return effects.ExtraCombatAndMainAfterThisMain().Apply(ctx)
}
