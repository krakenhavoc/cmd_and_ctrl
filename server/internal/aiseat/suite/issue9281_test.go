package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestGravePactBesideTeysaPosition9281 pins judged114's window at seed
// 11410103, round 5 (Config.PriceOwnEdictEngines): Grave Pact beside Teysa
// Karlov and two more creatures, with the opponents on 6, 4 and 2. At its flat
// utility price it lost to Read the Bones.
func TestGravePactBesideTeysaPosition9281(t *testing.T) {
	check7652(t, issue7652Position(t, "judged-4e8b025e-882-s0"), func(c *heuristic.Config) { c.PriceOwnEdictEngines = false })
}
