package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Maddening Imp — Creature — Imp {2}{B}, 1/1 (Tempest, S82 OLD, #5628):
//
//	"Flying
//	 {T}: Non-Wall creatures the active player controls attack this turn if
//	 able. At the beginning of the next end step, destroy each of those
//	 creatures that didn't attack this turn. Activate only during an
//	 opponent's turn and only before combat."
//
// Siren's Call's sweep with Nettling Imp's window: each non-Wall creature the
// active player controls as the ability resolves must attack (CR 508.1d) and
// gets its own delayed destroy at the next end step unless it attacked
// (CR 603.7). Creatures that arrive later are not "those creatures". The
// window is an opponent's turn from untap through the precombat main phase.
//
// No simplification.
func init() {
	const name = "Maddening Imp"
	effects.Register(effects.Spec{
		OracleID:        "97dea59e-2090-4653-9ed9-86820a20605f",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label: "{T}: Non-Wall creatures the active player controls attack this turn if able. At the beginning of the next end step, destroy each of those creatures that didn't attack this turn. Activate only during an opponent's turn and only before combat.",
			// A wipe in the audit's eyes: it destroys the active player's non-Wall creatures that
			// did not attack, a class it spares by condition (ADR 0126 §6).
			Purpose:   game.Purpose{Answers: game.AnswerRemove, Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy, OpponentsOnly: true, Partial: true}},
			Cost:      effects.TapCost(),
			Condition: effects.AllConditions(effects.DuringAnOpponentsTurn(), effects.S82OldB761BeforeCombat()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return maddeningImpActivePlayer.Apply(effects.NewContext(g, item),
					name+" — choose the active player whose creatures attack", game.ControlForHarm)
			},
		}},
	})
}

// maddeningImpActivePlayer is the rest of the ability, for the one active
// player it refers to (CR 805.9: its controller chooses which, under
// shared team turns).
var maddeningImpActivePlayer = effects.TheActivePlayerThen("option-pick/maddening-imp-active-player", func(ctx *effects.Context, active uuid.UUID) error {
	match := effects.And(effects.Creature(), effects.NonWall())
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if c.Controller != active || !match(ctx.Game, ctx.Controller(), c) {
			continue
		}
		if err := effects.MustAttackOrBeDestroyed(ctx, c.InstanceID, "Maddening Imp"); err != nil {
			return err
		}
	}
	return nil
})
