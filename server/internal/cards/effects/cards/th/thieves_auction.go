package cardsth

import (
	"errors"
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Thieves' Auction — Sorcery {4}{R}{R}{R} (Eighth Edition, S82, #5607):
//
//	"Exile all nontoken permanents. Starting with you, each player chooses
//	 one of the exiled cards and puts it onto the battlefield tapped under
//	 their control. Repeat this process until all cards exiled this way have
//	 been chosen."
//
// Every nontoken permanent is exiled as one event; "the cards exiled this
// way" are the ones that reached exile (CR 400.7: one a replacement sent
// elsewhere is not among them). Then the living players take turns, the
// caster first and then in turn order (CR 101.4), each choosing one card
// still in the pool. The pick enters tapped under the chooser's control at
// once, so the next player sees it, and the next player is asked only once
// that entry has finished (an entry that asks a question of its own, a
// Clone's copy choice, waits for its answer). The walk goes round the table
// until the pool is empty. The players in the order the next round asks
// them and the cards still to be chosen ride every prompt and tail as data,
// so a table waiting on any seat is a restore point. A player who leaves
// the game is skipped from then on (CR 800.4a).
//
// No simplification.
func init() {
	thievesAuctionExiled = effects.CardTail("tail/thieves-auction-exiled", func(ctx *effects.Context, o game.TailOutcome) error {
		return thievesAuctionAsk(ctx, effects.SeatsFromController(ctx.Game, ctx.Controller()), o.IDs)
	})
	thievesAuctionPick = effects.AskedPick("choose-cards/thieves-auction-pick", thievesAuctionPicked)
	thievesAuctionEntered = effects.CardTail("tail/thieves-auction-entered", func(ctx *effects.Context, o game.TailOutcome) error {
		lists := effects.UnpackIDLists(o.Tail.Carry)
		for len(lists) < 2 {
			lists = append(lists, nil)
		}
		return thievesAuctionAsk(ctx, lists[0], lists[1])
	})
	effects.Register(effects.Spec{
		OracleID:     "230ee0b4-eb75-457f-b171-72d585cfb5aa",
		Name:         "Thieves' Auction",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			var ids []uuid.UUID
			for _, c := range effects.MatchingBattlefield(ctx, effects.Not(effects.IsTokenPredicate())) {
				ids = append(ids, c.InstanceID)
			}
			if len(ids) == 0 {
				return nil
			}
			return ctx.Game.ExileCardsKeyedForEffect(ids, ctx.ItemTail(thievesAuctionExiled))
		},
	})
}

// thievesAuctionExiled starts the walk over the cards that reached exile.
var thievesAuctionExiled game.TailRef

// thievesAuctionPick is one player's choice of one exiled card.
var thievesAuctionPick game.ChooseCardsThen

// thievesAuctionEntered asks the next player once the chosen card's entry
// has finished.
var thievesAuctionEntered game.TailRef

// thievesAuctionPool is the cards of the pool still in exile: one that has
// left exile since (CR 400.7) can no longer be chosen.
func thievesAuctionPool(g *game.Game, pool []uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, id := range pool {
		if z := g.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneExile {
			out = append(out, id)
		}
	}
	return out
}

// thievesAuctionAsk asks the first living player of `order` to choose one
// card of `pool`; the rest of the order, then that player, is the order the
// walk goes on in. An empty pool ends the spell.
func thievesAuctionAsk(ctx *effects.Context, order, pool []uuid.UUID) error {
	g := ctx.Game
	pool = thievesAuctionPool(g, pool)
	if len(pool) == 0 {
		return nil
	}
	living := effects.ApnapPlayers(g)
	for i, player := range order {
		if !slices.Contains(living, player) {
			continue
		}
		next := append(slices.Clone(order[i+1:]), player)
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:  player,
			Source:   ctx.Source(),
			Question: "Thieves' Auction — choose one of the exiled cards to put onto the battlefield tapped under your control",
			Cards:    pool,
			Min:      1,
			Max:      1,
			ThenKey:  thievesAuctionPick,
			LiveZone: game.ZoneExile,
			Carry:    effects.PackIDLists(next, pool),
			Asked:    game.NewAskedItem(ctx.Item),
		})
		return nil
	}
	return nil
}

// thievesAuctionPicked puts the chosen card onto the battlefield tapped
// under the chooser's control and, once it has entered, asks the next
// player. A pick withdrawn because its card left exile asks the same
// player again over what is left.
func thievesAuctionPicked(ctx *effects.Context, r game.CardsChosen) error {
	lists := effects.UnpackIDLists(r.Carry)
	for len(lists) < 2 {
		lists = append(lists, nil)
	}
	next, pool := lists[0], lists[1]
	var picked uuid.UUID
	for _, id := range r.Picked {
		if slices.Contains(pool, id) {
			picked = id
			break
		}
	}
	if picked == uuid.Nil {
		// The chooser is last in `next`; ask them again first.
		again := next
		if n := len(next); n > 0 {
			again = append([]uuid.UUID{next[n-1]}, next[:n-1]...)
		}
		return thievesAuctionAsk(ctx, again, pool)
	}
	rest := slices.DeleteFunc(slices.Clone(pool), func(id uuid.UUID) bool { return id == picked })
	tail := ctx.ItemTail(thievesAuctionEntered)
	tail.Carry = effects.PackIDLists(next, rest)
	// The tail runs on every outcome, a card no longer in exile included
	// (it is told nothing entered), so the walk goes on from there.
	if err := ctx.Game.ReturnFromExileToBattlefieldKeyedForEffect(picked, r.Chooser, true, tail); err != nil && !errors.Is(err, game.ErrCardNotFound) {
		return err
	}
	return nil
}
