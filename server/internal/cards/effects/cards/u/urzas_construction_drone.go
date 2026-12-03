package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Urza's Construction Drone — Artifact Creature — Construct {3}, 3/3
// (Alchemy: The Brothers' War, S82 GAP7 batch f106, #6479):
//
//	"When Urza's Construction Drone enters, conjure cards named Urza's Mine,
//	 Urza's Power Plant, and Urza's Tower into your library, then shuffle.
//	 Whenever Urza's Construction Drone attacks or dies, seek an Urza's land
//	 card."
//
// The three lands are real cards the controller owns, conjured into the
// library and shuffled in (Conjure, conjurable_cards.go). "An Urza's land
// card" is a land card with the land type Urza's (CR 205.3i): the three Tron
// lands and Urza's Saga. The seek (seek.go, seam S7-03) puts one of them,
// at random, into the hand, and nothing when the library holds none. One
// ability watches two events (attacks or dies).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "02a283fc-ca38-48fb-b53c-0d863fca4b08",
		Name:         "Urza's Construction Drone",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Urza's Construction Drone — conjure Urza's Mine, Urza's Power Plant and Urza's Tower into your library, then shuffle",
				effects.Do(effects.CheckConjure("Urza's Construction Drone", effects.Conjure{
					Names:   []string{"Urza's Mine", "Urza's Power Plant", "Urza's Tower"},
					Zone:    game.ZoneLibrary,
					Shuffle: true,
				}))),
			effects.OnAny([]game.EventKind{game.EventAttack, game.EventLTB}, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.ThisAttacked(ev, source, game.Characteristic{}, nil) || effects.ThisDied(ev, source, game.Characteristic{}, nil)
			}, "Urza's Construction Drone — seek an Urza's land card",
				effects.Do(effects.Seek{N: 1, Match: func(c game.Card) bool { return c.IsLand() && c.HasSubtype("Urza's") }})),
		},
	})
}
