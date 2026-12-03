package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Everythingamajig {8} — Artifact (Unsanctioned, gap7 f048, #6479, oracle
// 7123b355-8606-4666-a8a8-9560cfea9e86):
//
//	"{1}, {T}: Scry 2.
//	 {1}, {T}, Pay 1 life: Create a 0/1 white Goat creature token.
//	 {7}, {T}, Sacrifice this artifact: Choose target player. At the beginning
//	 of the next end step, exchange life totals with that player, exchange
//	 control of all permanents you and that player control, and exchange cards
//	 in your hands, cards in your libraries, and cards in your graveyards."
//
// The third ability is Mirror Mirror's (ExchangeEverythingWithPlayer). The
// artifact is sacrificed as a cost, so it is not among the permanents
// exchanged.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7123b355-8606-4666-a8a8-9560cfea9e86",
		Name:         "Everythingamajig",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{1}, {T}: Scry 2.",
				Cost:    effects.Plus(effects.ManaCost("{1}"), effects.TapCost()),
				Purpose: game.Purpose{Answers: game.AnswerValue, Scry: 2},
				Effect:  effects.Do(effects.Scry{N: 2}),
			},
			{
				Label:   "{1}, {T}, Pay 1 life: Create a 0/1 white Goat creature token.",
				Cost:    effects.Plus(effects.ManaCost("{1}"), effects.TapCost(), effects.PayLife(1)),
				Purpose: game.Purpose{Answers: game.AnswerMakesBlocker, Tokens: 1},
				Effect:  effects.Do(effects.CreateToken{Template: effects.TokenCard("0/1 white Goat"), N: 1}),
			},
			{
				Label:   "{7}, {T}, Sacrifice this artifact: Choose target player. At the beginning of the next end step, exchange life totals with that player, exchange control of all permanents you and that player control, and exchange cards in your hands, cards in your libraries, and cards in your graveyards.",
				Cost:    effects.Plus(effects.ManaCost("{7}"), effects.TapCost(), effects.SacrificeThis()),
				Targets: effects.TargetPlayer("target player"),
				Effect:  effects.ScheduleExchangeEverythingAtNextEndStep("Everythingamajig — exchange life totals, permanents, hands, libraries and graveyards with that player"),
			},
		},
	})
}
