package heuristic

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// life_save_rows_internal_test.go pins #9177 (life_save_rows.go) on the
// three windows of seed 9100201, round 8: the bot at 17 with three Foods
// and three lands, attacked by Kaust 2/2, Bennie Bracks 3/2, Gisela 5/5
// flying first strike (every source of hers dealing double), Temur War
// Shaman 4/5 and a face-down 2/2.

func foodSaveWindow(t *testing.T, name string) aiseat.Input {
	t.Helper()
	f, err := os.Open("testdata/food-save-" + name + "-s2.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	var pos struct {
		Input aiseat.Input `json:"input"`
	}
	if err := json.NewDecoder(zr).Decode(&pos); err != nil {
		t.Fatal(err)
	}
	return pos.Input
}

func foodSaveChoice(t *testing.T, in aiseat.Input, on bool) string {
	t.Helper()
	cfg := DefaultConfig()
	cfg.LifeRowsSaveFromLethal = on
	d, err := NewWithConfig(cfg).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("on=%v: %s (%s)", on, in.Moves[d.Index].Label, d.Reason)
	return in.Moves[d.Index].Label
}

func setMyLife(in *aiseat.Input, life int) *protocol.PlayerView {
	for i := range in.View.Seats {
		if s := &in.View.Seats[i]; s.ID == in.Seat.String() {
			s.Life = life
			return s
		}
	}
	return nil
}

const (
	foodAttackers = "attackers-9100201-1711"
	foodBlockers  = "blockers-9100201-1718"
	foodFirst     = "first-strike-9100201-1726"
	eatsFood      = "Food: "
	passes        = "Pass priority"
)

// 9 unblocked power doubled is 18, and 17 + 3 outlives it. After Gisela's
// first strike the bot is at 7 with 8 to come, and 7 + 3 does.
func TestAFoodOutlivesLethalCombat(t *testing.T) {
	for _, name := range []string{foodBlockers, foodFirst} {
		in := foodSaveWindow(t, name)
		if got := foodSaveChoice(t, in, false); got != passes {
			t.Fatalf("%s: switch off chose %q; the window no longer shows the difference", name, got)
		}
		if got := foodSaveChoice(t, in, true); !strings.HasPrefix(got, eatsFood) {
			t.Errorf("%s: chose %q, want a Food", name, got)
		}
	}
}

// At declare attackers two untapped creatures can still block.
func TestNoFoodBeforeTheBlocks(t *testing.T) {
	if got := foodSaveChoice(t, foodSaveWindow(t, foodAttackers), true); got != passes {
		t.Errorf("chose %q before blocks, want the pass", got)
	}
}

// With no creature that could block, the damage is settled already.
func TestAFoodAtDeclareAttackersWithNoBlocker(t *testing.T) {
	in := foodSaveWindow(t, foodAttackers)
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.Controller == in.Seat.String() && isCreature(c) {
			c.Tapped = true
		}
	}
	// 16 power doubled is 32.
	setMyLife(&in, 31)
	if got := foodSaveChoice(t, in, true); !strings.HasPrefix(got, eatsFood) {
		t.Errorf("chose %q, want a Food", got)
	}
}

// The edges: a life the attack doesn't take, one no Food the lands pay for
// outlives (three lands are one Food), and one it can't gain.
func TestNoFoodThatDoesNotDecide(t *testing.T) {
	for _, tc := range []struct {
		name string
		life int
		lock bool
		want string
	}{
		{"19 life lives", 19, false, passes},
		{"18 life dies, 21 lives", 18, false, eatsFood},
		{"16 + 3 lives", 16, false, eatsFood},
		{"15 + 3 dies", 15, false, passes},
		{"can't gain life", 17, true, passes},
	} {
		in := foodSaveWindow(t, foodBlockers)
		setMyLife(&in, tc.life).CantGainLife = tc.lock
		if got := foodSaveChoice(t, in, true); !strings.HasPrefix(got, tc.want) {
			t.Errorf("%s: chose %q, want %q", tc.name, got, tc.want)
		}
	}
}

