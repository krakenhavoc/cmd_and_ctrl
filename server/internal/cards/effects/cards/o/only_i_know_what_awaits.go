package cardso

import (
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Only I Know What Awaits — Scheme (Duskmourn Commander, GAP7 batch f216,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, for each card type among
//	 permanents your opponents control, you may put a permanent card of
//	 that type from your hand onto the battlefield."
//
// The card types among your opponents' permanents are read once as the
// trigger resolves (CR 608.2h). Then, type by type in a fixed order, the
// archenemy may choose one permanent card of that type from their hand
// not already chosen (an artifact creature counts for either type, once).
// The chosen cards are put onto the battlefield together at the end,
// under their owner's control.
//
// No simplification.
func init() {
	const name = "Only I Know What Awaits"
	// Registered here, not at package level: the pick asks the next type
	// through the prompt that names it (an initialization cycle as a var).
	onlyIKnowPick = effects.AskedPick("choose-cards/only-i-know-what-awaits-type", onlyIKnowPickBody)
	effects.Register(effects.Spec{
		OracleID:     "9df204e6-3c69-4e46-bb2a-8d6fbc644056",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — for each card type among permanents your opponents control, you may put a permanent card of that type from your hand onto the battlefield",
				func(g *game.Game, item *game.StackItem) error {
					var present []string
					board := g.BattlefieldCardsForEffect()
					for _, t := range onlyIKnowTypes {
						for _, c := range board {
							if g.IsOpponent(item.Controller, c.Controller) && c.HasCardType(t) {
								present = append(present, t)
								break
							}
						}
					}
					return onlyIKnowNext(effects.NewContext(g, item), present, nil)
				}),
		},
	})
}

// onlyIKnowTypes are the permanent card types (CR 110.4, 308), in the
// order they are asked.
var onlyIKnowTypes = []string{"artifact", "battle", "creature", "enchantment", "kindred", "land", "planeswalker"}

// onlyIKnowNext asks for the next type in `remaining` that the hand has a
// card for, or puts the `chosen` cards onto the battlefield once none is
// left.
func onlyIKnowNext(ctx *effects.Context, remaining []string, chosen []uuid.UUID) error {
	g, you := ctx.Game, ctx.Controller()
	for len(remaining) > 0 {
		t := remaining[0]
		remaining = remaining[1:]
		var cands []uuid.UUID
		for _, id := range effects.AllHandCardIDs(g, you) {
			c, ok := g.LookupCardForEffect(id)
			if !ok || !c.IsPermanent() || !c.HasCardType(t) || slices.Contains(chosen, id) {
				continue
			}
			cands = append(cands, id)
		}
		if len(cands) == 0 {
			continue
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:     you,
			Source:      ctx.Source(),
			Question:    "Only I Know What Awaits — you may put a " + t + " card from your hand onto the battlefield",
			Destination: game.ChooseOntoBattlefield, // #8329
			Cards:       cands,
			Min:         0,
			Max:         1,
			LiveZone:    game.ZoneHand,
			ThenKey:     onlyIKnowPick,
			Carry:       chosen,
			CarryWord:   strings.Join(remaining, ","),
			Asked:       game.NewAskedItem(ctx.Item),
		})
		return nil
	}
	if len(chosen) == 0 {
		return nil
	}
	return g.PutCardsFromHandOntoBattlefieldKeyedForEffect(chosen, game.HandEntryOptions{}, game.KeyedTail{})
}

// onlyIKnowPick adds the card chosen for one type and asks the next. An
// on-disk key: never renamed, never reused.
var onlyIKnowPick game.ChooseCardsThen

func onlyIKnowPickBody(ctx *effects.Context, r game.CardsChosen) error {
	chosen := append([]uuid.UUID(nil), r.Carry...)
	chosen = append(chosen, r.Picked...)
	var remaining []string
	if r.Word != "" {
		remaining = strings.Split(r.Word, ",")
	}
	return onlyIKnowNext(ctx, remaining, chosen)
}
