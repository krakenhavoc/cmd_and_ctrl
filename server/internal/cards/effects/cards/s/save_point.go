package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Save Point — Enchantment {1}{W} (Unknown Event, S82 gap7 f068, #6479):
//
//	"When this enchantment enters, draw a card.
//	 Sacrifice this enchantment: Remove each creature from combat and untap each
//	 creature that attacked this turn. There is an additional combat phase after
//	 this one. Activate only during combat before combat damage has been dealt."
//
// The sacrifice is a cost. The ability removes every creature in combat (CR 506.4),
// attackers and blockers alike, then untaps every creature that attacked this turn
// (read off the attack history, so removing it from combat doesn't forget it), then
// adds a combat phase after this one (Relentless Assault's pieces). It can be
// activated in the beginning of combat, declare attackers and declare blockers
// steps: once first-strike or regular combat damage has been dealt it is too late.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9b27b13a-2f02-4a18-a7f3-2253bf5b6c25",
		Name:         "Save Point",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Save Point — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
		Activated: []effects.ActivatedAbility{{
			Label: "Sacrifice this enchantment: Remove each creature from combat and untap each creature that attacked this turn. " +
				"There is an additional combat phase after this one. Activate only during combat before combat damage has been dealt.",
			// Removing every creature from combat keeps combat damage from
			// being dealt, so it is held up against an attack.
			Purpose: game.Purpose{Answers: game.AnswerPrevent},
			Cost:    effects.SacrificeThis(),
			Condition: func(g *game.Game, _, _ uuid.UUID) bool {
				switch g.Turn.Step {
				case game.StepBeginCombat, game.StepDeclareAttackers, game.StepDeclareBlockers:
					return true
				}
				return false
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, c := range g.BattlefieldCardsForEffect() {
					if !c.IsCreature() || (c.AttackingTarget == uuid.Nil && c.BlockingTarget == uuid.Nil) {
						continue
					}
					if err := g.RemoveFromCombatForEffect(c.InstanceID); err != nil {
						return err
					}
				}
				if err := (effects.UntapCreaturesThatAttackedThisTurn{}).Apply(ctx); err != nil {
					return err
				}
				return effects.ExtraCombatAfterThisPhase().Apply(ctx)
			},
		}},
	})
}
