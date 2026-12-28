package cardsdi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dimensional Breach — Sorcery {5}{W}{W} (Scourge, S82 older-set gap d027,
// #5608):
//
//	"Exile all permanents. For as long as any of those cards remain exiled, at
//	 the beginning of each player's upkeep, that player returns one of the
//	 exiled cards they own to the battlefield."
//
// Thieves' Auction's keyed exile: the cards that reached exile (CR 400.7) are
// the pool, and a tail schedules a delayed trigger for the next upkeep, whoever's
// it is, carrying the pool. When it fires (CR 603.7) it first schedules the next
// one if any of the cards are still exiled (so it stops once none remain), then
// the player whose upkeep it is returns one of the pool cards THEY OWN: no card
// of theirs, nothing; one, it returns; several, they choose. A token exiled
// ceased to exist and is not in the pool; a card that has left exile is skipped
// (CR 400.7). The cards return under their owner's control, untapped.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "70d4f764-fca1-477a-9b0f-bbfcc1f7dfb1",
		Name:         "Dimensional Breach",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepAllPermanents, How: game.SweepExile}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ExileAllMatching{Match: effects.Permanent(), ThenTail: ctx.ItemTail(dimensionalBreachExiled)}.Apply(ctx)
		},
	})
}

const dimensionalBreachLabel = "Dimensional Breach — that player returns one of the exiled cards they own to the battlefield"

// dimensionalBreachExiled schedules the first upkeep trigger over the cards that
// reached exile. An on-disk key: never renamed, never reused.
var dimensionalBreachExiled = effects.CardTail("tail/dimensional-breach-exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	// Under shared team turns each active player's upkeep triggers it (CR
	// 805.4d), so one trigger waits for each player's.
	if len(ctx.Game.ActivePlayersLocked()) > 1 {
		for _, p := range ctx.Game.Seats {
			if p != nil && !p.Eliminated {
				if err := dimensionalBreachSchedule(ctx, o.IDs, p.ID); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return dimensionalBreachSchedule(ctx, o.IDs, uuid.Nil)
})

// dimensionalBreachReturnOne returns the one card and not the others of a
// melded or merged permanent, which an exile return would bring with it: each
// is one of "the exiled cards" by itself.
func dimensionalBreachReturnOne(g *game.Game, id, player uuid.UUID) error {
	return g.PutOntoBattlefieldTogetherKeyedForEffect([]game.BatchEntry{{CardID: id, From: game.ZoneExile}},
		game.ZoneEntryOptions{Controller: player}, game.KeyedTail{})
}

// dimensionalBreachPick is the upkeep player's choice among several of their own
// exiled cards.
var dimensionalBreachPick = effects.AskedPick("choose-cards/dimensional-breach-pick", func(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	return dimensionalBreachReturnOne(ctx.Game, r.Picked[0], r.Chooser)
})

// dimensionalBreachBody runs at an upkeep. An on-disk key: never renamed, never
// reused.
var dimensionalBreachBody game.BodyRef

func init() {
	dimensionalBreachBody = game.DelayedBody("delayed/dimensional-breach-return", func(g *game.Game, item *game.StackItem, params game.EffectParams) error {
		ctx := effects.NewContext(g, item)
		var carried []uuid.UUID
		for _, t := range ctx.Targets() {
			if t.Kind == game.TargetCard {
				carried = append(carried, t.ID)
			}
		}
		pool := effects.CardsStillInExile(g, carried)
		if len(pool) == 0 {
			return nil
		}
		if err := dimensionalBreachSchedule(ctx, pool, params.Player); err != nil {
			return err
		}
		who := params.Player
		if who == uuid.Nil {
			who = effects.ActivePlayerIDOf(g)
		}
		player := g.PlayerByIDForEffect(who)
		if player == nil || player.Eliminated {
			return nil
		}
		var mine []uuid.UUID
		for _, id := range pool {
			if c, ok := g.LookupCardForEffect(id); ok && c.Owner == player.ID {
				mine = append(mine, id)
			}
		}
		switch len(mine) {
		case 0:
			return nil
		case 1:
			return dimensionalBreachReturnOne(g, mine[0], player.ID)
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:  player.ID,
			Source:   ctx.Source(),
			Question: "Dimensional Breach — choose one of the exiled cards you own to return to the battlefield",
			Cards:    mine,
			Min:      1,
			Max:      1,
			ThenKey:  dimensionalBreachPick,
			LiveZone: game.ZoneExile,
			Asked:    game.NewAskedItem(ctx.Item),
		})
		return nil
	}).PinsCards(game.ZoneExile)
}

// dimensionalBreachSchedule schedules the trigger for the next upkeep of
// `player`, or of any player when it is uuid.Nil, carrying the pool.
func dimensionalBreachSchedule(ctx *effects.Context, pool []uuid.UUID, player uuid.UUID) error {
	pool = effects.CardsStillInExile(ctx.Game, pool)
	if len(pool) == 0 {
		return nil
	}
	return effects.ScheduleDelayedTrigger{
		At:     game.StepUpkeep,
		TurnOf: player,
		Label:  dimensionalBreachLabel,
		Cards:  pool,
		Body:   dimensionalBreachBody,
		Params: game.EffectParams{Player: player},
	}.Apply(ctx)
}
