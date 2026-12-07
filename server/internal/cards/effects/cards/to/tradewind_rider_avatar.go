package cardsto

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tradewind Rider Avatar — Vanguard (MTGO Vanguard, hand +1, life +4):
//
//	"{3}: Each player returns a permanent they control to its owner's hand
//	 unless they pay 2 life."
//
// An activated ability of a vanguard, activated from its owner's command zone
// (CR 902.7, ADR 0232), at any time its owner has priority. The players are
// walked in turn order starting with the active player (CR 101.4), each asked
// to pay 2 life (CR 118.12); a player who pays, or who controls nothing, picks
// nothing, a player who can't pay (CR 119.4: not enough life) or won't picks
// the permanent they return, not targeted, and the picks return together after
// the last player has chosen (CR 608.2e), a token ceasing to exist. Words of
// Wind's walk with a payment in front of each pick. No simplification.
func init() {
	tradewindAvatarPicked = effects.RegisterPermanentsPick("prompt-run/tradewind-rider-avatar-return", effects.PermanentsDef{
		ThenRun: func(ctx *effects.Context, picked game.PromptedPicks, r game.RunDone) error {
			rest, chosen := tradewindAvatarLists(r.Carry)
			return tradewindAvatarNext(ctx, rest, append(chosen, picked.Cards()...))
		},
	})
	tradewindAvatarDecision = effects.PayUnlessBranches("pay-unless/tradewind-rider-avatar-life",
		func(ctx *effects.Context, r game.PayUnlessAnswer) error {
			rest, chosen := tradewindAvatarLists(r.Carry)
			return tradewindAvatarNext(ctx, rest, chosen)
		},
		func(ctx *effects.Context, r game.PayUnlessAnswer) error {
			rest, chosen := tradewindAvatarLists(r.Carry)
			return tradewindAvatarMustReturn(ctx, r.Chooser, rest, chosen)
		})
	effects.Register(effects.Spec{
		OracleID:     "25973db8-2056-4fe8-9aba-e35c942786f1",
		Name:         "Tradewind Rider Avatar",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}: Each player returns a permanent they control to its owner's hand unless they pay 2 life.",
			Zones:   effects.VanguardZone,
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.ManaCost("{3}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return tradewindAvatarNext(effects.NewContext(g, item), effects.ApnapPlayers(g), nil)
			},
		}},
	})
}

var (
	// tradewindAvatarPicked is one player's pick answered. Set in init because
	// its body asks the next player. An on-disk key.
	tradewindAvatarPicked effects.PermanentsThen
	// tradewindAvatarDecision is a player's answer to the life payment. An
	// on-disk key.
	tradewindAvatarDecision game.PayUnlessElse
)

// tradewindAvatarLists reads the carry: the players still to ask, then the
// permanents picked so far.
func tradewindAvatarLists(carry []uuid.UUID) (rest, chosen []uuid.UUID) {
	lists := effects.UnpackIDLists(carry)
	if len(lists) > 0 {
		rest = lists[0]
	}
	if len(lists) > 1 {
		chosen = lists[1]
	}
	return rest, chosen
}

// tradewindAvatarNext asks the first player left in `order`, or returns what
// was chosen once there is none.
func tradewindAvatarNext(ctx *effects.Context, order, chosen []uuid.UUID) error {
	if len(order) == 0 {
		return effects.ReturnAllToHand{Cards: chosen}.Apply(ctx)
	}
	p, rest := order[0], order[1:]
	action := game.PayAction{Kind: game.PayActionLife, Count: 2}
	if !ctx.Game.PayActionCanPayForEffect(p, &action) {
		return tradewindAvatarMustReturn(ctx, p, rest, chosen)
	}
	return ctx.Game.QueuePayUnlessPromptKeyedForEffect(game.PayUnlessKeyedPrompt{
		Chooser:  p,
		Source:   ctx.Source(),
		Cost:     game.PayActionWords(action),
		Question: "Tradewind Rider Avatar — pay 2 life, or return a permanent you control to its owner's hand?",
		Action:   &action,
		Then:     tradewindAvatarDecision,
		Carry:    append([]uuid.UUID{ctx.Controller()}, effects.PackIDLists(rest, chosen)...),
		Asked:    game.NewAskedItem(ctx.Item),
	})
}

// tradewindAvatarMustReturn is the "return a permanent" half for player p:
// nothing with none, the permanent itself with one, otherwise p's pick.
func tradewindAvatarMustReturn(ctx *effects.Context, p uuid.UUID, rest, chosen []uuid.UUID) error {
	mine, _, _ := effects.OldD055OwnPermanentCandidates(ctx.Game, p)
	switch len(mine) {
	case 0:
		return tradewindAvatarNext(ctx, rest, chosen)
	case 1:
		return tradewindAvatarNext(ctx, rest, append(chosen, mine[0]))
	}
	return effects.ChoosePermanents{
		Player:     p,
		Of:         []uuid.UUID{p},
		Question:   "Tradewind Rider Avatar — return a permanent you control to its owner's hand",
		Candidates: effects.OldD055OwnPermanentCandidates,
		Keyed:      tradewindAvatarPicked,
		Carry:      effects.PackIDLists(rest, chosen),
	}.Apply(ctx)
}
