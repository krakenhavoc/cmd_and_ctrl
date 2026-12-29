package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestDoubleCounterRow8442 pins judged89's Vorel of the Hull Clade window
// (#8442): heads-up with Will of the Sultai on the stack, the bot no
// longer doubles the counters on the opponent's Demolisher Spawn, a
// rejected move, as it does with Config.PriceDoubleCounterRows off. It
// stays a known miss: Vorel now doubles its own counters before the Will
// resolves (known-misses/judged-6a003010-3020-s2.txt).
func TestDoubleCounterRow8442(t *testing.T) {
	pos := issue7652Position(t, "judged-6a003010-3020-s2")
	run := func(cfg heuristic.Config) Result {
		return Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
	}
	if r := run(heuristic.DefaultConfig()); r.Outcome == OutcomeRejectHit {
		t.Errorf("today's heuristic chose a rejected move: %s (%s)", r.Label, r.Reason)
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceDoubleCounterRows = false
	if r := run(cfg); r.Outcome != OutcomeRejectHit {
		t.Errorf("with the switch off the heuristic chose %s (%s), not a rejected move; the switch is not what fixes it", r.Label, r.Reason)
	}
}

// TestWillOfTheSultaiStamped8447 is the Will of the Sultai cast before it
// (#8447). Its frozen view predates the benefit the counters bullet now
// declares, so as captured it stays a known miss. With the bullet as the
// server sends it now, the counters and trample go on the bot's own
// creature, not the opponent's 7/7.
func TestWillOfTheSultaiStamped8447(t *testing.T) {
	pos := issue7652Position(t, "judged-6a003010-3019-s2")
	stamped := 0
	for s := range pos.Input.View.Seats {
		hand := pos.Input.View.Seats[s].Hand.Cards
		for i := range hand {
			if hand[i].Name != "Will of the Sultai" || hand[i].Modes == nil || len(hand[i].Modes.Options) < 2 {
				continue
			}
			targets := []protocol.TargetPurposeView{{Slot: 0, UntilEndOfTurn: "benefit", Lasting: "benefit",
				Pump: &protocol.PumpView{Keywords: []string{"trample"}}}}
			hand[i].Modes.Options[1].Purpose = &protocol.PurposeView{Targets: &targets}
			stamped++
		}
	}
	if stamped != 1 {
		t.Fatalf("stamped %d cards, want 1", stamped)
	}
	// look25 (#10020): heads-up against the seat on 5, Thassa making Vorel
	// unblockable is a kill (Vorel's 4 and the Drake Nightmare Shepherd
	// can't block) once Metamorphosis Fanatic's lifelink isn't handed a
	// ground attacker to block, so Config.PushStarvesLifelink takes it.
	// This test is the Will's bullet, so it is read without that kill.
	cfg := heuristic.DefaultConfig()
	cfg.PushStarvesLifelink = false
	if ok, chose := agrees7652(pos, cfg); !ok {
		t.Errorf("today's heuristic chose %s", chose)
	}
}
