package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sage Aven — Creature — Bird Wizard {3}{U}, 1/3 (Onslaught, S82, #5610):
//
//	"Flying
//	 When this creature enters, look at the top four cards of your library,
//	 then put them back in any order."
//
// Aven Fateshaper's enters trigger (LookAtTop) on its own.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "f57c6bfb-8dd4-429d-8ced-65145e2f7adb",
		Name:            "Sage Aven",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Sage Aven — look at the top four cards of your library, then put them back in any order",
				effects.Do(effects.LookAtTop{N: 4})),
		},
	})
}
