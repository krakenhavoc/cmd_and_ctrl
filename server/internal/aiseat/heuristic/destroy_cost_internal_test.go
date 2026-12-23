package heuristic

import (
	"context"
	"strings"
	"testing"
)

// A row's cost is not what it does to its pick: "Sacrifice this
// enchantment:" sacrifices the Seal, and the destroy is the whole effect.
func TestDestroyOnlyLabelSkipsTheCost(t *testing.T) {
	on := DefaultConfig()
	off := DefaultConfig()
	off.DestroyLabelSkipsCost = false
	for label, want := range map[string][2]bool{
		"Sacrifice this enchantment: Destroy target artifact or enchantment.":           {true, false},
		"{2}, {T}, Sacrifice this artifact: Destroy target artifact.":                   {true, false},
		"{1}{G}, {T}, Exile this card from your graveyard: Destroy target enchantment.": {true, false},
		"{T}: Destroy target tapped creature.":                                          {true, true},
		"When this creature enters, destroy up to one target artifact or enchantment.":  {true, true},
		"Sacrifice this creature: Exile target creature.":                               {false, false},
		"{T}: Destroy target creature. Its controller may sacrifice a land.":            {false, false},
		"{3}: Destroy target creature. It deals damage equal to its power to you.":      {false, false},
	} {
		if got := destroyOnlyLabel(on, label); got != want[0] {
			t.Errorf("on, %q: %v, want %v", label, got, want[0])
		}
		if got := destroyOnlyLabel(off, label); got != want[1] {
			t.Errorf("off, %q: %v, want %v", label, got, want[1])
		}
	}
}

// TestSealOfCleansingSparesIndestructibleThassa pins judged42's
// judged-1c616c15-1656-s0 (seed 7481500, round 9, mkc-blame-game): with
// the switch the bot does not sacrifice Seal of Cleansing to "destroy"
// an indestructible Thassa, God of the Sea; off, it does, at +10.84.
func TestSealOfCleansingSparesIndestructibleThassa(t *testing.T) {
	in := loadStrengthPosition(t, "judged-1c616c15-1656-s0")
	pick := func(cfg Config) string {
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	const atThassa = "Seal of Cleansing: Sacrifice this enchantment: Destroy target artifact or enchantment. targeting Thassa"
	if got := pick(DefaultConfig()); strings.HasPrefix(got, atThassa) {
		t.Errorf("the bot chose %q: Thassa is indestructible", got)
	}
	off := DefaultConfig()
	off.DestroyLabelSkipsCost = false
	if got := pick(off); !strings.HasPrefix(got, atThassa) {
		t.Errorf("switch off: the bot chose %q; the test no longer shows the difference", got)
	}
}
