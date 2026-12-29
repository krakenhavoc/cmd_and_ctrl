package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Simic Slaw — Artifact — Food Clue {2} (Unknown Event, S82 gap7 f026):
//
//	"Whenever one or more creatures die, put a charge counter on Simic Slaw.
//	 {2}, Sacrifice Simic Slaw: Draw X cards and gain X life, where X is the
//	 number of charge counters on Simic Slaw."
//
// The subtypes Food and Clue grant nothing on a card (CR 111.10 gives those
// abilities to the tokens), so the card is just its two printed abilities.
// The counter is one trigger for a batch of deaths, anyone's creatures; X is
// read from the sacrificed artifact's last-known information (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d563d988-7a6e-4870-a20a-02c7b8f0f879",
		Name:         "Simic Slaw",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.OncePerBatch(effects.On(game.EventLTB, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				_, ok := effects.DiedCreature(ev, g)
				return ok
			}, "Simic Slaw — put a charge counter on it", effects.Do(effects.CounterOnThis{Kind: game.CounterCharge, N: 1})))),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, Sacrifice Simic Slaw: Draw X cards and gain X life, where X is the number of charge counters on Simic Slaw.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.SacrificeThis()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				x := effects.OldB460ChargeCountersOnSource(g, item.SourceCardID)
				if x <= 0 {
					return nil
				}
				if err := (effects.DrawCards{N: x}).Apply(ctx); err != nil {
					return err
				}
				return effects.GainLife{Amount: x}.Apply(ctx)
			},
		}},
	})
}
