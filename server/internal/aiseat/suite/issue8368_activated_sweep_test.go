package suite

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// issue8368_activated_sweep_test.go is #8368 on judged83's Oblivion Stone
// window (seed 8383305, round 8, judged-8ba342f9-1528-s3): at 1 life with no
// creatures, against four opposing creatures due to attack next round, the
// Stone's wipe is the play. Its frozen view was given, additively, the
// spares_counter the catalog now declares (#7150's practice).
//
// Config.SweepSparesCounter reads it: nothing on the battlefield has a fate
// counter, so the wipe takes every nonland permanent whole rather than half
// of each (+6.16, over a 3/3 at +3.08). Config.ActivatedSweepStopsNextKill
// then gives the activated wipe #8077's LethalBonus for the attack it stops,
// which a partial sweep with unnamed survivors never got. With both off the
// bot casts Eldrazi Displacer, as in the game.
func TestActivatedWipeStopsTheNextLethalAttack(t *testing.T) {
	const wipe = "Oblivion Stone: {5}, {T}, Sacrifice this artifact: Destroy each nonland permanent"
	pick := func(counter, stops bool) Result {
		cfg := heuristic.DefaultConfig()
		cfg.SweepSparesCounter = counter
		cfg.ActivatedSweepStopsNextKill = stops
		pos := judged83Position(t, "judged-8ba342f9-1528-s3")
		r := Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
		t.Logf("counter=%v stops=%v: %q (%s)", counter, stops, r.Label, r.Reason)
		return r
	}
	if r := pick(true, true); !strings.HasPrefix(r.Label, wipe) || !strings.Contains(r.Reason, "stops the attack that kills me next") {
		t.Errorf("both on: the bot chose %q (%s), want the wipe priced for the attack it stops", r.Label, r.Reason)
	}
	if r := pick(true, false); !strings.HasPrefix(r.Label, wipe) || strings.Contains(r.Reason, "stops the attack") {
		t.Errorf("counter read alone: the bot chose %q (%s), want the wipe without the bonus", r.Label, r.Reason)
	}
	if r := pick(false, true); strings.HasPrefix(r.Label, wipe) {
		t.Errorf("SweepSparesCounter off: the bot chose %q; a Partial wipe with unnamed survivors should not be counted", r.Label)
	}
	if r := pick(false, false); !strings.HasPrefix(r.Label, "Cast Eldrazi Displacer") {
		t.Errorf("both off: the bot chose %q (%s), want the Displacer it cast in the game", r.Label, r.Reason)
	}
}
