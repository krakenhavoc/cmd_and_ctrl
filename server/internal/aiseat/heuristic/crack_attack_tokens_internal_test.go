package heuristic

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// The look47 windows (#10363): curated table 2, seed 474701200 (develop
// de54fd58e), round 7. wubrg-dragons (heuristic3) is on 2 life with
// Tiamat and Dragonlord Atarka; mono-white-weenie (heuristic1, 33) has
// Adeline, Resplendent Cathar untapped as a 1/4. Seq 1006 is the first
// attacker's decision, seq 1007 Tiamat's after Atarka went.

// TestTheRaceSeesAdelinesHumans10363: the attrition race at heuristic1
// read a crack-back of 1 against 2 life; with Adeline's Humans it is
// not taken.
func TestTheRaceSeesAdelinesHumans10363(t *testing.T) {
	in := loadTestdataInput(t, "testdata/look47-dragons-past-adeline.json.gz")
	d, err := NewWithConfig(DefaultConfig()).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(d.Reason, "crack-back 1 < my 2") {
		t.Fatalf("picked %q (%s): the race still reads Adeline at 1", in.Moves[d.Index].Label, d.Reason)
	}
}

// TestTiamatStaysHomeAgainstAdeline10363: with Atarka sent, Tiamat is the
// one blocker left for Adeline, and it stays home.
func TestTiamatStaysHomeAgainstAdeline10363(t *testing.T) {
	in := loadTestdataInput(t, "testdata/look47-tiamat-past-adeline.json.gz")
	d, err := NewWithConfig(DefaultConfig()).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if got := in.Moves[d.Index].Label; strings.HasPrefix(got, "Attack") {
		t.Fatalf("picked %q (%s), want Tiamat home", got, d.Reason)
	}
}

// TestWithAttackTokensGrowsAdeline10363: Adeline grows by a Human for
// each of her controller's two live opponents (heuristic2 is out), and
// the Human aimed at the bot joins the swing as a 1/1.
func TestWithAttackTokensGrowsAdeline10363(t *testing.T) {
	in := loadTestdataInput(t, "testdata/look47-dragons-past-adeline.json.gz")
	st := NewWithConfig(DefaultConfig()).newState(in)
	var adeline *protocol.CardView
	for _, c := range st.bf {
		if c.Name == "Adeline, Resplendent Cathar" {
			adeline = c
		}
	}
	if adeline == nil || adeline.Power != 1 {
		t.Fatalf("Adeline %+v, want the window's 1/4", adeline)
	}
	theirs := []*protocol.CardView{adeline}
	out := st.withAttackTokens(adeline.Controller, theirs)
	if len(out) != 2 {
		t.Fatalf("got %d attackers, want Adeline and one Human", len(out))
	}
	if out[0].Power != 3 {
		t.Errorf("Adeline at %d power, want 1 + 2 Humans", out[0].Power)
	}
	if h := out[1]; !h.IsToken || h.Power != 1 || h.AttackingTarget != st.me {
		t.Errorf("token %+v, want a 1/1 attacking the bot", h)
	}
	if adeline.Power != 1 || len(theirs) != 1 {
		t.Error("the view's Adeline or the caller's slice was changed")
	}
	// Keep-home's read adds the Human and leaves Adeline as she is.
	if got := st.withAttackTokensOnly(adeline.Controller, theirs); len(got) != 2 || got[0].Power != 1 || got[1].Power != 1 {
		t.Errorf("tokens only: %d attackers, Adeline at %d, want her at 1 and one Human", len(got), got[0].Power)
	}
	if got := st.withAttackTokens(adeline.Controller, theirs, map[string]bool{adeline.InstanceID: true}); len(got) != 1 || got[0].Power != 1 {
		t.Error("Adeline gone still made her Humans")
	}
	if got := st.withAttackTokens(adeline.Controller, nil); len(got) != 0 {
		t.Error("no attacker, but the attack rows fired")
	}
	st.crackGrowth = false
	if got := st.withAttackTokens(adeline.Controller, theirs); len(got) != 1 || got[0].Power != 1 {
		t.Error("with CrackBackTeamGrowth off the tokens were still added")
	}
}
