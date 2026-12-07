package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gravitic Herald — Creature — Human Soldier {3}{B}, 2/4 (Alchemy: Edge of
// Eternities, S82 seam S8-09, #6479):
//
//	"Lifelink
//	 When this creature enters, seek a nonland permanent card with mana value
//	 3 or less. That card gains warp {0} until end of turn. You lose 2 life."
//
// The seek is Lae'zel's quality. "Gains warp {0} until end of turn" is a
// stored hand permission over the one card found, claimed under the
// granted-warp key, so a cast for {0} carries warp's end-step exile and the
// later cast from exile (CR 702.185a); it ends with the turn. The life is
// lost whether or not a card was found.
//
// No simplification.
func init() {
	const name = "Gravitic Herald"
	effects.Register(effects.Spec{
		OracleID:        "07d1dac8-87c8-4b9b-8851-626a638ad856",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"lifelink"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Gravitic Herald — seek a nonland permanent card with mana value 3 or less; it gains warp {0} until end of turn; you lose 2 life",
				effects.Do(effects.SeekThenItGainsWarpUntilEndOfTurn(effects.SeekNonlandPermanentMVAtMost(3), "{0}", name), effects.YouLoseLife(2))),
		},
	})
}
