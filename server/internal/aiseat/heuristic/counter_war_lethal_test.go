package heuristic

import (
	"context"
	"strings"
	"testing"
)

// counter_war_lethal_test.go is Config.CounterWarGuardsLethal
// (counter_war_lethal.go): seed 2410004, turn 7, simic-ramp. The bot
// casts Overrun as its lethal line; esper-control's Force of Negation
// targets it; the bot holds Counterspell.
func TestCounterWarGuardsTheLethalCast(t *testing.T) {
	run := func(cfg Config) string {
		p := NewWithConfig(cfg)
		cast := loadTestdataInput(t, "testdata/bot241-overrun-lethal-cast.json.gz")
		d, err := p.Decide(context.Background(), cast)
		if err != nil {
			t.Fatal(err)
		}
		if got := cast.Moves[d.Index].Label; got != "Cast Overrun" || !strings.HasPrefix(d.Reason, "lethal line") {
			t.Fatalf("the cast window chose %q (%s), want Overrun as the lethal line", got, d.Reason)
		}
		war := loadTestdataInput(t, "testdata/bot241-overrun-force-war.json.gz")
		d, err = p.Decide(context.Background(), war)
		if err != nil {
			t.Fatal(err)
		}
		return war.Moves[d.Index].Label + " | " + d.Reason
	}
	if got := run(DefaultConfig()); !strings.HasPrefix(got, "Cast Counterspell targeting Force of Negation") {
		t.Errorf("chose %q, want Counterspell at the Force of Negation that counters the kill", got)
	}
	off := DefaultConfig()
	off.CounterWarGuardsLethal = false
	if got := run(off); !strings.HasPrefix(got, "Pass priority") {
		t.Errorf("switch off: chose %q, want the pass the game made", got)
	}
}

// Without the remembered cast (a fresh policy), the war is priced by stake
// alone, as before.
func TestCounterWarGuardsOnlyARememberedKill(t *testing.T) {
	war := loadTestdataInput(t, "testdata/bot241-overrun-force-war.json.gz")
	d, err := NewWithConfig(DefaultConfig()).Decide(context.Background(), war)
	if err != nil {
		t.Fatal(err)
	}
	if got := war.Moves[d.Index].Label; got != "Pass priority" {
		t.Errorf("a fresh policy chose %q, want the stake's pass", got)
	}
}

func TestBaselineDoesNotGuardLethalCasts(t *testing.T) {
	if BaselineConfig().CounterWarGuardsLethal || !DefaultConfig().CounterWarGuardsLethal {
		t.Error("CounterWarGuardsLethal: want on in DefaultConfig, off in BaselineConfig")
	}
}
