package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Devoted Mardu — Creature — Human Warrior {4}{W}, 5/3 (Unknown Event, S82
// gap7 f055, #6479):
//
//	"Vigilance
//	 Mobilize X, where X is your devotion to Mardu. (Whenever you attack,
//	 create X tapped and attacking Mardudes (tapped and attacking 1/1 red
//	 Warrior creature tokens). Sacrifice them at the beginning of the next
//	 end step. ... Counts {R}, {W}, and {B}!)"
//
// The keyword is mobilize (CR 702.181: when this creature attacks): the shared
// MobilizeX with X counted as the trigger resolves, the creature's own {W}
// included. The tokens are the Warriors every mobilize card makes.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ef064b4d-25c0-4901-9005-f9d5c451768b",
		Name:            "Devoted Mardu",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Triggered: []game.TriggeredAbility{
			effects.MobilizeX("Devoted Mardu", func(g *game.Game, item *game.StackItem) int {
				return effects.DevotionToMardu(g, item.Controller)
			}),
		},
	})
}
