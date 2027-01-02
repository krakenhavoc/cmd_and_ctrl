package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func noActivatedRemoval(c *Config) { c.StackActivatedRemoval = false }

func remove(pv protocol.PurposeView) *protocol.PurposeView {
	pv.Answers = &[]string{"remove"}
	return &pv
}

// activatedRemovalWindow loads a recorded window with the activated item on
// the stack coming from a row that declares pv. The windows were recorded
// before Soul Snare and Stalking Leonin declared removes_by_exile.
func activatedRemovalWindow(t *testing.T, file string, pv *protocol.PurposeView) (aiseat.Input, *protocol.StackItemView) {
	t.Helper()
	in := loadTestdataInput(t, "testdata/"+file+".json.gz")
	var item *protocol.StackItemView
	for i := range in.View.StackItems {
		if in.View.StackItems[i].Kind == "activated" {
			item = &in.View.StackItems[i]
		}
	}
	zones := [][]protocol.CardView{in.View.Battlefield.Cards}
	for i := range in.View.Seats {
		zones = append(zones, in.View.Seats[i].Graveyard.Cards)
	}
	found := false
	for _, z := range zones {
		for i := range z {
			if z[i].InstanceID != item.SourceCardID {
				continue
			}
			for j := range z[i].AbilityRows {
				if r := &z[i].AbilityRows[j]; r.Label == item.Label {
					r.Purpose, found = pv, true
				}
			}
			for j := range z[i].ActivatedAbilities {
				if r := &z[i].ActivatedAbilities[j]; r.Label == item.Label {
					r.Purpose = pv
				}
			}
		}
	}
	if !found {
		t.Fatalf("%s: no row %q", file, item.Label)
	}
	return in, item
}

const (
	afterSnare  = "9574-labyrinth-after-soul-snare"
	afterLeonin = "9574-path-after-leonin"
)

// Seed 9510070, turn 7: the teammate has sacrificed Soul Snare to exile
// Patron of the Vein, so Labyrinth of Skophos goes at the 5/5 lifelink
// Vampire. Seed 9510010, turn 6: the teammate's Stalking Leonin is exiling
// Goldspan Dragon, so Path to Exile goes elsewhere. Of the other two
// attackers, Aetherborn Marauder is a 2/2 whose only trigger is its spent
// enters row, a chip attack the hold waits out since #9030
// (Config.ChipSkipsNonHitRows), so Path goes at Olivia, Opulent Outlaw,
// whose hit makes a Treasure. With that switch off it goes at the Marauder.
func TestActivatedRemovalWindows(t *testing.T) {
	for _, tc := range []struct{ file, was, want string }{
		{afterSnare, "targeting Patron of the Vein", "targeting Vampire"},
		{afterLeonin, "targeting Goldspan Dragon", "targeting Olivia, Opulent Outlaw"},
	} {
		in, _ := activatedRemovalWindow(t, tc.file, remove(protocol.PurposeView{RemovesByExile: true}))
		if tc.file == afterSnare {
			// #10383: 11 still comes at 10 life without the Patron and the
			// Vampire, so the Labyrinth waits for the Take the Bait in hand
			// (shield_lethal_take_internal_test.go). Without the fog the
			// window shows the pick.
			dropFromHand(t, &in, "Take the Bait")
		}
		if got := windowPick(t, in, noActivatedRemoval); !strings.HasSuffix(got, tc.was) {
			t.Errorf("with the switch off chose %q, want %q", got, tc.was)
		}
		if got := windowPick(t, in, nil); !strings.HasSuffix(got, tc.want) {
			t.Errorf("chose %q, want %q", got, tc.want)
		}
	}
	in, _ := activatedRemovalWindow(t, afterLeonin, remove(protocol.PurposeView{RemovesByExile: true}))
	hitRowsOff := func(c *Config) { c.ChipSkipsNonHitRows = false }
	if got, want := windowPick(t, in, hitRowsOff), "targeting Aetherborn Marauder"; !strings.HasSuffix(got, want) {
		t.Errorf("with ChipSkipsNonHitRows off chose %q, want %q", got, want)
	}
}

