package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sangromancer — Creature — Vampire Shaman {2}{B}{B}, 3/3 (EDHREC
// rank 2008):
//
//	"Flying
//	 Whenever a creature an opponent controls dies, you may gain 3
//	 life.
//	 Whenever an opponent discards a card, you may gain 3 life."
//
// Two optional lifegain triggers, one per printed ability: the
// dead creature's controller is the one it had as it died
// (leftUnderControlOf, #1682), and the discarding player is the
// discard event's Actor.
// A wheel against three opponents is one prompt per card, as
// printed. Both bodies are effects.Do of GainLife, so they declare
// their gain and a trigger-order prompt can compare them (#8533).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "920445ab-0ac2-4de7-bc1c-f5e58eb4424c",
		Name:            "Sangromancer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.TriggerWithPurpose(effects.Optional(effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B18OpponentsCreatureDied(ev, source, g)
			}, "Sangromancer — gain 3 life (a creature died)", effects.Do(effects.GainLife{Amount: 3})), "Sangromancer — an opponent's creature died. Gain 3 life?"),
				game.Purpose{Fires: game.FiresOpponentCreatureDies, LifeGain: 3})),
			effects.Optional(effects.On(game.EventDiscardCard, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B18OpponentDiscarded(ev, source, g)
			}, "Sangromancer — gain 3 life (a card was discarded)", effects.Do(effects.GainLife{Amount: 3})), "Sangromancer — an opponent discarded. Gain 3 life?"),
		},
	})
}
