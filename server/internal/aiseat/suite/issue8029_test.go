package suite

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestCharmingPrinceFlickerPosition8029 pins bot363's window (seed 8029027,
// turn 8, seq 1468, mono-white-weenie): Charming Prince enters beside
// Inspiring Overseer, and the bot takes the third bullet, whose end-step
// return draws a card and gains 1 life again (Config.ModeFlickerPicks).
// With the switch off the bullet is worth nothing and the bot scries 2, as
// it did in all seven Prince windows of bot363's 48 games before this
// change (seeds 1–12 and 8029000–8029035).
func TestCharmingPrinceFlickerPosition8029(t *testing.T) {
	pos := issue7652Position(t, "flicker-enters-fc397bbc-1468-s0")
	r := Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(heuristic.DefaultConfig()), RunOptions{}).Results[0]
	if !strings.Contains(r.Label, "Exile another target creature you own") {
		t.Errorf("chose %s (%s), want the flicker bullet", r.Label, r.Reason)
	}
	off := heuristic.DefaultConfig()
	off.ModeFlickerPicks = false
	r = Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(off), RunOptions{}).Results[0]
	if r.Label != "Choose one: Scry 2." {
		t.Errorf("ModeFlickerPicks off: chose %s (%s), want Choose one: Scry 2.", r.Label, r.Reason)
	}
}
