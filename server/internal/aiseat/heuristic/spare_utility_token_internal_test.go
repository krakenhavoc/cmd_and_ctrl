package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// spare_utility_token_internal_test.go, #8354: data99's logged window
// (seed 9999100, round 14), Laurine's goad paid with Thought Vessel or any
// of eleven Bloods.

// goadPayments prices Laurine's goad sacrificing the Vessel and the best
// Blood payment.
func goadPayments(t *testing.T, cfg Config, in aiseat.Input) (vessel, blood float64) {
	t.Helper()
	p := NewWithConfig(cfg)
	st := p.newState(in)
	vessel, blood = -1e9, -1e9
	for _, m := range in.Moves {
		if !strings.HasPrefix(m.Label, "Laurine, the Diversion:") {
			continue
		}
		v, _ := p.valueOf(st, m)
		switch {
		case strings.Contains(m.Label, "(sacrificing Thought Vessel)"):
			vessel = v
		case strings.Contains(m.Label, "(sacrificing Blood)"):
			blood = max(blood, v)
		}
	}
	if vessel == -1e9 || blood == -1e9 {
		t.Fatal("the window offers no Vessel or no Blood payment")
	}
	return vessel, blood
}

func TestEleventhBloodIsPaidBeforeTheLastRock(t *testing.T) {
	in := loadTestdataInput(t, "testdata/data99-fixer-then-goad.json.gz")
	vessel, blood := goadPayments(t, DefaultConfig(), in)
	if blood <= vessel {
		t.Errorf("Blood %.2f, Vessel %.2f: want a spare Blood to be the cheaper payment", blood, vessel)
	}
	off := DefaultConfig()
	off.PriceSpareUtilityTokens = false
	vessel, blood = goadPayments(t, off, in)
	if blood >= vessel {
		t.Errorf("switch off: Blood %.2f, Vessel %.2f, want the logged order (Vessel first)", blood, vessel)
	}
}

// With only three Bloods none is spare: each still costs its board value.
func TestThirdBloodIsNotSpare(t *testing.T) {
	in := loadTestdataInput(t, "testdata/data99-fixer-then-goad.json.gz")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	var bloods []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Name == "Blood" && c.Controller == st.me {
			bloods = append(bloods, c)
		}
	}
	if len(bloods) != 11 {
		t.Fatalf("%d Bloods, want 11", len(bloods))
	}
	if !st.utilityToken(bloods[0]) {
		t.Fatal("a Blood is not read as a utility token")
	}
	if !p.spareUtilityToken(st, bloods[0], []string{bloods[0].InstanceID}) {
		t.Error("the eleventh Blood is not spare")
	}
	// Paying with eight leaves three: each of those eight is spare...
	var eight []string
	for _, b := range bloods[:8] {
		eight = append(eight, b.InstanceID)
	}
	if !p.spareUtilityToken(st, bloods[0], eight) {
		t.Error("with three Bloods kept, the paid one is not spare")
	}
	// ...but paying with nine leaves two, and none is.
	if p.spareUtilityToken(st, bloods[0], append(eight, bloods[8].InstanceID)) {
		t.Error("with two Bloods kept, the paid one is spare")
	}
	// Not an opponent's, a creature token or a Treasure.
	ape := &protocol.CardView{Name: "Ape", IsToken: true, Controller: st.me, TypeLine: "Token Creature — Ape"}
	if st.utilityToken(ape) {
		t.Error("a creature token read as a utility token")
	}
	treasure := *bloods[0]
	treasure.ManaAbilities = []protocol.ManaAbilityView{{}}
	if st.utilityToken(&treasure) {
		t.Error("a token with a mana ability read as a utility token")
	}
}
