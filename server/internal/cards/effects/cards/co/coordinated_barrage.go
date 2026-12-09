package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Coordinated Barrage — Instant {W} (Morningtide, #5592):
//
//	"Choose a creature type. Coordinated Barrage deals damage to target
//	 attacking or blocking creature equal to the number of permanents you
//	 control of the chosen type."
//
// Tribal Unity's resolution-time choice of a creature type (#2382), then the
// count: every permanent you control of the chosen type as the damage is
// dealt (a changeling counts, CR 702.73a), the spell the damage source. The
// damage is dealt only to a target that is still legal (CR 608.2b); a count of
// zero deals none.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "690acf56-8af4-4e96-a3a7-c8bbfe524d24",
		Name:         "Coordinated Barrage",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target attacking or blocking creature", effects.AttackingOrBlocking()),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.DamageXToTarget(0)), game.AnswerRemove),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			effects.ChooseCreatureTypeTail(ctx.Game, item.Controller, item.SourceCardID, "Coordinated Barrage — choose a creature type",
				ctx.ItemTail(coordinatedBarrageTypeChosen))
			return nil
		},
	})
}

// coordinatedBarrageTypeChosen deals the damage once the type is chosen. An
// on-disk key.
var coordinatedBarrageTypeChosen = effects.CreatureTypeChosen("then/coordinated-barrage-type-chosen", func(ctx *effects.Context, t string, _ game.TailOutcome) error {
	id, ok := effects.B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	n := len(effects.PermanentsControlledByMatching(ctx.Game, ctx.Controller(), func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.HasSubtype(t) }))
	if n <= 0 {
		return nil
	}
	return effects.DealDamage{Source: ctx.Source(), Target: id, Amount: n}.Apply(ctx)
})