// Two Foods are counted together when the mana pays for both, one at a
// time: while the first is on the stack the bot waits to see its life.
func TestFoodsCountTogetherOneAtATime(t *testing.T) {
	in := foodSaveWindow(t, foodBlockers)
	setMyLife(&in, 15)
	for i := range in.View.Battlefield.Cards {
		c := in.View.Battlefield.Cards[i]
		if c.Controller == in.Seat.String() && c.Name == "Forest" && !c.Tapped {
			c.InstanceID = "33333333-3333-3333-3333-333333333333"
			in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, c)
			break
		}
	}
	if got := foodSaveChoice(t, in, true); !strings.HasPrefix(got, eatsFood) {
		t.Fatalf("chose %q at 15 with four lands, want the first of two Foods", got)
	}
	in.View.StackItems = []protocol.StackItemView{{ID: "food", Kind: "activated", Controller: in.Seat.String(), SourceCardID: "gone"}}
	if got := foodSaveChoice(t, in, true); got != passes {
		t.Errorf("chose %q with a Food on the stack, want to let it resolve", got)
	}
}

// Commander damage and poison are not outlived by life.
func TestNoFoodWhenLifeIsNotWhatKills(t *testing.T) {
	in := foodSaveWindow(t, foodBlockers)
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; strings.HasPrefix(c.Name, "Gisela") {
			c.IsCommander = true
			setMyLife(&in, 17).CommanderDamage[c.InstanceID] = 11
		}
	}
	if got := foodSaveChoice(t, in, true); got != passes {
		t.Errorf("chose %q under lethal commander damage, want the pass", got)
	}
	in = foodSaveWindow(t, foodBlockers)
	setMyLife(&in, 17).Poison = 9
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; strings.HasPrefix(c.Name, "Kaust") {
			c.Abilities = append(c.Abilities, "infect")
		}
	}
	if got := foodSaveChoice(t, in, true); got != passes {
		t.Errorf("chose %q under lethal poison, want the pass", got)
	}
}

// After first strike a blocked attacker whose blocker has died is still
// blocked, so its damage is not counted.
func TestADeadBlockerStillBlocks(t *testing.T) {
	in := foodSaveWindow(t, foodFirst)
	setMyLife(&in, 9) // 8 to come
	kept := in.View.Battlefield.Cards[:0:0]
	for _, c := range in.View.Battlefield.Cards {
		if c.Name != "Rhino Warrior" {
			kept = append(kept, c)
		}
	}
	in.View.Battlefield.Cards = kept
	if got := foodSaveChoice(t, in, true); got != passes {
		t.Errorf("chose %q with Temur War Shaman still blocked, want the pass", got)
	}
}

// Burn on the stack that kills the bot is outlived the same way, by a
// repeatable row too, which otherwise waits for the stack as a mana sink.
func TestALifeRowAnswersBurnOnTheStack(t *testing.T) {
	in := foodSaveWindow(t, foodBlockers)
	in.View.Turn.Step = "precombat_main"
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		c.AttackingTarget, c.BlockingTarget = "", ""
		if c.Name == "Food" {
			r := &c.ActivatedAbilities[0]
			r.TapCost, r.SacrificeSelf = false, false
		}
	}
	setMyLife(&in, 4)
	axe := protocol.CardView{InstanceID: "axe", Name: "Lava Axe", TypeLine: "Sorcery", ManaCost: "{4}{R}",
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 5}}}}
	in.View.Stack.Cards = []protocol.CardView{axe}
	in.View.StackItems = []protocol.StackItemView{{ID: "axe", Kind: "spell", Controller: in.View.Seats[0].ID, SourceCardID: "axe",
		Targets: []protocol.TargetRefView{{Kind: "player", ID: in.Seat.String()}}}}
	var moves []legal.Move
	for _, m := range in.Moves {
		if m.Label == passes || strings.HasPrefix(m.Label, eatsFood) {
			moves = append(moves, m)
		}
	}
	in.Moves = moves
	if got := foodSaveChoice(t, in, false); got != passes {
		t.Fatalf("switch off chose %q; the window no longer shows the difference", got)
	}
	if got := foodSaveChoice(t, in, true); !strings.HasPrefix(got, eatsFood) {
		t.Errorf("chose %q under the Lava Axe, want the life", got)
	}
	setMyLife(&in, 2)
	if got := foodSaveChoice(t, in, true); got != passes {
		t.Errorf("chose %q at 2 life, which the life can't save, want the pass", got)
	}
}
