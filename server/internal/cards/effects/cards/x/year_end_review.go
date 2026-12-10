package cardsx

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Year-End Review — Phenomenon (Unknown Event playtest planar card, S82
// GAP8 batch g029, seam S8-15, #6479):
//
//	"Each player may choose a nontoken creature they own on the
//	 battlefield, reveal a creature card from their hand, or choose a
//	 creature card in their graveyard. Those cards become promoted to
//	 commander. Each player may put their new commander into the command
//	 zone. Then planeswalk away from this phenomenon. (All original
//	 commanders are still commanders.)"
//
// The encounter ability (CR 312.5) asks each player in APNAP order
// (CR 101.4), one at a time: choose at most one card among the nontoken
// creatures they own on the battlefield, the creature cards in their hand
// and the creature cards in their graveyard. A card chosen from the hand
// is revealed. The chosen card becomes that player's commander too
// (MakeCommanderForEffect: the designation follows the card from now on,
// with a commander tax of {0}); the commanders they already had stay
// commanders. Then that player may put it into their command zone (a
// one-card pick: choose it, or choose nothing), before the next player
// chooses. The planeswalk away is the engine's (CR 704.6f) once the last
// answer is in.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "370e2b01-5d06-4c9e-9a78-85082afb71d4",
		Name:         "Year-End Review",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouEncounterThis("Year-End Review — each player may promote a creature to commander and put it into the command zone",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.EachPlayerInTurn(g, ctx.ItemTail(yearEndReviewStep), effects.ApnapPlayers(g), nil, game.KeyedTail{}, yearEndReviewAct)
				}),
		},
	})
}

// yearEndReviewStep is one player's turn of the chain. An on-disk key.
var yearEndReviewStep = effects.RegisterEachPlayerStep("each-player/year-end-review", yearEndReviewAct)

// yearEndReviewAct asks `player` for the card to promote, or moves on to
// the next player when they have none to choose from.
func yearEndReviewAct(ctx *effects.Context, player uuid.UUID, _ int, step game.KeyedTail) error {
	g := ctx.Game
	var cands []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Owner == player && c.IsCreature() && !c.IsToken() {
			cands = append(cands, c.InstanceID)
		}
	}
	if p := g.PlayerByIDForEffect(player); p != nil {
		for _, z := range []*game.Zone{p.Hand, p.Graveyard} {
			if z == nil {
				continue
			}
			for _, c := range z.Cards {
				if c.IsCreature() && !c.IsToken() {
					cands = append(cands, c.InstanceID)
				}
			}
		}
	}
	if len(cands) == 0 {
		return step.Run(g, nil)
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  player,
		Source:   ctx.Source(),
		Question: "Year-End Review — you may promote a creature to commander: a nontoken creature you own, a creature card in your hand (revealed) or in your graveyard",
		Cards:    cands,
		Min:      0,
		Max:      1,
		ThenKey:  yearEndReviewPromoted,
		Tail:     step,
	})
	return nil
}

// yearEndReviewPromoted promotes the chosen card and asks whether it goes
// to the command zone. An on-disk key.
var yearEndReviewPromoted = game.RegisterChooseCardsThen("year-end-review/promote", func(g *game.Game, r game.CardsChosen) error {
	if !r.Answered || len(r.Picked) == 0 {
		return r.Tail.Run(g, nil)
	}
	id := r.Picked[0]
	if z := g.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneHand {
		g.RevealForEffect(game.RevealSpec{
			Player: r.Chooser,
			Source: r.Source,
			Reason: "Year-End Review — revealed to be promoted to commander",
			Cards:  []uuid.UUID{id},
		})
	}
	if !g.MakeCommanderForEffect(r.Chooser, id) {
		return r.Tail.Run(g, nil)
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  r.Chooser,
		Source:   r.Source,
		Question: "Year-End Review — you may put your new commander into the command zone (choose it, or choose nothing)",
		Cards:    []uuid.UUID{id},
		Min:      0,
		Max:      1,
		ThenKey:  yearEndReviewToCommandZone,
		Tail:     r.Tail,
	})
	return nil
})

// yearEndReviewToCommandZone moves the new commander when it was chosen,
// then the next player chooses. An on-disk key.
var yearEndReviewToCommandZone = game.RegisterChooseCardsThen("year-end-review/command-zone", func(g *game.Game, r game.CardsChosen) error {
	if r.Answered && len(r.Picked) == 1 {
		if _, err := g.PutCommanderIntoCommandZoneForEffect(r.Chooser, r.Picked[0]); err != nil {
			return err
		}
	}
	return r.Tail.Run(g, nil)
})
