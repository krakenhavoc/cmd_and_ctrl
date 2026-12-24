package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestRaceSeesTheGangOnSatya pins #7545's window: Satya, Aetherflux Genius
// (3/5 menace, the bot's commander) attacked into an untapped Tarmogoyf and
// a 1/1 Human on "0 of mine for 0 of theirs". With Config.RaceFindsGangKill
// off the race's defender spends the Tarmogoyf elsewhere and misses the
// block that kills him.
func TestRaceSeesTheGangOnSatya(t *testing.T) {
	checkRaceDefender(t, []string{"bad-attack-066bdab8-1659-s3"}, func(c *heuristic.Config) { c.RaceFindsGangKill = false })
}
