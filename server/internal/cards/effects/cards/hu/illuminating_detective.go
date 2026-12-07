package cardshu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Illuminating Detective — Creature — Insect Detective {1}{W}, 2/2 (Unknown Event playtest):
//
//	"When Illuminating Detective enters the battlefield, each of your opponents reveal all of their commanders.
//	 If their commanders were already revealed, put a flying counter on this creature."
//
// Revealing a commander changes nothing here: every commander is face up from the start (CR 903.6), so each
// opponent's commanders "were already revealed" and the counter goes on, if this is still the creature that
// entered (CR 400.7).
//
// "If all your commanders have been revealed" is the engine's CommandersAllRevealedForEffect: every commander
// begins the game face up (CR 903.6), so it is yes for every seated player (S7-22, docs/adding-cards.md).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b01aadb8-695a-47fb-b62f-efba70a17c08",
		Name:         "Illuminating Detective",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Illuminating Detective — each of your opponents reveal all of their commanders; if they were already revealed, put a flying counter on it",
				func(g *game.Game, item *game.StackItem) error {
					if !effects.SourceIsStillThisPermanent(g, item) {
						return nil
					}
					if effects.EachOpponent(g, item.Controller, func(opp uuid.UUID) bool { return !g.CommandersAllRevealedForEffect(opp) }) {
						return nil
					}
					return effects.AddCounter{Target: item.SourceCardID, Kind: game.CounterFlying, N: 1}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
