package cardsto

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Trade Secrets — Sorcery {1}{U}{U} (Commander 2011, S82 OLD gap batch c019,
// #5574):
//
//	"Target opponent draws two cards, then you draw up to four cards. That
//	 opponent may repeat this process as many times as they choose."
//
// One pass is the opponent drawing two, then the caster naming how many of up
// to four cards they draw (a number from 0 to 4, ChooseNumber, asked of the
// caster), then the opponent being asked whether to repeat (MayChoice, asked of
// the opponent). A yes runs the whole pass again against the same opponent; the
// caster is asked again each time, so they may take none on a later pass. Each
// step queues the next from its answer, so a table waiting on any of them is a
// restore point. The loop ends when the opponent says no or has left the game.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "50885640-cdf1-4c62-b3bc-f37db6ab38b5",
		Name:         "Trade Secrets",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
		Purpose:      game.Purpose{Draws: 4, Targets: game.ForTargets(game.TargetPurpose{Slot: 0, Draws: 2})},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			opp := effects.TargetedPlayer(ctx)
			if opp == uuid.Nil {
				return nil
			}
			return tradeSecretsPass(ctx, opp)
		},
	})
}

// tradeSecretsPass is one pass: the opponent draws two cards, then the caster
// is asked how many of up to four to draw.
func tradeSecretsPass(ctx *effects.Context, opp uuid.UUID) error {
	if err := (effects.DrawCards{Player: opp, N: 2}).Apply(ctx); err != nil {
		return err
	}
	return effects.ChooseNumber{
		Chooser:  ctx.Controller(),
		Min:      0,
		Max:      4,
		Question: "Trade Secrets — how many cards do you draw (up to four)?",
		Unit:     game.PayAmountCards,
		Then:     tradeSecretsDraw,
		Carry:    []uuid.UUID{opp},
	}.Apply(ctx)
}

// tradeSecretsDraw draws the caster's chosen number, then offers the opponent
// the repeat. An on-disk key: never renamed, never reused.
var tradeSecretsDraw = effects.NumberThen("number/s82-old-c019-trade-secrets-draw",
	func(ctx *effects.Context, r game.NumberAnswer) error {
		if len(r.Carry) < 1 {
			return nil
		}
		opp := r.Carry[0]
		if err := (effects.DrawCards{Player: ctx.Controller(), N: r.Number}).Apply(ctx); err != nil {
			return err
		}
		if p := ctx.Game.PlayerByIDForEffect(opp); p == nil || p.Eliminated {
			return nil
		}
		return effects.MayChoice{
			Player:          opp,
			Question:        "Trade Secrets — repeat this process?",
			YesLabel:        "Repeat",
			NoLabel:         "Stop",
			DeclineEndsLoop: true,
			Then:            tradeSecretsRepeat,
			Carry:           []uuid.UUID{opp},
		}.Apply(ctx)
	})

// tradeSecretsRepeat is the opponent's answer: a yes is the next pass, run
// against the spell carried as data. Assigned in init because the pass reaches
// this variable again. An on-disk key.
var tradeSecretsRepeat game.ConfirmThen

func init() {
	tradeSecretsRepeat = effects.MayYes("confirm/s82-old-c019-trade-secrets-repeat", func(ctx *effects.Context, r game.ConfirmAnswer) error {
		if len(r.Carry) < 1 {
			return nil
		}
		return tradeSecretsPass(ctx, r.Carry[0])
	})
}
