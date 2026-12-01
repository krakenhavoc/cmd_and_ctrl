package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Thieves' Auction — Sorcery {4}{R}{R}{R} (Eighth Edition, #5607):
//
//	"Exile all nontoken permanents. Starting with you, each player chooses one
//	 of the exiled cards and puts it onto the battlefield tapped under their
//	 control. Repeat this process until all cards exiled this way have been
//	 chosen."
//
// Every nontoken permanent goes to exile together (ExileAllMatching, whose
// tail is told the cards that really reached exile: a commander its owner moved
// to the command zone is not among them, CR 903.9a). The pool is those cards,
// whoever owned them. Picks go round the table in turn order starting with the
// caster, one card each: a prompt over the cards still in exile, answered by
// the player whose turn it is to pick, whose card then enters tapped under
// their control (an entry that stops to ask something finishes before the next
// player is asked). The round starts again at the caster once everyone has
// picked, until no card is left, so a player who is gone is skipped and nobody
// is asked about an empty pool.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "230ee0b4-eb75-457f-b171-72d585cfb5aa",
		Name:         "Thieves' Auction",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepAllPermanents, How: game.SweepExile, Partial: true}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ExileAllMatching{
				Match:    effects.Not(effects.IsTokenPredicate()),
				ThenTail: ctx.Tail(thievesAuctionExiled),
			}.Apply(ctx)
		},
	})
}

// thievesAuctionExiled starts the picks once the permanents are exiled: the
// cards that really reached exile are the pool. An on-disk key: never
// renamed, never reused.
var thievesAuctionExiled = effects.CardTail("then/s82-old-c024-thieves-auction-exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	return thievesAuctionAsk(ctx.Game, o.Tail.Player, o.Tail.Source, 0, o.IDs)
})

// thievesAuctionAsk asks the player whose turn it is to pick: the `pick`-th
// seat counting from the caster in turn order, skipping seats that have left
// the game. A pool with nothing left in exile ends the process.
func thievesAuctionAsk(g *game.Game, caster, source uuid.UUID, pick int, pool []uuid.UUID) error {
	var left []uuid.UUID
	for _, id := range pool {
		if z := g.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneExile {
			left = append(left, id)
		}
	}
	if len(left) == 0 {
		return nil
	}
	var order []uuid.UUID
	start := -1
	for i, p := range g.Seats {
		if p != nil && p.ID == caster {
			start = i
		}
	}
	if start < 0 {
		return nil
	}
	for i := range g.Seats {
		p := g.Seats[(start+i)%len(g.Seats)]
		if p != nil && !p.Eliminated {
			order = append(order, p.ID)
		}
	}
	if len(order) == 0 {
		return nil
	}
	picker := order[pick%len(order)]
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:   picker,
		Source:    source,
		Question:  "Thieves' Auction — choose one of the exiled cards to put onto the battlefield tapped under your control",
		Cards:     left,
		Min:       1,
		Max:       1,
		LiveZone:  game.ZoneExile,
		ThenKey:   thievesAuctionPicked,
		Carry:     append([]uuid.UUID{caster}, left...),
		CarryNums: []int{pick},
	})
	return nil
}

// thievesAuctionPicked puts the chosen card onto the battlefield tapped under
// the picker's control, then asks the next player. An on-disk key: never
// renamed, never reused.
var thievesAuctionPicked game.ChooseCardsThen

func init() {
	thievesAuctionPicked = effects.AskedPick("choose-cards/s82-old-c024-thieves-auction-pick", func(ctx *effects.Context, r game.CardsChosen) error {
		if len(r.Carry) == 0 || len(r.Nums) == 0 {
			return nil
		}
		caster, pool, pick := r.Carry[0], r.Carry[1:], r.Nums[0]
		var rest []uuid.UUID
		var chosen uuid.UUID
		if len(r.Picked) > 0 {
			chosen = r.Picked[0]
		}
		for _, id := range pool {
			if id != chosen {
				rest = append(rest, id)
			}
		}
		if chosen == uuid.Nil {
			// The picker could not answer (they left the game): nobody gets the card.
			return thievesAuctionAsk(ctx.Game, caster, r.Source, pick+1, rest)
		}
		tail := game.KeyedTail{Ref: thievesAuctionNext, Player: caster, Source: r.Source, N: pick + 1, Carry: rest}
		return ctx.Game.ReturnFromExileToBattlefieldKeyedForEffect(chosen, r.Chooser, true, tail)
	})
}

// thievesAuctionNext asks the next player once the last pick has entered (or
// failed to). An on-disk key: never renamed, never reused.
var thievesAuctionNext game.TailRef

func init() {
	thievesAuctionNext = effects.CardTail("then/s82-old-c024-thieves-auction-next", func(ctx *effects.Context, o game.TailOutcome) error {
		return thievesAuctionAsk(ctx.Game, o.Tail.Player, o.Tail.Source, o.Tail.N, o.Tail.Carry)
	})
}
