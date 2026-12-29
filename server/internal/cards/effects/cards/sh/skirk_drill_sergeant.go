package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Skirk Drill Sergeant — Creature — Goblin {1}{R}, 2/1 (Legions, S82 OLD gap batch
// d036, #5609):
//
//	"Whenever this creature or another Goblin dies, you may pay {2}{R}. If you
//	 do, reveal the top card of your library. If it's a Goblin permanent card,
//	 put it onto the battlefield. Otherwise, put it into your graveyard."
//
// One trigger per Goblin that dies, any player's (as it last existed, CR 603.10a).
// The payment is made on resolution; paid, the top card of the Sergeant's
// controller's library is revealed and a Goblin permanent card goes onto the
// battlefield, anything else into the graveyard.
//
// No simplification.
func init() {
	const label = "Skirk Drill Sergeant — you may pay {2}{R}; if you do, reveal the top card of your library: a Goblin permanent card goes onto the battlefield, otherwise it goes into your graveyard"
	effects.Register(effects.Spec{
		OracleID:     "eb0d97a3-6494-4011-9f60-1b12b165a995",
		Name:         "Skirk Drill Sergeant",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.On(game.EventLTB, effects.OldD036AGoblinDied, label, func(g *game.Game, item *game.StackItem) error {
				return effects.MayPay{
					Chooser:  item.Controller,
					Cost:     "{2}{R}",
					Question: "Skirk Drill Sergeant — pay {2}{R} to reveal the top card of your library?",
					Then:     effects.OldD036DrillSergeantPaid,
				}.Apply(effects.NewContext(g, item))
			})),
		},
	})
}
