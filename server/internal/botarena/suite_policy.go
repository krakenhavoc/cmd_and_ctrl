package botarena

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// SuitePolicy is the policy spec plays at a table, for a caller that asks
// it positions rather than seating it in a game. It is newSeat's own, so a
// suite measures the contestant the games do. A contestant the arena would
// not seat, or one that is no heuristic, is an error: falling back to
// today's heuristic would report one bot's answers under another's name.
func SuitePolicy(spec SeatSpec) (aiseat.Policy, error) {
	if spec.Tier != tiers.Heuristic {
		return nil, fmt.Errorf("botarena: %q has no suite policy: the strength suite asks heuristic contestants only", spec.Contestant())
	}
	if spec.Variant != "" && !knownVariant(spec.Variant) {
		return nil, fmt.Errorf("botarena: %q is not a contestant", spec.Contestant())
	}
	pol, _, err := newSeat(Config{}, spec, 0, 0)
	return pol, err
}
