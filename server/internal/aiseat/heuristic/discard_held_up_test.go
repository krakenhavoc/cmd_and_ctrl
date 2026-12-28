package heuristic

import (
	"context"
	"strings"
	"testing"
)

// TestALootKeepsTheCardItsHoldUpIsFor pins #9120's data133 window: seed
// 13310100, turn 8, mardu-vampires. holdUp keeps 3 mana for Generous Gift
// (at Kellogg, Dangerous Mind) and flashes back Faithless Looting first.
// The same Policy, at the loot's discard, keeps the Gift. A fresh Policy,
// or the switch off, discards it with the Plains, as before.
func TestALootKeepsTheCardItsHoldUpIsFor(t *testing.T) {
	cast := loadTestdataInput(t, "testdata/data133-loot-cast.json.gz")
	discard := loadTestdataInput(t, "testdata/data133-loot-discard.json.gz")
	run := func(cfg Config, first bool) (string, string) {
		p := NewWithConfig(cfg)
		why := ""
		if first {
			d, err := p.Decide(context.Background(), cast)
			if err != nil {
				t.Fatal(err)
			}
			why = d.Reason
		}
		d, err := p.Decide(context.Background(), discard)
		if err != nil {
			t.Fatal(err)
		}
		return why, discard.Moves[d.Index].Label
	}
	why, label := run(DefaultConfig(), true)
	if !strings.HasPrefix(why, "hold up: 3 mana for Generous Gift") || !strings.HasSuffix(why, "Faithless Looting first") {
		t.Fatalf("cast window: %q, want the hold-up for Generous Gift with Faithless Looting first", why)
	}
	if strings.Contains(label, "Generous Gift") {
		t.Errorf("discard chose %q: want the held Generous Gift kept", label)
	}
	off := DefaultConfig()
	off.DiscardKeepsHeldUp = false
	if _, label := run(off, true); !strings.Contains(label, "Generous Gift") {
		t.Errorf("switch off, discard chose %q: want Generous Gift discarded, as before", label)
	}
	if _, label := run(DefaultConfig(), false); !strings.Contains(label, "Generous Gift") {
		t.Errorf("no earlier hold, discard chose %q: want Generous Gift discarded, as before", label)
	}
}

// TestTeferisLootKeepsTheHeldRemoval pins data133's seed 13310200, turn 9:
// on an opponent's upkeep esper-control holds Infernal Grasp at Dragon
// Elemental and activates Teferi, Master of Time's +1. The same Policy, at
// the discard, keeps the Grasp; a fresh one discards it, as before.
func TestTeferisLootKeepsTheHeldRemoval(t *testing.T) {
	act := loadTestdataInput(t, "testdata/data133-teferi-loot.json.gz")
	discard := loadTestdataInput(t, "testdata/data133-teferi-discard.json.gz")
	run := func(cfg Config, first bool) string {
		p := NewWithConfig(cfg)
		if first {
			d, err := p.Decide(context.Background(), act)
			if err != nil {
				t.Fatal(err)
			}
			if l := act.Moves[d.Index].Label; !strings.HasPrefix(l, "Teferi, Master of Time: +1") {
				t.Fatalf("first window chose %q, want Teferi's +1", l)
			}
		}
		d, err := p.Decide(context.Background(), discard)
		if err != nil {
			t.Fatal(err)
		}
		return discard.Moves[d.Index].Label
	}
	if label := run(DefaultConfig(), true); strings.Contains(label, "Infernal Grasp") {
		t.Errorf("discard chose %q: want the held Infernal Grasp kept", label)
	}
	off := DefaultConfig()
	off.DiscardKeepsHeldUp = false
	if label := run(off, true); !strings.Contains(label, "Infernal Grasp") {
		t.Errorf("switch off, discard chose %q: want Infernal Grasp, as before", label)
	}
	if label := run(DefaultConfig(), false); !strings.Contains(label, "Infernal Grasp") {
		t.Errorf("no earlier window, discard chose %q: want Infernal Grasp, as before", label)
	}
}

// TestTheCleanupDiscardIsLeftToItsOwnRules pins the strength deal (table
// 2, seed 1002, swapped) an earlier cut of #9120 lost: izzet-spellslinger
// on 3 lands notes Incinerate as held removal in its main phase, and the
// cleanup discard (its own rules: #6969, #7608) still gives up the
// Incinerate, not the only land in hand.
func TestTheCleanupDiscardIsLeftToItsOwnRules(t *testing.T) {
	held := loadTestdataInput(t, "testdata/data133-incinerate-held.json.gz")
	cleanup := loadTestdataInput(t, "testdata/data133-incinerate-cleanup.json.gz")
	p := NewWithConfig(DefaultConfig())
	if _, err := p.Decide(context.Background(), held); err != nil {
		t.Fatal(err)
	}
	d, err := p.Decide(context.Background(), cleanup)
	if err != nil {
		t.Fatal(err)
	}
	if l := cleanup.Moves[d.Index].Label; l != "Discard to hand size: Incinerate" {
		t.Errorf("cleanup chose %q: want Incinerate, as before", l)
	}
}
