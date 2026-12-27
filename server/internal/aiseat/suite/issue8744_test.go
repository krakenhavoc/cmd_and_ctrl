package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestARaceKeepsItsManaCreatureHome8744 pins the two bot228 windows where a
// two-turn race that held without a mana creature sent it into a free block
// anyway (Config.RaceKeepsTappersHome): Boreal Druid into Grumgully 3/3 in
// seed 228300, Birds of Paradise into Emeria Angel in seed 228105.
// #9019's switch (Config.RaceKeepsFreebiesHome) keeps the Birds home too, so
// the check turns both off.
func TestARaceKeepsItsManaCreatureHome8744(t *testing.T) {
	for _, id := range []string{"bad-attack-dfe852f2-995-s2", "bad-attack-4e591662-1717-s3"} {
		check7652(t, issue7652Position(t, id), func(c *heuristic.Config) {
			c.RaceKeepsTappersHome, c.RaceKeepsFreebiesHome = false, false
		})
	}
}
