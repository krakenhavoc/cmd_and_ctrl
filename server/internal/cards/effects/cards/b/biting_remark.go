package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Biting Remark — Creature — Elemental {3}{U}, 3/3 (Mystery Booster
// Commander playtest card; S82 GAP9 S9-13, batch h023, #6479):
//
//	"Scrycast {0} (If you see this card while scrying, you may reveal it
//	 and cast it by paying {0}.)
//	 Flying"
//
// Scrycast is a cast inside the scry prompt (game/scry_cast.go): while its
// owner scries their own library and this card is one of the cards they
// see, the prompt offers it (scry_castable), and it is cast from the
// library for {0} only, an alternative cost (CR 118.9) whose entry is
// available in that window alone. It is cast during the resolution that
// is scrying (CR 608.2g), so its creature timing is waived; casting it
// puts it on the stack, which reveals it. The scry then goes on with the
// rest. From the hand it costs {3}{U} as usual.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "10e8700e-a530-4a3f-a2e9-246e9e46ac2b",
		Name:            "Biting Remark",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		ScrycastCost:    "{0}",
		AlternativeCosts: []game.AlternativeCost{{
			Key:            game.AltCostKeyScrycast,
			Label:          "Scrycast {0}",
			ManaCost:       "{0}",
			SpellCondition: game.ScrycastOpen,
		}},
	})
}
