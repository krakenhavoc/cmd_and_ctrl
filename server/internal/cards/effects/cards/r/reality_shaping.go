package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Reality Shaping — Phenomenon (Planechase, GAP7 seam S7-01, #6479):
//
//	"When you encounter Reality Shaping, starting with you, each player
//	 may put a permanent card from their hand onto the battlefield. (Then
//	 planeswalk away from this phenomenon.)"
//
// A phenomenon (CR 312, ADR 0216 slice 5). Show and Tell's shape: one pick
// per player, starting with the planar controller and then in turn order,
// each seeing the earlier picks; a player with no permanent card in hand
// is not asked, and "may" is a floor of zero. The picks enter together
// (CR 603.6a), each put by its owner (CR 110.2a). The picks and the
// players still to ask ride the prompts as data, so a table waiting on any
// seat is a restore point; the phenomenon stays face up until the last
// answer (CR 704.6f).
//
// The prompt declares that the pick goes onto the battlefield (#8324).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3fc15821-1add-4321-aecd-33f8a8c5f9a7",
		Name:         "Reality Shaping",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouEncounterThis("Reality Shaping — starting with you, each player may put a permanent card from their hand onto the battlefield",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return realityShapingAskNext(ctx, effects.PlayersInTurnOrderFrom(g, item.Controller), nil)
				}),
		},
	})
}

// realityShapingAskNext asks the next player, from the planar controller
// in turn order, whose hand holds a permanent card; once nobody is left it
// puts every pick onto the battlefield together.
func realityShapingAskNext(ctx *effects.Context, order, picks []uuid.UUID) error {
	g, item := ctx.Game, ctx.Item
	for i, player := range order {
		candidates := effects.HandCardsMatching(g, player, effects.Permanent())
		if len(candidates) == 0 {
			continue
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:  player,
			Source:   item.SourceCardID,
			Question: "Reality Shaping — you may put a permanent card from your hand onto the battlefield",
			Cards:    candidates,
			Min:      0,
			Max:      1,
			// #8324: the pick is put, not given up, so a seat's reader
			// prices it as what enters.
			Destination: game.ChooseOntoBattlefield,
			ThenKey:     realityShapingPick,
			LiveZone:    game.ZoneHand,
			Carry:       effects.PackIDLists(order[i+1:], picks),
			Asked:       game.NewAskedItem(item),
		})
		return nil
	}
	entries := make([]game.BatchEntry, 0, len(picks))
	for _, id := range picks {
		if z := g.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneHand {
			entries = append(entries, game.BatchEntry{CardID: id, From: game.ZoneHand})
		}
	}
	if len(entries) == 0 {
		return nil
	}
	return g.PutOntoBattlefieldTogetherKeyedForEffect(entries, game.ZoneEntryOptions{PutByEnteringPlayer: true}, game.KeyedTail{})
}

// realityShapingPick is one player's pick answered. Registered in init
// because it asks the next player, which names the key again.
var realityShapingPick game.ChooseCardsThen

func init() {
	realityShapingPick = effects.AskedPick("choose-cards/reality-shaping-pick", func(ctx *effects.Context, r game.CardsChosen) error {
		lists := effects.UnpackIDLists(r.Carry)
		for len(lists) < 2 {
			lists = append(lists, nil)
		}
		rest, picks := lists[0], lists[1]
		return realityShapingAskNext(ctx, rest, append(append([]uuid.UUID(nil), picks...), r.Picked...))
	})
}
