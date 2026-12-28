package cardsv

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Vengeful Rebirth — Sorcery {4}{R}{G} (Commander 2011, #5574):
//
//	"Return target card from your graveyard to your hand. If you return a
//	 nonland card to your hand this way, Vengeful Rebirth deals damage equal
//	 to that card's mana value to any target.
//	 Exile Vengeful Rebirth."
//
// Two target clauses, each judged on its own at resolution (CR 608.2b): with
// the card gone nothing is returned and no damage is dealt; with the damage
// target gone the card is still returned. The damage is dealt only if the
// card really reached the hand and is not a land, and its mana value is read
// from the card in the hand. The spell then exiles itself instead of going to
// the graveyard, even when the rest of it did nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "522297b1-493a-4c62-a82a-3017c44183e8",
		Name:         "Vengeful Rebirth",
		Completeness: effects.CompletenessFull,
		Targets: effects.Clauses(
			effects.TargetCardInGraveyard("target card from your graveyard", effects.YouOwn()),
			effects.TargetAny(),
		),
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				card, ok := ctx.ClauseTarget(0)
				if !ok || card.Kind != game.TargetCard {
					return nil
				}
				return effects.ReturnToHandThen(ctx.Game, []uuid.UUID{card.ID}, ctx.ItemTail(vengefulRebirthDamage))
			}),
			effects.Instruction(func(ctx *effects.Context) error {
				if effects.SourceIsNewObject(ctx.Game, ctx.Item) {
					return nil
				}
				return ctx.Game.ExileCardForEffect(ctx.Source())
			}),
		),
	})
}

// vengefulRebirthDamage is the damage, for a nonland card that reached a hand.
// An on-disk key: never renamed, never reused.
var vengefulRebirthDamage = effects.CardTail("vengeful-rebirth/returned", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	c, found := ctx.Game.LookupCardForEffect(o.IDs[0])
	dmg, ok := ctx.ClauseTarget(1)
	if !found || c.IsLand() || !ok {
		return nil
	}
	mv, known := ctx.Game.ManaValueForEffect(c)
	if !known || mv <= 0 {
		return nil
	}
	return effects.DealDamage{Source: ctx.Source(), Target: dmg.ID, Amount: mv}.Apply(ctx)
})
