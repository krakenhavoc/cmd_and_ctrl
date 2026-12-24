package heuristic

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// Tests for #7276's Config.HandRockNextTurn (hand_rock_next.go),
// SpareRockHoldsInstants (spare_rock_instants.go) and
// LandfallTeamCounters (landfall_team.go), on the judged windows that
// SpareRockHandNeed left.

// TestARockIsKeptForWhatTheHandStillPlans pins the five windows: with the
// switch on the bot makes the judge's move, and with it off its old one.
func TestARockIsKeptForWhatTheHandStillPlans(t *testing.T) {
	handRock := func(c *Config) { c.HandRockNextTurn = false }
	for _, tc := range []struct {
		id, want, old string
		off           func(*Config)
	}{
		// Mana spent; Crowded Crypt, a rock, in hand.
		{"judged-0625629c-1357-s3", "Pass priority", sphereDraw, handRock},
		// Mana spent; Mind Stone and two lands in hand.
		{"judged-56f67695-1077-s3", "Pass priority", sphereDraw, handRock},
		// Thought Vessel castable: the rock the draw waits for is cast.
		{"judged-48e4bed4-1210-s3", "Cast Thought Vessel", "Pass priority", handRock},
		// Heroic Intervention and Fog want all three open mana.
		{"judged-746f15a1-2729-s2", "Pass priority", mindStoneDraw,
			func(c *Config) { c.SpareRockHoldsInstants = false }},
		// Avenger of Zendikar and five Plants.
		{"judged-7964e286-983-s2", "Cast Rampant Growth", "Cast Swiftfoot Boots",
			func(c *Config) { c.LandfallTeamCounters = false }},
	} {
		t.Run(tc.id, func(t *testing.T) {
			in := loadStrengthPosition(t, tc.id)
			if got := spareRockChose(t, in, DefaultConfig()); got != tc.want {
				t.Errorf("chose %q, want %q", got, tc.want)
			}
			off := DefaultConfig()
			tc.off(&off)
			if got := spareRockChose(t, in, off); got != tc.old {
				t.Errorf("switch off: chose %q, want the old %q", got, tc.old)
			}
		})
	}
}

// TestASpareRockIsStillCashedIn is the other direction: a hand the other
// sources cover, with no rock in it and no instant that needs this one's
// mana, still gives the rock up for a card.
func TestASpareRockIsStillCashedIn(t *testing.T) {
	for _, tc := range []struct {
		id, draw, why string
		hand          []string
	}{
		{"judged-56f67695-1077-s3", sphereDraw, "eight other sources and only lands in hand",
			[]string{"Urza's Tower", "Urza's Mine"}},
		{"judged-0625629c-1357-s3", sphereDraw, "seven other sources cover 4 + 3",
			[]string{"Pitiless Plunderer", "Squirrel Mob"}},
		{"judged-746f15a1-2729-s2", mindStoneDraw, "twelve other sources, and two lands open for Fog",
			[]string{"Fog", "Descent into Avernus"}},
	} {
		t.Run(tc.id, func(t *testing.T) {
			in := loadStrengthPosition(t, tc.id)
			keepHand(&in, tc.hand...)
			if got := spareRockChose(t, in, DefaultConfig()); got != tc.draw {
				t.Errorf("chose %q, want %q: %s", got, tc.draw, tc.why)
			}
		})
	}
}

// TestLandfallTeamCountersCountTheTeam: a land pays a counter for each
// Plant, and nothing once the Plants are gone.
func TestLandfallTeamCountersCountTheTeam(t *testing.T) {
	in := loadStrengthPosition(t, "judged-7964e286-983-s2")
	cfg := DefaultConfig()
	st := NewWithConfig(cfg).newState(in)
	if got, want := st.landfallPayoff(cfg), 5*(st.w.Power+st.w.Toughness); got != want {
		t.Errorf("five Plants: a land pays %.2f, want %.2f", got, want)
	}
	kept := in.View.Battlefield.Cards[:0:0]
	for _, c := range in.View.Battlefield.Cards {
		if c.Name != "Plant" {
			kept = append(kept, c)
		}
	}
	in.View.Battlefield.Cards = kept
	st = NewWithConfig(cfg).newState(in)
	if got := st.landfallPayoff(cfg); got != 0 {
		t.Errorf("no Plant: a land pays %.2f, want 0", got)
	}
}

// TestFeedsTheTableReadsOnlyBattlefieldRows pins data58's crash (seed
// 7810005, turn 19, the ta11c cube decks): rockLeavesInstants asks
// feedsTheTable about every activation on offer, and an activation whose
// source is not on the battlefield (a card cycled from hand, an
// ability used from the graveyard) has no entry in st.bf, so reading its
// row dereferenced a nil card and the seat panicked. Such a row is not
// one that feeds the table: the answer is false.
func TestFeedsTheTableReadsOnlyBattlefieldRows(t *testing.T) {
	in := loadStrengthPosition(t, "judged-48e4bed4-1210-s3")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	m := legal.Move{
		Kind:   legal.KindActivate,
		Params: json.RawMessage(`{"source_card_id":"` + uuid.NewString() + `","ability_index":0}`),
	}
	if p.feedsTheTable(st, m, 0) {
		t.Error("an activation from off the battlefield read as feeding the table")
	}
}
