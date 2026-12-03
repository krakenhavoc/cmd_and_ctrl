package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Isamaru and Yoshimaru — Legendary Creature — Dog {W}, 2/2 (Unknown Event, S82
// gap7 batch f059, #6479):
//
//	"Whenever another legendary creature or creature with mana value one enters
//	 the battlefield under your control, put a +1/+1 counter on Isamaru and
//	 Yoshimaru."
//
// One trigger over the entering creature, read as it entered: not this one, under
// your control, and either legendary or with mana value 1 (a token's mana value is
// 0, and a copy's is its copied cost).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c22cb20a-f280-4e47-9556-ca8b465f9b17",
		Name:         "Isamaru and Yoshimaru",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, func(ev game.Event, source *game.Card, ch game.Characteristic, g *game.Game) bool {
				if !effects.AnotherCreatureEnteredUnderYourControl(ev, source, ch, g) {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				if !ok {
					return false
				}
				mv, known := g.ManaValueForEffect(c)
				return c.IsLegendary() || (known && mv == 1)
			}, "Isamaru and Yoshimaru — put a +1/+1 counter on it",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
		},
	})
}
