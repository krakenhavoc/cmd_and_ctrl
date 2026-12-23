package effectstest

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Two test cards that make a CR 616 order prompt open beside a real card
// that does the same thing. Since #7549 two real cards declaring the same
// modification (Doubling Season beside Parallel Lives, Kismet beside
// Thalia) apply without one, and the tests that use these are about what
// happens around the prompt: the pause, the restore, the rest of the
// effect. Each does the plain modification and does not declare it, so
// the engine has to ask. They are catalog rows, so a restored table
// gathers them again.
const (
	undeclaredTokenDoublerOracle = "test-7549-undeclared-token-doubler"
	undeclaredEntersTappedOracle = "test-7549-undeclared-enters-tapped"
)

func init() {
	effects.Register(effects.Spec{
		OracleID: undeclaredTokenDoublerOracle,
		Name:     "Undeclared Token Doubler",
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventTokenCreated},
			AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
				return ev.Kind == game.RepEventCreateTokens && ev.TokenController == src.Controller
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.MultiplyTokens(2)
				return nil
			},
			Label: "Undeclared Token Doubler: double tokens",
		}},
	})
	effects.Register(effects.Spec{
		OracleID: undeclaredEntersTappedOracle,
		Name:     "Undeclared Enters Tapped",
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventZoneMove},
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				if ev.Kind != game.RepEventMove || ev.NewZone != game.ZoneBattlefield {
					return false
				}
				entering, ok := g.LookupCardForEffect(ev.CardID)
				return ok && entering.Controller != src.Controller
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.EntersTapped = true
				return nil
			},
			Label: "Undeclared Enters Tapped: enters tapped",
		}},
	})
}
