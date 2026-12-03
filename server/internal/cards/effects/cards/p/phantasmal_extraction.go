package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Phantasmal Extraction — Sorcery {1}{B} (Alchemy: Lost Caverns of Ixalan,
// S82 GAP7 f096, #6479):
//
//	"If you weren't the starting player, this spell costs {1} less to cast.
//	 Target opponent reveals each nonland card in their hand with mana value
//	 4 or less. Choose a card revealed this way or a card in their graveyard.
//	 Exile that card."
//
// Agonizing Remorse's pick with the reveal narrowed to the printed set: the
// matching cards are revealed to the table (a reveal is not a zone change),
// then the caster chooses one of them or any card in the opponent's
// graveyard and exiles it. With nothing revealed and an empty graveyard
// nothing happens (CR 609.3).
//
// No simplification.
func init() {
	small := effects.And(effects.Nonland(), effects.ManaValueLE(4))
	effects.Register(effects.Spec{
		OracleID:          "5f42d609-1d6b-4fd1-aef9-68cae106eab0",
		Name:              "Phantasmal Extraction",
		Completeness:      effects.CompletenessFull,
		SelfCostModifiers: []game.CostModifier{effects.OldF096NotStartingPlayerCost()},
		Targets:           effects.TargetPlayer("target opponent", effects.Opponent()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			opp := effects.TargetedPlayer(ctx)
			p := ctx.Game.PlayerByIDForEffect(opp)
			if opp == uuid.Nil || p == nil || p.Hand == nil {
				return nil
			}
			var revealed []uuid.UUID
			for _, c := range p.Hand.Cards {
				if small(ctx.Game, ctx.Controller(), c) {
					revealed = append(revealed, c.InstanceID)
				}
			}
			if len(revealed) > 0 {
				ctx.Game.RevealForEffect(game.RevealSpec{Player: opp, Source: item.SourceCardID, Cards: revealed,
					Reason: "Phantasmal Extraction — reveal each nonland card in your hand with mana value 4 or less"})
			}
			return effects.ChooseFromRevealedHand{
				Player:        opp,
				Filter:        small,
				Label:         "revealed card",
				Exile:         true,
				Revealed:      true,
				FromGraveyard: true,
			}.Apply(ctx)
		},
	})
}
