package heuristic

import (
	"strings"
	"testing"
)

// Seed 20310601 (data203), round 18, seq 3924: atraxa-superfriends' own
// Vraska, Betrayal's Sting −2 is on the stack at an opponent's Kodama of
// the East Tree. With the switch off Generous Gift goes at the same Kodama
// above it, as it did in the game.
func TestNoRemovalAboveTheBotsOwnVraskaAtThatCreature10450(t *testing.T) {
	in := loadTestdataInput(t, "testdata/data203-gift-above-vraska.json.gz")
	const kodama = "targeting Kodama of the East Tree"
	if got := windowPick(t, in, noActivatedRemoval); !strings.HasSuffix(got, kodama) {
		t.Errorf("with the switch off chose %q, want %q", got, kodama)
	}
	if got := windowPick(t, in, nil); strings.HasSuffix(got, kodama) {
		t.Errorf("chose %q above the bot's own Vraska −2 at the Kodama", got)
	}
}

// The read is no stronger than the text: only the −2's pick is doomed,
// and it stays doomed with +1/+1 counters, since a Treasure is no creature.
func TestTreasureDoomsOnlyItsPick10450(t *testing.T) {
	in := loadTestdataInput(t, "testdata/data203-gift-above-vraska.json.gz")
	st := New().newState(in)
	var target string
	for i := range in.View.StackItems {
		if it := &in.View.StackItems[i]; it.Kind == "activated" {
			target = it.Targets[0].ID
		}
	}
	if target == "" {
		t.Fatal("no Vraska −2 on the stack")
	}
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if !st.isOpponent(c.Controller) || !isCreature(c) {
			continue
		}
		if got, want := st.doomedOnStack(c, true, true), c.InstanceID == target; got != want {
			t.Errorf("%s doomed %v, want %v", c.Name, got, want)
		}
	}
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.InstanceID == target {
			c.Counters = map[string]int{"+1/+1": 2}
		}
	}
	st = New().newState(in)
	if !st.doomedOnStack(st.bf[target], true, true) {
		t.Error("a pick with +1/+1 counters read as live: it still becomes a Treasure")
	}
}

func TestTreasureRow10450(t *testing.T) {
	for _, tc := range []struct {
		text string
		want bool
	}{
		{"−2: Target creature becomes a Treasure artifact with \"{T}, Sacrifice this artifact: Add one mana of any color\" and loses all other card types and abilities.", true},
		{"Target creature becomes a Treasure artifact with \"{T}, Sacrifice this artifact: Add one mana of any color\" and loses all other card types and abilities until end of turn.", false},
		{"+1: Target artifact or creature loses all abilities and becomes a green Elk creature with base power and toughness 3/3.", false},
		{"Target creature becomes an artifact in addition to its other types.", false},
	} {
		if got := treasureRow(tc.text); got != tc.want {
			t.Errorf("treasureRow(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}
}
