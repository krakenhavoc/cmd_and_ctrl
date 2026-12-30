package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

const impetusAtGrothama = "Cast Martial Impetus targeting Grothama, All-Devouring"

// judged143, seed 14310101, round 4, seq 245, heads-up: the bot cast
// Martial Impetus (+1/+1, goaded) on the only opponent's 10/8 Grothama
// at +17.78, priced as removal of it. None of the bot's creatures holds
// Grothama's attack, which hit the bot for 11 the next turn. The window
// is the strength position, as the decision log recorded it.
func TestHeadsUpGoadAuraIsNoRemoval(t *testing.T) {
	in := loadTestdataInput(t, "../suite/testdata/strength/judged-8f9287ec-245-s1.json.gz")
	got := decideLabel(t, DefaultConfig(), in)
	t.Logf("switch on: %s", got)
	if got == impetusAtGrothama {
		t.Errorf("switch on: chose %q, want no goad Aura on the opponent's Grothama", got)
	}
	off := DefaultConfig()
	off.HeadsUpGoadAuraIsGift = false
	if got := decideLabel(t, off, in); got != impetusAtGrothama {
		t.Errorf("switch off: chose %q, want the logged %q", got, impetusAtGrothama)
	}
}

// The check itself, on the same window: the Aura at Grothama is a gift;
// with a second opponent alive, or with an untapped blocker of the bot's
// that holds Grothama, it is not.
func TestHeadsUpGoadAuraGift(t *testing.T) {
	in := loadTestdataInput(t, "../suite/testdata/strength/judged-8f9287ec-245-s1.json.gz")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	var aura, groth *protocol.CardView
	for i := range st.view.Seats {
		if st.view.Seats[i].ID != st.me {
			continue
		}
		for j := range st.view.Seats[i].Hand.Cards {
			if c := &st.view.Seats[i].Hand.Cards[j]; c.Name == "Martial Impetus" {
				aura = c
			}
		}
	}
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; strings.HasPrefix(c.Name, "Grothama") {
			groth = c
		}
	}
	if aura == nil || groth == nil {
		t.Fatalf("cards not found: aura %v grothama %v", aura != nil, groth != nil)
	}
	if _, gift, ok := p.headsUpGoadAuraPick(st, aura, groth); !ok || !gift {
		t.Errorf("heads-up, unheld: got gift %v ok %v, want the Aura at Grothama read as a gift", gift, ok)
	}
	off := NewWithConfig(BaselineConfig())
	if _, _, ok := off.headsUpGoadAuraPick(off.newState(in), aura, groth); ok {
		t.Error("baseline: want the switch off")
	}

	// A third seat still alive: the goad turns the attack elsewhere.
	three := in
	three.View.Seats = append(append([]protocol.PlayerView(nil), in.View.Seats...), protocol.PlayerView{ID: "00000000-0000-0000-0000-000000000077", Name: "heuristic2", Seat: 2, Life: 40})
	st3 := p.newState(three)
	if _, _, ok := p.headsUpGoadAuraPick(st3, aura, groth); ok {
		t.Error("two opponents left: want the ordinary price")
	}

	// A blocker of the bot's that kills Grothama holds its attack.
	held := in
	held.View.Battlefield.Cards = append(append([]protocol.CardView(nil), in.View.Battlefield.Cards...),
		protocol.CardView{InstanceID: "10000000-0000-0000-0000-000000000901", Name: "Wall of Doom", Owner: st.me, Controller: st.me,
			TypeLine: "Creature — Wall", Power: 12, Toughness: 12, KnownByYou: true, SummoningSick: true})
	stH := p.newState(held)
	gv, gift, ok := p.headsUpGoadAuraPick(stH, aura, stH.bf[groth.InstanceID])
	if !ok || gift {
		t.Errorf("a 12/12 of the bot's holds Grothama: got gift %v ok %v, want a held goad", gift, ok)
	}
	if want := p.goadPickValue(stH, stH.bf[groth.InstanceID]); gv != want {
		t.Errorf("held goad priced %.2f, want goadPickValue's %.2f", gv, want)
	}
}

func TestGoadsAndPumpsAttached(t *testing.T) {
	rows := func(labels ...string) *protocol.CardView {
		c := &protocol.CardView{}
		for _, l := range labels {
			c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{Kind: "static", Label: l})
		}
		return c
	}
	for _, tc := range []struct {
		c    *protocol.CardView
		want bool
	}{
		{rows("Attached creature gets +1/+1.", "Attached creature is goaded."), true},
		{rows("Attached creature gets +2/+0.", "Attached creature is goaded."), true},
		{rows("Attached creature gets +4/-1.", "Attached creature is goaded."), false},
		{rows("Attached creature is goaded."), false},
		{rows("Attached creature gets +2/+2."), false},
	} {
		if got := goadsAndPumpsAttached(tc.c); got != tc.want {
			t.Errorf("%v: got %v, want %v", tc.c.AbilityRows, got, tc.want)
		}
	}
}

// The replay of seed 14310101 with the gift alone (seq 246): the Aura went
// on Jolrael, a 1/2 that Nelly Borca holds, still priced as removal of it
// (a +9.40 plan with Puppet Master), and the bot tapped out under
// Grothama. A held goad is worth what the goad stops. With the switch off
// the Aura goes back on Grothama.
func TestHeadsUpHeldGoadAuraIsNoRemoval(t *testing.T) {
	in := loadTestdataInput(t, "../suite/testdata/strength/judged-f8fcccb3-246-s1.json.gz")
	got := decideLabel(t, DefaultConfig(), in)
	t.Logf("switch on: %s", got)
	if strings.HasPrefix(got, "Cast Martial Impetus") {
		t.Errorf("switch on: chose %q, want no goad Aura at the opponent's creatures", got)
	}
	off := DefaultConfig()
	off.HeadsUpGoadAuraIsGift = false
	if got := decideLabel(t, off, in); got != impetusAtGrothama {
		t.Errorf("switch off: chose %q, want %q", got, impetusAtGrothama)
	}
}
