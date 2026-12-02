package cardsth

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tide of War — Enchantment {4}{R}{R} (Champions of Kamigawa, #5603):
//
//	"Whenever one or more creatures block, flip a coin. If you win the flip,
//	 each blocking creature is sacrificed by its controller. If you lose the
//	 flip, each blocked creature is sacrificed by its controller."
//
// One trigger for the whole declaration however many creatures, and however
// many defending players, block (CR 603.2c): the first completed declaration of
// the step that names a blocker. The flip is called by Tide of War's controller;
// as it settles, the creatures then blocking, or the attackers then blocked
// (the record outlives a blocker that has left, CR 509.1h), are sacrificed
// together by their controllers.
func init() {
	tideOfWarFlipped = effects.CoinFlipThen("coin-flip/old-d120-tide-of-war", func(ctx *effects.Context, r game.CoinFlipped) error {
		g := ctx.Game
		var ids []uuid.UUID
		if effects.WonFirstFlip(r) {
			for _, c := range g.BattlefieldCardsForEffect() {
				if c.IsCreature() && len(c.BlockedAttackers()) > 0 {
					ids = append(ids, c.InstanceID)
				}
			}
		} else {
			for _, c := range g.BattlefieldCardsForEffect() {
				if c.IsCreature() && g.BlockedAttackerForEffect(c.InstanceID) {
					ids = append(ids, c.InstanceID)
				}
			}
		}
		if len(ids) == 0 {
			return nil
		}
		return g.SacrificeAllKeyedForEffect(uuid.Nil, slices.Clone(ids), game.KeyedTail{})
	})
	const label = "Tide of War — flip a coin"
	effects.Register(effects.Spec{
		OracleID:     "cb14b713-55e9-40cb-b769-6abe8e359580",
		Name:         "Tide of War",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBlockersDeclared, tideOfWarFirstBlock, label, func(g *game.Game, item *game.StackItem) error {
				g.FlipCoinForEffect(game.CoinFlipSpec{
					Flipper:  item.Controller,
					Source:   item.SourceCardID,
					Question: "Tide of War — flip a coin",
					ThenKey:  tideOfWarFlipped,
					Asked:    game.NewAskedItem(item),
				})
				return nil
			}),
		},
	})
}

var tideOfWarFlipped game.CoinFlipThen

// tideOfWarFirstBlock is "one or more creatures block": a completed block
// declaration with a blocker, the first of the declaration step to have one.
func tideOfWarFirstBlock(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventBlockersDeclared || ev.Amount <= 0 {
		return false
	}
	for _, prev := range g.EventsThisTurn() {
		if prev.Seq >= ev.Seq {
			break
		}
		if prev.Kind == game.EventBlockersDeclared && prev.Amount > 0 {
			return false
		}
	}
	return true
}
