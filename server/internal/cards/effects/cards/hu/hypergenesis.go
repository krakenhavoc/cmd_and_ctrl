package cardshu

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hypergenesis — Sorcery (Time Spiral, S82 OLD gap batch d096, #5596):
//
//	"Suspend 3—{1}{G}{G}
//	 Starting with you, each player may put an artifact, creature, enchantment,
//	 or land card from their hand onto the battlefield. Repeat this process until
//	 no one puts a card onto the battlefield."
//
// Eureka's rounds with the narrower card list: an artifact, creature,
// enchantment or land card, so a planeswalker, a battle, an instant or a sorcery
// in hand is never offered. Rounds go in APNAP order starting with the one who
// cast it (CR 101.4; on a suspended cast, whoever cast it for free). A player
// with no such card in hand is not asked, "may" is a floor of zero, each pick
// enters at once so the next player sees it, and the abilities it triggers wait
// until Hypergenesis has finished resolving. A round in which nobody puts a card
// ends the spell. The players still to ask and whether a card was put this round
// ride the prompts as data, so a table waiting on any seat is a restore point.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "cf288b0a-a343-4ef7-ba02-4f83a6dabeaf",
		Name:           "Hypergenesis",
		Completeness:   effects.CompletenessFull,
		SpecialActions: []game.SpecialAction{effects.Suspend(3, "{1}{G}{G}")},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return hypergenesisAskNext(ctx, hypergenesisOrder(ctx), false)
		},
	})
}

// hypergenesisOrder is the players of one round: the caster first, then turn
// order from them.
func hypergenesisOrder(ctx *effects.Context) []uuid.UUID {
	all := effects.ApnapPlayers(ctx.Game)
	at := max(slices.Index(all, ctx.Controller()), 0)
	return append(slices.Clone(all[at:]), all[:at]...)
}

func hypergenesisCandidates(g *game.Game, player uuid.UUID) []uuid.UUID {
	return effects.HandCardsMatching(g, player, effects.Or(effects.Artifact(), effects.Creature(), effects.Enchantment(), effects.Land()))
}

// hypergenesisAskNext asks the next player (in this round) whose hand holds a
// matching card; with none left it starts another round if a card was put in
// this one, and ends otherwise.
func hypergenesisAskNext(ctx *effects.Context, order []uuid.UUID, put bool) error {
	g, item := ctx.Game, ctx.Item
	for i, player := range order {
		candidates := hypergenesisCandidates(g, player)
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
			Question:    "Hypergenesis — you may put an artifact, creature, enchantment, or land card from your hand onto the battlefield",
			Destination: game.ChooseOntoBattlefield, // #8329
			Cards:       candidates,
			Min:         0,
			Max:         1,
			ThenKey:     hypergenesisPick,
			LiveZone:    game.ZoneHand,
			Carry:       effects.PackIDLists(order[i+1:], flag),
			Asked:       game.NewAskedItem(item),
		})
		return nil
	}
	if put {
		return hypergenesisAskNext(ctx, hypergenesisOrder(ctx), false)
	}
	return nil
}

var hypergenesisPick game.ChooseCardsThen

func init() {
	hypergenesisPick = effects.AskedPick("choose-cards/old-d096-hypergenesis-pick", func(ctx *effects.Context, r game.CardsChosen) error {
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
		return hypergenesisAskNext(ctx, rest, put)
	})
}
