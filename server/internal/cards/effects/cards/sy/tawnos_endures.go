package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tawnos Endures — Instant {W} (Alchemy: The Brothers' War, S82 GAP8 g007,
// #6479):
//
//	"Exile target creature. It gains 'At the beginning of your upkeep, if
//	 this card is exiled, it perpetually gets +1/+1, then you may put it onto
//	 the battlefield.'"
//
// The gained trigger is an exile bundle this card registers (ADR 0093), given
// to the card as it lands in exile by the resolved effect (Card.ExileGrants,
// ADR 0219): not perpetual, so the card loses it the moment it leaves exile
// (CR 400.7), and the declared-zone harvest fires it from exile (S8-02). "Your
// upkeep" is its owner's. The +1/+1 is unconditional; putting it onto the
// battlefield is the owner's choice, under the owner's control. A token,
// which ceases to exist in exile, gets nothing.
//
// No simplification.
func init() {
	const key = "tawnos-endures/upkeep-return"
	landed := effects.CardTail("tawnos-endures/exiled", func(ctx *effects.Context, o game.TailOutcome) error {
		for _, id := range o.IDs {
			ctx.Game.GrantAbilityToExiledCardForEffect(id, ctx.Source(), ctx.Controller(), key)
		}
		return nil
	})
	effects.Register(effects.Spec{
		OracleID:     "6be1555e-6af9-400c-88b0-81e2be4429df",
		Name:         "Tawnos Endures",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{RemovesByExile: true, Answers: game.AnswerProtect | game.AnswerRemove},
		Targets:      effects.TargetCreature("target creature"),
		Grants: []effects.AbilityGrant{{
			Key:  key,
			Zone: game.ZoneExile,
			Triggered: []game.TriggeredAbility{
				effects.InExile(effects.AtYourUpkeep("Tawnos Endures' gift — it perpetually gets +1/+1, then you may put it onto the battlefield",
					effects.Gap8GrowThenMayReturnFromExile)),
			},
			Text: "At the beginning of your upkeep, if this card is exiled, it perpetually gets +1/+1, then you may put it onto the battlefield.",
		}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := effects.FirstLegalTarget(ctx)
			if !ok || t.Kind != game.TargetCard {
				return nil
			}
			return effects.ExileTarget{Target: t.ID, ThenTail: ctx.Tail(landed)}.Apply(ctx)
		},
	})
}
