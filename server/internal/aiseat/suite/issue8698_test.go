package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestYumaGivesUpTheDesert8698 is judged39's window: Yuma, Proud Protector's
// "you may sacrifice a land" with two Deserts on the battlefield. A Desert
// also makes a 4/2 with reach, and the bot gave up Canopy Vista. The
// position carries, additively, what the catalog now declares of Yuma's two
// triggers (Config.PriceAttackSacrifices).
func TestYumaGivesUpTheDesert8698(t *testing.T) {
	check7652(t, issue7652Position(t, "judged-d5120688-2031-s0"), func(c *heuristic.Config) { c.PriceAttackSacrifices = false })
}
