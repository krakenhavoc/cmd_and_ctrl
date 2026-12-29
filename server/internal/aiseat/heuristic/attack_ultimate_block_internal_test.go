package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #9878 on #9180's window with Elspeth, Sun's Champion on 6 (one turn
// from her −7): off, Rose Room Treasurer goes at her for the ultimate it
// "puts back", into three Soldiers that chump it. On, that premium is
// withheld, and Kalonian Hydra, whose doubled 8 tramples 5 past all
// three, takes it: she is left on 1, short of the −3 that would destroy
// the Hydra.
func TestABlockKeepsTheUltimateOnTheHydraWindow(t *testing.T) {
	in := loadStrengthPosition(t, hydraPosition)
	editCards(t, in, championName, func(c *protocol.CardView) { c.Counters["loyalty"] = 6 })
	if got, why := choseKill(t, in, func(c *Config) { c.UltimateDelayNeedsDamage = false }); got || !strings.HasPrefix(why, "Attack "+championName+" with Rose Room Treasurer") {
		t.Fatalf("switch off: %s; want Rose Room Treasurer at Elspeth for her ultimate", why)
	}
	if _, why := choseKill(t, in, nil); !strings.HasPrefix(why, hydraKill+":") || !strings.Contains(why, "ultimate back") {
		t.Fatalf("%s; want the Hydra at Elspeth for the ultimate its excess puts back", why)
	}
}
