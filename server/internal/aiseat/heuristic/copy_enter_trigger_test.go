package heuristic

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// copy_enter_trigger_test.go is #7621's Config.CopyPickSeesEnterTrigger
// (copy_enter_trigger.go).

// TestBenthicAnomalyCopiesTheCreatureThatEntersWithATrigger pins
// judged-ea036c30-1680-s2: at one size for every copy, Pantlaza discovers as
// it enters, and Gemrazer only has reach and trample.
func TestBenthicAnomalyCopiesTheCreatureThatEntersWithATrigger(t *testing.T) {
	const id = "judged-ea036c30-1680-s2"
	if got := pickedLabel(t, DefaultConfig(), id); got != benthicPick+"Pantlaza, Sun-Favored" {
		t.Fatalf("with CopyPickSeesEnterTrigger the token copied %q, want Pantlaza", got)
	}
	off := DefaultConfig()
	off.CopyPickSeesEnterTrigger = false
	if got := pickedLabel(t, off, id); got != benthicPick+"Gemrazer" {
		t.Fatalf("without CopyPickSeesEnterTrigger the token copied %q, want Gemrazer (the window as played)", got)
	}
}

// TestEchoingAssaultCopiesTheForerunners pins judged-952f8eab-2569-s2: a
// second End-Raze Forerunners gives the other attackers +2/+2 again; a second
// Echoing Assault does nothing this turn.
func TestEchoingAssaultCopiesTheForerunners(t *testing.T) {
	const id = "judged-952f8eab-2569-s2"
	const pick = "target nontoken creature that's attacking that player targeting "
	if got := pickedLabel(t, DefaultConfig(), id); got != pick+"End-Raze Forerunners" {
		t.Fatalf("with CopyPickSeesEnterTrigger the token copied %q, want End-Raze Forerunners", got)
	}
	off := DefaultConfig()
	off.CopyPickSeesEnterTrigger = false
	if got := pickedLabel(t, off, id); got != pick+"Echoing Assault" {
		t.Fatalf("without CopyPickSeesEnterTrigger the token copied %q, want Echoing Assault (the window as played)", got)
	}
}

// enterState is a state whose log is entries, for card "a".
func enterState(entries ...protocol.LogEvent) (*state, *protocol.CardView) {
	c := &protocol.CardView{InstanceID: "a", Name: "Beast", TypeLine: "Creature — Beast", Power: 2, Toughness: 2}
	return &state{
		view: &protocol.GameView{Log: entries},
		w:    DefaultWeights(),
		bf:   map[string]*protocol.CardView{"a": c},
	}, c
}

// TestEnterTriggerLabels: only a trigger of the permanent's own, in the
// batch it last entered in, is an enters trigger.
func TestEnterTriggerLabels(t *testing.T) {
	enter := protocol.LogEvent{Kind: protocol.LogZone, CardID: "a", NewZone: "battlefield", Batch: 7}
	trigger := func(card string, batch uint64) protocol.LogEvent {
		return protocol.LogEvent{Kind: protocol.LogTrigger, CardID: card, Batch: batch, Label: "Beast — draw two cards"}
	}
	for name, tc := range map[string]struct {
		log  []protocol.LogEvent
		want []string
	}{
		"as it entered":        {[]protocol.LogEvent{enter, trigger("a", 7)}, []string{"draw two cards"}},
		"later (an attack)":    {[]protocol.LogEvent{enter, trigger("a", 9)}, nil},
		"another permanent's":  {[]protocol.LogEvent{enter, trigger("b", 7)}, nil},
		"entry out of the log": {[]protocol.LogEvent{trigger("a", 7)}, nil},
	} {
		st, c := enterState(tc.log...)
		if got := st.enterTriggerLabels(c); !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %q, want %q", name, got, tc.want)
		}
	}
}

// TestEnterTriggerValue: a trigger that may cost its controller, copy again
// or only look adds nothing; one a row declares is worth what it declares.
func TestEnterTriggerValue(t *testing.T) {
	st, c := enterState()
	p := NewWithConfig(DefaultConfig())
	flat := copyEnterCards * st.w.Hand
	for label, want := range map[string]float64{
		"discover x":                        flat,
		"destroy target permanent":          flat,
		"each player sacrifices a creature": 0,
		"evoke {2}{u}, sacrifice it":        0,
		"create a 1/1 token copy of it":     0,
		"scry 1":                            0,
	} {
		if got := p.enterTriggerValue(st, c, label); got != want {
			t.Errorf("%q: got %.2f, want %.2f", label, got, want)
		}
	}
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "You get {E}{E}", Purpose: &protocol.PurposeView{Energy: 2}}}
	if got, want := p.enterTriggerValue(st, c, "you get {e}{e}"), 2*st.w.Energy; got != want {
		t.Errorf("a declared energy row: got %.2f, want %.2f", got, want)
	}
}

// TestBecomingACopyDoesNotEnter is the guard: Sunfrill Imitator becomes a
// copy of a creature and enters nothing, so an enters trigger the log shows
// leaves its pick alone; a token copy of the same creature counts it.
func TestBecomingACopyDoesNotEnter(t *testing.T) {
	enter := protocol.LogEvent{Kind: protocol.LogZone, CardID: "a", NewZone: "battlefield", Batch: 7}
	trigger := protocol.LogEvent{Kind: protocol.LogTrigger, CardID: "a", Batch: 7, Label: "Beast — draw two cards"}
	price := func(reason string, log ...protocol.LogEvent) float64 {
		st, c := enterState(log...)
		c.Controller, st.me = "me", "me"
		v, ok := NewWithConfig(DefaultConfig()).tokenCopyPickValue(st, &protocol.PendingChoiceView{
			Reason: reason, PickTarget: &protocol.LegalTargetsView{Cards: []string{"a"}},
		}, []targetRef{{Kind: "card", ID: "a"}})
		if !ok {
			t.Fatalf("%q is not read as a copy", reason)
		}
		return v
	}
	const become, token = "this creature becomes a copy of target creature you control", "create a token that's a copy of target creature you control"
	if with, without := price(become, enter, trigger), price(become); with != without {
		t.Errorf("becoming a copy: %.4f with an enters trigger in the log, %.4f without", with, without)
	}
	if with, without := price(token, enter, trigger), price(token); with <= without {
		t.Errorf("a token copy: %.4f with an enters trigger in the log, not above %.4f without", with, without)
	}
}
