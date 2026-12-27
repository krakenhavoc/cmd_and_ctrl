package cardssy

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Take the Bait — Instant {2}{R}{W}:
//
//	"Cast this spell only during combat on an opponent's turn.
//	 Prevent all combat damage that would be dealt to you and
//	 planeswalkers you control this turn. Untap all attacking creatures
//	 and goad them. After this phase, there is an additional combat
//	 phase."
//
// ADR 0108 §7, Delivery PR 7 (#1904): the combat-only not-one-use shield
// protecting you and the planeswalkers you control, read as the damage
// would be dealt; then Karlach's untap of every attacking creature, your
// goad on each of them (until your next turn, CR 701.15a), and the extra
// combat phase after this one (ADR 0059's turn plan).
//
// The untap and the extra combat are the opponent's (CR 506.2), so
// ExtraCombat keeps `combat_grant` from matching their combat (#7705);
// `prevent` still matches it once blockers are declared.
//
// No simplifications.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5d39cce9-afa1-422a-8e6c-8f50c710a681",
		Name:         "Take the Bait",
		Purpose:      game.Purpose{Answers: game.AnswerPrevent | game.AnswerCombatGrant, ShieldsController: true, ExtraCombat: 1},
		Completeness: effects.CompletenessFull,
		CastCondition: func(g *game.Game, controller uuid.UUID, _ game.Card) bool {
			active := effects.ActivePlayerIDOf(g)
			return game.PhaseOf(g.Turn.Step) == game.PhaseCombat && active != uuid.Nil && g.IsOpponent(controller, active)
		},
		CastConditionLabel: "Cast this spell only during combat on an opponent's turn.",
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			shield := effects.PreventDamageFromSource{Protect: effects.ShieldYouAndYourPermanents("planeswalker"), CombatOnly: true}
			if err := shield.Apply(ctx); err != nil {
				return err
			}
			attackers := effects.AttackingCreatures(ctx.Game)
			if err := effects.UntapEach(ctx, attackers); err != nil {
				return err
			}
			if err := effects.GoadAllMatching(ctx, func(_ *game.Game, c game.Card) bool {
				return slices.Contains(attackers, c.InstanceID)
			}); err != nil {
				return err
			}
			return effects.ExtraCombatAfterThisPhase().Apply(ctx)
		},
	})
}
