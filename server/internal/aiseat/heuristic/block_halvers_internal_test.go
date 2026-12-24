package heuristic

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_halvers_internal_test.go pins #7725 (Config.BlockKillsHalvers)
// and #7727 (Config.BlockReadsDamageSacrifices) on their judged windows'
// boards.

func loadStrengthWindow(t *testing.T, id string) aiseat.Input {
	t.Helper()
	f, err := os.Open("../suite/testdata/strength/" + id + ".json.gz")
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

func cardNamed(t *testing.T, st *state, name string) *protocol.CardView {
	t.Helper()
	for _, c := range st.bf {
		if c.Name == name && !c.IsToken {
			return c
		}
	}
	t.Fatalf("no %s on the battlefield", name)
	return nil
}

// judged-fbaba31b-1270-s1: killing Shredder is worth the halvings it
// would go on dealing, and is charged Skullclamp's two cards; with the
// switch off neither counts.
func TestHalvingAttackerKillYieldAndClampCharge(t *testing.T) {
	in := loadStrengthWindow(t, "judged-fbaba31b-1270-s1")
	on := NewWithConfig(DefaultConfig())
	off := DefaultConfig()
	off.BlockKillsHalvers = false
	offP := NewWithConfig(off)
	st, stOff := on.newState(in), offP.newState(in)
	shredder := cardNamed(t, st, "Shredder, Shadow Master")
	if y, y0 := st.opposingYield(on.cfg, shredder), stOff.opposingYield(offP.cfg, cardNamed(t, stOff, shredder.Name)); y <= y0 {
		t.Errorf("yield %.2f, want more than the switch-off %.2f: the halvings it would deal", y, y0)
	}
	if got, want := on.killDrawsCharge(st, shredder), 2*st.w.Hand; got != want {
		t.Errorf("clamp charge %.2f, want two cards (%.2f)", got, want)
	}
	if got := offP.killDrawsCharge(stOff, cardNamed(t, stOff, shredder.Name)); got != 0 {
		t.Errorf("switch off: clamp charge %.2f, want 0", got)
	}
	// The guard: an attacker with no clamp on it is charged nothing.
	if got := on.killDrawsCharge(st, cardNamed(t, st, "Syr Konrad, the Grim")); got != 0 {
		t.Errorf("unclamped attacker charged %.2f", got)
	}
}

// judged-fe0de35c-1867-s3, Dralnu stamped as the server sends it now: a
// block kills nothing of it, and adding Frenzied Devils to Deathbloom
// Ritualist's block is worth three more of its controller's permanents.
func TestDralnuBlockIsWorthItsSacrifices(t *testing.T) {
	in := loadStrengthWindow(t, "judged-fe0de35c-1867-s3")
	cs := append([]protocol.CardView(nil), in.View.Battlefield.Cards...)
	for i := range cs {
		if cs[i].Name == "Dralnu, Lich Lord" {
			cs[i].Purpose = &protocol.PurposeView{DamageSacrificesPermanents: true}
		}
	}
	in.View.Battlefield.Cards = cs
	for _, sw := range []bool{true, false} {
		cfg := DefaultConfig()
		cfg.BlockReadsDamageSacrifices = sw
		p := NewWithConfig(cfg)
		st := p.newState(in)
		dralnu := cardNamed(t, st, "Dralnu, Lich Lord")
		rit := cardNamed(t, st, "Deathbloom Ritualist")
		devils := cardNamed(t, st, "Frenzied Devils")
		kill := p.blockKillValue(st, dralnu)
		added := p.blockLossValue(st, dralnu, []*protocol.CardView{rit, devils}) - p.blockLossValue(st, dralnu, []*protocol.CardView{rit})
		if sw {
			if kill != 0 {
				t.Errorf("kill of Dralnu worth %.2f, want 0: damage is never dealt to it", kill)
			}
			if added >= 0 {
				t.Errorf("adding the Devils costs %.2f, want a gain: three more sacrifices", added)
			}
		} else if kill <= 0 || added <= 0 {
			t.Errorf("switch off: kill %.2f and added %.2f, want the old body kill and a pure loss", kill, added)
		}
	}
}
