package cardso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ordinary Pony — Host Creature — Horse {2}{W}, 2/3 (Unstable, S82 GAP7 f153, #6479):
//
//	"When this creature enters, you may exile target non-Horse creature you
//	 control that wasn't put onto the battlefield with this ability this turn,
//	 then return it to the battlefield under its owner's control."
//
// A host (S7-09, game/augment.go): the enters trigger is its host ability. The target is chosen as the trigger goes on the stack and re-checked as it resolves; the "may" is asked as it resolves. "This ability" is the turn's record under your player, keyed by the new object, written as it returns, so a creature this ability returned is not a legal target again this turn, by any Ordinary Pony.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3f708242-7eed-4f66-bb4d-b2d2b3bcdd54",
		Name:         "Ordinary Pony",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.HostETB(effects.Targeting(effects.FlickersItsTarget(effects.WhenThisEnters("Ordinary Pony — you may exile target non-Horse creature you control, then return it", ordinaryPonyOffer)),
				effects.TargetCreature("target non-Horse creature you control that wasn't put onto the battlefield with this ability this turn",
					effects.YouControl(), effects.Not(effects.Subtype("Horse")),
					func(g *game.Game, caster uuid.UUID, c game.Card) bool {
						return g.ResolvedThisTurn(caster, ordinaryPonyLabel+c.InstanceID.String()) == 0
					}))),
		},
	})
}

const ordinaryPonyLabel = "Ordinary Pony — returned "

func ordinaryPonyOffer(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	return effects.MayChoice{Question: "Ordinary Pony — exile that creature, then return it to the battlefield?", Then: ordinaryPonyFlicker, Carry: []uuid.UUID{t.ID}}.Apply(ctx)
}

// ordinaryPonyFlicker is the "yes": the creature is exiled, and comes back
// under its owner's control as a new object (CR 400.7). An on-disk key:
// never renamed, never reused.
var ordinaryPonyFlicker = effects.MayYes("confirm/ordinary-pony-flicker", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	if len(r.Carry) == 0 || !effects.OnBattlefield(ctx.Game, r.Carry[0]) {
		return nil
	}
	return effects.ExileTarget{Target: r.Carry[0], ThenTail: ctx.ItemTail(ordinaryPonyExiled)}.Apply(ctx)
})

// ordinaryPonyExiled returns the exiled card. An on-disk key: never
// renamed, never reused.
var ordinaryPonyExiled = effects.CardTail("then/ordinary-pony-exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	c, ok := ctx.Game.LookupCardForEffect(o.IDs[0])
	if !ok {
		return nil
	}
	return effects.ReturnFromExile{Target: o.IDs[0], Controller: c.Owner, ThenTail: ctx.ItemTail(ordinaryPonyReturned)}.Apply(ctx)
})

// ordinaryPonyReturned records the new object as put onto the battlefield
// with this ability this turn. An on-disk key: never renamed, never reused.
var ordinaryPonyReturned = effects.EnteredTail("then/ordinary-pony-returned", func(ctx *effects.Context, entered uuid.UUID, _ game.TailOutcome) error {
	if entered != uuid.Nil {
		ctx.Game.NoteDoneThisTurn(ctx.Controller(), ordinaryPonyLabel+entered.String())
	}
	return nil
})
