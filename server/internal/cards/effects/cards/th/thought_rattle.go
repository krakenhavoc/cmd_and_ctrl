package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Thought Rattle — Sorcery {U}{B} (Alchemy: Bloomburrow, S82 GAP7
// f118, #6479):
//
//	"Target opponent reveals each nonland card in their hand. You choose one
//	 of those cards. Exile that card.
//	 Threshold — If seven or more cards are in your graveyard, seek a Rat card.
//	 It perpetually gains "This spell costs {1} less to cast."
//	 You gain 1 life for each Rat card in your hand."
//
// The exile pick is the revealed-hand pick; what follows runs once it has been
// made, in printed order. Threshold is read then, and the sought Rat is the one
// that gets the perpetual cost reduction (S7-04, game/perpetual_cost.go), so it
// costs {1} less in the hand and every other zone. The life counts the Rat cards
// in your hand after the seek, a Rat you already held included.
//
// No simplification.
var thoughtRattleThen = effects.RevealedPickThen("revealed-pick/gap7-f118-thought-rattle",
	func(ctx *effects.Context, _ game.RevealedPick) error {
		g := ctx.Game
		me := ctx.Controller()
		rat := ctx.TextSubtype("Rat")
		isRat := func(c game.Card) bool { return c.HasSubtype(rat) }
		if effects.FraThresholdMet(g, me) {
			ids := effects.SeekPick(ctx, me, isRat, 1)
			if len(ids) > 0 {
				if err := g.TakeFromLibraryToHandKeyedForEffect(me, ids, game.KeyedTail{}); err != nil {
					return err
				}
				if err := effects.PerpetuallyModifyCard(ctx, ids[0], game.PerpetualCostLessMod(1)); err != nil {
					return err
				}
			}
		}
		n := 0
		if p := g.PlayerByIDForEffect(me); p != nil && p.Hand != nil {
			for _, c := range p.Hand.Cards {
				if isRat(c) {
					n++
				}
			}
		}
		if n == 0 {
			return nil
		}
		return effects.GainLife{Amount: n}.Apply(ctx)
	})

func init() {
	effects.Register(effects.Spec{
		OracleID:     "c4dc8757-2b54-44ed-ba21-b3917f193085",
		Name:         "Thought Rattle",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ChooseFromRevealedHand{
				Player: effects.TargetedPlayer(ctx),
				Filter: effects.Nonland(),
				Label:  "nonland card",
				Exile:  true,
				Then:   thoughtRattleThen,
			}.Apply(ctx)
		},
	})
}
