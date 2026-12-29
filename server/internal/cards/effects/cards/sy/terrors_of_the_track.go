package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Terrors of the Track — Creature — Dinosaur {1}{B}, 2/1 (Alchemy:
// Aetherdrift; S82 GAP7 batch f191, #6479):
//
//	"Flying
//	 Double team
//	 Whenever this creature or another creature dies, each opponent loses 1
//	 life and you gain 1 life. This ability triggers only once each turn."
//
// Blood Artist's shape: any creature that dies, this one included (the
// trigger looks back in time at its own death, CR 603.10a), and the "only
// once each turn" is TriggersOnlyOnceEachTurn, counted per object as the
// ability triggers. A conjured duplicate is a new object with its own count.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6894bbfd-69c0-47d5-80f1-c194ed567b34",
		Name:            "Terrors of the Track",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", game.KeywordDoubleTeam},
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.TriggersOnlyOnceEachTurn(effects.On(game.EventLTB,
				func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
					_, ok := effects.DiedCreature(ev, g)
					return ok
				},
				"Terrors of the Track — each opponent loses 1 life and you gain 1 life",
				effects.Do(effects.EachOpponentLosesLife{N: 1}, effects.GainLife{Amount: 1})))),
		},
	})
}
