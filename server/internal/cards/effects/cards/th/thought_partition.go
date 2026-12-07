package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Thought Partition — Sorcery {W} (Alchemy: Edge of Eternities, S82 GAP8
// g005, #6479):
//
//	"Target opponent reveals all nonland cards in their hand. You may choose
//	 one of those cards. If you do, it perpetually becomes white and its mana
//	 cost perpetually becomes {5}."
//
// The reveal is Juggernaut Peddler's: only the nonland cards are shown, then
// the pick is made from them and the card stays in the hand. The changes are
// S7-04's colour and S8-01's set mana cost, made at one timestamp: the card's
// mana value is 5 and its cast costs {5}; the cost's own colour is none and
// the white is applied on top of it (perpetual_mana_cost.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8c03643f-a0f2-4645-afc5-4c3f0f2da104",
		Name:         "Thought Partition",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			target := effects.TargetedPlayer(ctx)
			if target == uuid.Nil {
				return nil
			}
			p := ctx.Game.PlayerByIDForEffect(target)
			if p == nil || p.Hand == nil {
				return nil
			}
			var nonland []uuid.UUID
			for _, c := range p.Hand.Cards {
				if !c.IsLand() {
					nonland = append(nonland, c.InstanceID)
				}
			}
			if len(nonland) > 0 {
				ctx.Game.RevealForEffect(game.RevealSpec{Player: target, Source: item.SourceCardID, Cards: nonland,
					Reason: "Thought Partition — reveal all nonland cards in your hand"})
			}
			return effects.ChooseFromRevealedHand{
				Player:   target,
				Filter:   effects.Nonland(),
				Label:    "nonland card",
				Keep:     true,
				Optional: true,
				Revealed: true,
				Then:     thoughtPartitionChanged,
			}.Apply(ctx)
		},
	})
}

var thoughtPartitionChanged = effects.RevealedPickThen("revealed-pick/thought-partition-perpetual",
	func(ctx *effects.Context, pick game.RevealedPick) error {
		if len(pick.Chosen) == 0 {
			return nil
		}
		return effects.PerpetuallyModifyCard(ctx, pick.Chosen[0].InstanceID, game.SetColorsMod(ctx.TextColor("W")), game.SetManaCostMod("{5}"))
	})
