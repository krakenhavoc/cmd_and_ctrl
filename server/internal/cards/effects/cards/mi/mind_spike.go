package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mind Spike — Sorcery {B} (Alchemy Horizons: Baldur's Gate, S82 GAP7 f085,
// #6479):
//
//	"Target opponent reveals each noncreature, nonland card in their hand. You
//	 choose a card revealed this way. That player discards that card. You lose 2
//	 life. If they didn't reveal a card this way, you draw a card."
//
// Only the noncreature, nonland cards are revealed (not the whole hand), and
// the pick is over exactly those (ChooseFromRevealedHand with Revealed). The
// life loss runs on its own step after the pick is answered (Thoughtseize's
// shape, CR 608.2c), whether or not a card was found, and the draw only when
// nothing qualified, however the pick was answered. A target that has become
// illegal makes the whole spell fizzle (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e4399600-cfa9-40ec-bb68-6ed207631a1d",
		Name:         "Mind Spike",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
		OnResolve: effects.ResolveSteps(
			effects.Instruction(mindSpikeRevealAndPick),
			effects.GainLife{Amount: -2},
			effects.Instruction(func(ctx *effects.Context) error {
				if ctx.StepRecord(mindSpikeRevealed).N() > 0 {
					return nil
				}
				return effects.DrawCards{N: 1}.Apply(ctx)
			}),
		),
	})
}

// mindSpikeRevealed files how many noncreature, nonland cards were revealed.
const mindSpikeRevealed = "mind-spike/revealed"

var mindSpikeFilter = effects.And(effects.Noncreature(), effects.Nonland())

func mindSpikeRevealAndPick(ctx *effects.Context) error {
	player := effects.TargetedPlayer(ctx)
	if player == uuid.Nil {
		return nil
	}
	p := ctx.Game.PlayerByIDForEffect(player)
	if p == nil || p.Hand == nil {
		return nil
	}
	var revealed []uuid.UUID
	for _, c := range p.Hand.Cards {
		if mindSpikeFilter(ctx.Game, ctx.Controller(), c) {
			revealed = append(revealed, c.InstanceID)
		}
	}
	ctx.RecordStep(mindSpikeRevealed, revealed, len(revealed))
	if len(revealed) == 0 {
		return nil
	}
	ctx.Game.RevealForEffect(game.RevealSpec{
		Player: player,
		Source: ctx.Source(),
		Reason: "Mind Spike — reveal each noncreature, nonland card in hand",
		Cards:  revealed,
	})
	return effects.ChooseFromRevealedHand{
		Player:   player,
		Filter:   mindSpikeFilter,
		Label:    "card revealed this way",
		Revealed: true,
	}.Apply(ctx)
}
