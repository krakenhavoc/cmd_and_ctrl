package cardsri

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ring of Ma'rûf — Artifact {5} (Arabian Nights, S82 OLD batch 891, #5641):
//
//	"{5}, {T}, Exile this artifact: The next time you would draw a card this
//	 turn, instead put a card you own from outside the game into your hand."
//
// Aladdin's Lamp's one-shot draw replacement (ModNextDrawInstead) with a body
// that asks the owner to pick a card from outside the game (their sideboard, or
// the card database for a deck that seated none, ADR 0198) and puts it into their
// hand, unrevealed, as Mastermind's Acquisition does. The replaced draw is
// cancelled whether or not a card is found (a closed pool finds nothing, CR
// 400.11); the rest of a "draw two" goes on after the pick. The exile is a cost,
// so the replacement outlives the Ring.
//
// No simplification.
func init() {
	const label = "Ring of Ma'rûf — the next time you would draw a card this turn, instead put a card you own from outside the game into your hand"
	effects.Register(effects.Spec{
		OracleID:     "c79b9187-cbfe-43a0-bdc8-4f7e0d215607",
		Name:         "Ring of Ma'rûf",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{5}, {T}, Exile this artifact: The next time you would draw a card this turn, instead put a card you own from outside the game into your hand.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{5}"), effects.TapCost(), effects.ExileThis()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				g.NextDrawInsteadForEffect(item.SourceCardID, item.Controller, item.Controller, ringOfMarufBody, 0, label)
				return nil
			},
		}},
	})
}

// ringOfMarufBody is the replacement's body. An on-disk key.
var ringOfMarufBody = game.RegisterNextDrawBody("old-b891/ring-of-maruf", func(g *game.Game, drawer, source uuid.UUID, _ int, done game.DrawDone) error {
	queued := g.QueueOutsidePickForEffect(game.OutsidePickPrompt{
		Player:   drawer,
		Source:   source,
		Question: "Ring of Ma'rûf — put a card you own from outside the game into your hand",
		Min:      1,
		Max:      1,
		Keyed:    ringOfMarufPick,
		Carry:    []uuid.UUID{done.Park(g)},
	})
	if !queued {
		return done.Run(g)
	}
	return nil
})

// ringOfMarufPick brings the chosen card into the hand, then pays the parked
// draw. An on-disk key.
var ringOfMarufPick = game.RegisterOutsidePick("outside-pick/old-b891-ring-of-maruf", nil, func(g *game.Game, r game.CardsChosen) error {
	if len(r.Carry) == 0 {
		return nil
	}
	if r.Answered {
		if picked := g.StillOutsideForEffect(r.Chooser, r.Picked); len(picked) > 0 {
			if err := g.BringFromOutsideForEffect(r.Chooser, picked[0]); err != nil {
				return err
			}
		}
	}
	return game.DrawDoneByID(r.Carry[0]).Run(g)
})
