package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Eureka — Sorcery {2}{G}{G} (Legends, S82 OLD batch 877, #5639):
//
//	"Starting with you, each player may put a permanent card from their hand
//	 onto the battlefield. Repeat this process until no one puts a card onto
//	 the battlefield."
//
// Rounds in APNAP order (CR 101.4, starting with the caster, who is the active
// player on a sorcery). A player with no permanent card in hand is not asked;
// "may" is a floor of zero. Each pick enters at once, so the next player sees
// it (this is not Show and Tell's simultaneous entry), and the abilities it
// triggers wait until Eureka has finished resolving. A round in which nobody
// puts a card ends the spell. The players still to ask and whether a card was
// put this round ride the prompts as data, so a table waiting on any seat is
// a restore point.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "917f2b4b-79ec-4ded-b4c8-cbcf363cb23b",
		Name:         "Eureka",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return eurekaAskNext(ctx, eurekaOrder(ctx), false)
		},
	})
}

// eurekaOrder is the players of one round: the caster first, then turn order
// from them.
func eurekaOrder(ctx *effects.Context) []uuid.UUID {
	all := effects.ApnapPlayers(ctx.Game)
	start := 0
	for i, id := range all {
		if id == ctx.Controller() {
			start = i
		}
	}
	out := make([]uuid.UUID, 0, len(all))
	for i := range all {
		out = append(out, all[(start+i)%len(all)])
	}
	return out
}

func eurekaCandidates(g *game.Game, player uuid.UUID) []uuid.UUID {
	return effects.HandCardsMatching(g, player, effects.Permanent())
}

// eurekaAskNext asks the next player (in this round) whose hand holds a
// permanent card; with none left it starts another round if a card was put
// in this one, and ends otherwise.
func eurekaAskNext(ctx *effects.Context, order []uuid.UUID, put bool) error {
	g, item := ctx.Game, ctx.Item
	for i, player := range order {
		candidates := eurekaCandidates(g, player)
		if len(candidates) == 0 {
			continue
		}
		var flag []uuid.UUID
		if put {
			flag = []uuid.UUID{item.SourceCardID}
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:     player,
			Source:      item.SourceCardID,
			Question:    "Eureka — you may put a permanent card from your hand onto the battlefield",
			Destination: game.ChooseOntoBattlefield, // #8329
			Cards:       candidates,
			Min:         0,
			Max:         1,
			ThenKey:     eurekaPick,
			LiveZone:    game.ZoneHand,
			Carry:       effects.PackIDLists(order[i+1:], flag),
			Asked:       game.NewAskedItem(item),
		})
		return nil
	}
	if put {
		return eurekaAskNext(ctx, eurekaOrder(ctx), false)
	}
	return nil
}

var eurekaPick game.ChooseCardsThen

func init() {
	eurekaPick = effects.AskedPick("choose-cards/eureka-pick", func(ctx *effects.Context, r game.CardsChosen) error {
		lists := effects.UnpackIDLists(r.Carry)
		for len(lists) < 2 {
			lists = append(lists, nil)
		}
		rest, put := lists[0], len(lists[1]) > 0
		for _, id := range r.Picked {
			if z := ctx.Game.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneHand {
				continue
			}
			if _, err := ctx.Game.PutFromHandOntoBattlefieldForEffect(id, game.HandEntryOptions{Controller: r.Chooser}); err != nil {
				return err
			}
			put = true
		}
		return eurekaAskNext(ctx, rest, put)
	})
}
