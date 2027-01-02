package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestActivationPunisherPosition10397 pins #10397's window
// (`activate-punisher-e16c3aca-1847-s0`, judged162's seed 16230000 round
// 10, captured from a replay with Config.PriceActivationPunishers off): on
// 2 life under an opponent's untapped Harsh Mentor, Cayth's populate or
// proliferate and Mystic Forge's exile each hand the trigger the seat's
// last life, so the bot plays its land or passes. With the switch off it
// activates Cayth, as it did at the table.
func TestActivationPunisherPosition10397(t *testing.T) {
	check7652(t, issue7652Position(t, "activate-punisher-e16c3aca-1847-s0"),
		func(c *heuristic.Config) { c.PriceActivationPunishers = false })
}
