package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Powerful Dragon — Legendary Creature — Dragon {3}{R}{R}, 3/5 (Unknown
// Event, S82 gap7 batch f076, #6479):
//
//	"Flying
//	 Mentor (Whenever this creature attacks, put a +1/+1 counter on target
//	 attacking creature with lesser power.)
//	 Whenever one or more +1/+1 counters are put on a creature you control,
//	 exile the top card of your library. Until end of turn, you may play that
//	 card."
//
// Mentor is Boros Challenger's. The counter trigger is Moss-Pit Skeleton's
// reader of +1/+1 counters put on a creature under its controller's control,
// one trigger per batch of counters; the exile is Aerial Caravan's impulse
// draw (play it this turn, a land included).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4bfaa867-ed9b-477d-9787-0ff884fb906b",
		Name:            "The Powerful Dragon",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Mentor("The Powerful Dragon — mentor"),
			effects.On(game.EventCounterPlaced, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				_, ok := effects.B39PlusOneCountersOnCreatureYouControl(ev, source, g)
				return ok
			}, "The Powerful Dragon — exile the top card of your library; until end of turn, you may play that card",
				effects.OutpostSiegeImpulse),
		},
	})
}
