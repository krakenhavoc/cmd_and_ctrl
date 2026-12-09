package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pack's Disdain — Instant {1}{B} (Morningtide, #5592):
//
//	"Choose a creature type. Target creature gets -1/-1 until end of turn for each
//	 permanent of the chosen type you control."
//
// Luminescent Rain's creature-type choice made as the spell resolves, and the count
// of the caster's permanents of that type (a changeling's included) read when the
// type is chosen. The target is chosen as the spell is cast, and is judged again
// when the choice is answered (CR 608.2b); the shrink is a layer 7c modification
// until end of turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8b5659bd-a272-44cd-811f-9feec7d9825f",
		Name:         "Pack's Disdain",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.HarmUntilEOT(0, 0, 0)), game.AnswerRemove),
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			then := ctx.ItemTail(packsDisdainChosen)
			then.Carry = []uuid.UUID{id}
			effects.ChooseCreatureTypeTail(ctx.Game, ctx.Controller(), ctx.Source(), "Pack's Disdain — choose a creature type", then)
			return nil
		},
	})
}

// packsDisdainChosen is "Target creature gets -1/-1 until end of turn for each
// permanent of the chosen type you control". An on-disk key.
var packsDisdainChosen = effects.CreatureTypeChosen("then/packs-disdain-type-chosen", func(ctx *effects.Context, t string, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 || !effects.OnBattlefield(ctx.Game, o.Tail.Carry[0]) {
		return nil
	}
	n := effects.PermanentsOfTypeYouControl(ctx.Game, ctx.Controller(), t)
	if n == 0 {
		return nil
	}
	return effects.BoostUntilEOT{Target: o.Tail.Carry[0], Power: -n, Toughness: -n, Label: "Pack's Disdain — -1/-1 for each permanent of the chosen type"}.Apply(ctx)
})
