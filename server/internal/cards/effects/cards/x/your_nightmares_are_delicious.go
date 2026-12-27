package cardsx

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Your Nightmares Are Delicious — Scheme (Duskmourn Commander, GAP7 batch f218,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, each opponent who has more than five
//	 cards in hand discards cards equal to the difference. Then if fewer than
//	 three cards were discarded this way, you draw three cards."
//
// Each opponent in APNAP order who has more than five cards as they are asked
// discards the difference, of their own choice (CR 701.9a), one prompt at a
// time; the cards actually discarded are tallied across the table. The "then"
// runs once every opponent is settled: with fewer than three cards discarded
// in all (none included) the archenemy draws three.
//
// No simplification.
func init() {
	const name = "Your Nightmares Are Delicious"
	effects.Register(effects.Spec{
		OracleID:     "d7d6f6e0-70c7-4623-bccc-bf0f73e0513d",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 3},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — each opponent with more than five cards in hand discards the difference; if fewer than three were discarded, you draw three",
				func(g *game.Game, item *game.StackItem) error {
					var opponents []uuid.UUID
					for _, seat := range effects.ApnapLivingSeats(g) {
						if g.IsOpponent(item.Controller, seat) {
							opponents = append(opponents, seat)
						}
					}
					return yourNightmaresNext(g, item, opponents, nil)
				}),
		},
	})
}

// yourNightmaresNext asks the first of `remaining` who holds more than five
// cards, or, with none left, makes the "then" draw. `discarded` is every card
// discarded this way so far.
func yourNightmaresNext(g *game.Game, item *game.StackItem, remaining, discarded []uuid.UUID) error {
	for len(remaining) > 0 {
		seat := remaining[0]
		remaining = remaining[1:]
		p := g.PlayerByIDForEffect(seat)
		if p == nil || p.Hand == nil || p.Hand.Size() <= 5 {
			continue
		}
		return g.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
			Player:   seat,
			Source:   item.SourceCardID,
			N:        p.Hand.Size() - 5,
			Question: "Your Nightmares Are Delicious — discard cards equal to the difference from five",
			Asked:    game.NewAskedItem(item),
		}, yourNightmaresDiscarded, effects.JoinCarry(remaining, discarded))
	}
	if len(discarded) >= 3 {
		return nil
	}
	return effects.DrawCards{Player: item.Controller, N: 3}.Apply(effects.NewContext(g, item))
}

// yourNightmaresDiscarded tallies the discard that was just answered and moves
// on to the next opponent. Registered in init, not in a var block: the answer
// asks again, which names this key (an initialization cycle otherwise). An
// on-disk key: never renamed, never reused.
var yourNightmaresDiscarded game.DiscardThen

func init() {
	yourNightmaresDiscarded = game.RegisterDiscardThen("choose-cards/your-nightmares-are-delicious-discarded", yourNightmaresAnswered)
}

func yourNightmaresAnswered(g *game.Game, r game.DiscardsDone) error {
	if r.Item == nil {
		return nil
	}
	var remaining, discarded []uuid.UUID
	rest := r.Carry
	for i, id := range r.Carry {
		if id == uuid.Nil {
			remaining, rest = r.Carry[:i], r.Carry[i+1:]
			break
		}
	}
	discarded = append(append(discarded, rest...), r.Discarded.Cards()...)
	return yourNightmaresNext(g, r.Item, append([]uuid.UUID(nil), remaining...), discarded)
}
