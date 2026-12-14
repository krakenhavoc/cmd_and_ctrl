package protocol

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// viewStartingLoyalty is CardView.StartingLoyalty: the loyalty a
// planeswalker card enters the battlefield with (CR 306.5b, #6595), zero
// for any other card.
func viewStartingLoyalty(c *game.Card, eff game.Characteristic) int {
	if !strings.Contains(strings.ToLower(effectiveTypeLine(c, eff)), "planeswalker") {
		return 0
	}
	return max(game.StartingLoyaltyForEffect(*c), 0)
}