// The same doom is read at a table with no teams, for the pick alone.
func TestActivatedRemovalReadWithoutTeams(t *testing.T) {
	in, item := activatedRemovalWindow(t, afterSnare, remove(protocol.PurposeView{RemovesByExile: true}))
	for i := range in.View.Seats {
		in.View.Seats[i].Team = 0
	}
	st := New().newState(in)
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if got, want := st.doomedOnStack(c, true, true), c.InstanceID == item.Targets[0].ID; got != want {
			t.Errorf("%s doomed: %v, want %v", c.Name, got, want)
		}
	}
}

// TestActivatedRemovalIsNoStrongerThanItsRow: only a row that declares both
// that it removes and how dooms its pick.
func TestActivatedRemovalIsNoStrongerThanItsRow(t *testing.T) {
	pump := []protocol.TargetPurposeView{{Slot: 0, Pump: &protocol.PumpView{Toughness: -1}}}
	cases := []struct {
		name           string
		purpose        *protocol.PurposeView
		indestructible bool
		want           bool
	}{
		{name: "exile", purpose: remove(protocol.PurposeView{RemovesByExile: true}), want: true},
		{name: "exile, indestructible", purpose: remove(protocol.PurposeView{RemovesByExile: true}), indestructible: true, want: true},
		{name: "destroy", purpose: remove(protocol.PurposeView{DestroysTarget: true}), want: true},
		{name: "destroy, indestructible", purpose: remove(protocol.PurposeView{DestroysTarget: true}), indestructible: true},
		{name: "remove alone", purpose: remove(protocol.PurposeView{})},
		{name: "bounce", purpose: remove(protocol.PurposeView{RemovesByBounce: true})},
		{name: "out of combat", purpose: &protocol.PurposeView{RemovesAttacker: true}},
		{name: "a pick declared to shrink", purpose: remove(protocol.PurposeView{DestroysTarget: true, Targets: &pump})},
		{name: "nothing declared"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in, item := activatedRemovalWindow(t, afterSnare, tc.purpose)
			id := item.Targets[0].ID
			for i := range in.View.Battlefield.Cards {
				if c := &in.View.Battlefield.Cards[i]; c.InstanceID == id && tc.indestructible {
					c.Abilities = append(c.Abilities, "indestructible")
				}
			}
			st := New().newState(in)
			if got := st.doomedOnStack(st.bf[id], true, true); got != tc.want {
				t.Errorf("doomed %v, want %v", got, tc.want)
			}
			cfg := DefaultConfig()
			noActivatedRemoval(&cfg)
			st = NewWithConfig(cfg).newState(in)
			if st.doomedOnStack(st.bf[id], true, true) {
				t.Error("doomed with the switch off")
			}
		})
	}
}

// A teammate's pending Labyrinth takes its pick out of combat, an
// opponent's doesn't (Config.MateCombatRemoval).
func TestAMatesCombatRemovalIsRead(t *testing.T) {
	for _, tc := range []struct {
		name           string
		on, mate, want bool
	}{{"teammate", true, true, true}, {"teammate, off", false, true, false}, {"opponent", true, false, false}} {
		t.Run(tc.name, func(t *testing.T) {
			in, item := activatedRemovalWindow(t, afterSnare, &protocol.PurposeView{RemovesAttacker: true})
			// stackItemRow reads the activation menu, so the row's source is
			// on the battlefield, as a Labyrinth that only tapped is.
			src := protocol.CardView{InstanceID: "labyrinth", Name: "Labyrinth of Skophos", TypeLine: "Land",
				ActivatedAbilities: []protocol.ActivatedAbilityView{{Label: item.Label, Purpose: &protocol.PurposeView{RemovesAttacker: true}}}}
			for i := range in.View.Seats {
				if s := &in.View.Seats[i]; s.ID != in.Seat.String() && (s.Team == 2) == tc.mate {
					src.Controller, src.Owner = s.ID, s.ID
				}
			}
			item.Controller, item.SourceCardID = src.Controller, src.InstanceID
			in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, src)
			cfg := DefaultConfig()
			cfg.MateCombatRemoval = tc.on
			if got := NewWithConfig(cfg).newState(in).leavesCombat(item.Targets[0].ID); got != tc.want {
				t.Errorf("leaves combat %v, want %v", got, tc.want)
			}
		})
	}
}

func TestActivatedRemovalSwitches(t *testing.T) {
	d, b := DefaultConfig(), BaselineConfig()
	if !d.StackActivatedRemoval || !d.MateCombatRemoval || b.StackActivatedRemoval || b.MateCombatRemoval {
		t.Error("the switches are on in DefaultConfig and off in BaselineConfig")
	}
}
