package heuristic

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// doom_targeted_counter_test.go is Config.DoomReadsTargetedCounters
// (doom_targeted_counter.go): seed 2410107, turn 12. The bot's Baleful
// Mastery at Ms. Bumbleflower is under an opponent's Access Denied, and the
// bot holds Beast Within.
func TestCounteredRemovalLeavesItsPick(t *testing.T) {
	pick := func(cfg Config) string {
		in := loadTestdataInput(t, "testdata/bot241-beast-within-countered-mastery.json.gz")
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	if got := pick(DefaultConfig()); got != "Cast Beast Within targeting Ms. Bumbleflower" {
		t.Errorf("chose %q, want Beast Within at the commander the countered Mastery won't exile", got)
	}
	off := DefaultConfig()
	off.DoomReadsTargetedCounters = false
	if got := pick(off); got != "Cast Beast Within targeting Brightcap Badger" {
		t.Errorf("switch off: chose %q, want the Badger the game took", got)
	}
}

// A counter that is itself countered leaves the spell under it dooming.
func TestCounteredCounterLeavesTheDoom(t *testing.T) {
	in := loadTestdataInput(t, "testdata/bot241-beast-within-countered-mastery.json.gz")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	mastery := -1
	for i, it := range st.view.StackItems {
		if c := st.stack[it.SourceCardID]; c != nil && c.Name == "Baleful Mastery" {
			mastery = i
		}
	}
	if mastery < 0 || !st.targetCountered(mastery) {
		t.Fatalf("Baleful Mastery under Access Denied: want countered")
	}
	// A counter of the bot's at the Access Denied.
	deny := st.view.StackItems[mastery+1]
	counter := deny
	counter.ID, counter.SourceCardID, counter.Controller = "c-ours", "c-ours", st.me
	counter.Targets = []protocol.TargetRefView{{Kind: "card", ID: deny.ID}}
	st.view.StackItems = append(st.view.StackItems, counter)
	card := *st.stack[deny.SourceCardID]
	card.InstanceID, card.Controller = "c-ours", st.me
	st.stack["c-ours"] = &card
	if st.targetCountered(mastery) {
		t.Errorf("Access Denied under a counter of the bot's: want the Mastery to doom again")
	}
}

func TestBaselineDoesNotReadTargetedCounters(t *testing.T) {
	if BaselineConfig().DoomReadsTargetedCounters || !DefaultConfig().DoomReadsTargetedCounters {
		t.Error("DoomReadsTargetedCounters: want on in DefaultConfig, off in BaselineConfig")
	}
}
