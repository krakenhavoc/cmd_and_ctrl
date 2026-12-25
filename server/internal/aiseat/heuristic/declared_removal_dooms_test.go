package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// declared_removal_dooms_test.go is Config.DeclaredRemovalDooms
// (declared_removal_dooms.go, #8054).

// doomedGiant is the bot's 6/6 beside Viscera Seer and Blood Artist
// under an opponent's targeted spell with purpose pv.
func doomedGiant(t *testing.T, pv *protocol.PurposeView) aiseat.Input {
	t.Helper()
	seer := viscera(cardID(1), 0)
	artist := payoff(cardID(2), 0, "Blood Artist")
	giant := creature(cardID(3), 0, "Giant", 6, 6)
	giant.ManaCost = "{4}{B}{B}"
	kill, item := removal(1, cardID(9), cardID(3))
	kill.Name = "Go for the Throat"
	kill.Purpose = pv
	v := respond([]protocol.CardView{seer, artist, giant}, kill, item)
	return input(0, v, passMove(0), sacMove(t, 0, cardID(1), "Sacrifice Giant", cardID(3)))
}

// Go for the Throat declares `remove`: the Giant is lost whatever the
// bot does, so it goes to the Seer for the Blood Artist trigger (seed
// 8300103, turn 14: Village Rites passed under it at the Fanatic).
func TestDeclaredRemovalTargetIsSacrificed(t *testing.T) {
	in := doomedGiant(t, &protocol.PurposeView{Answers: &[]string{"remove"}})
	off := withConfig(func(c *heuristic.Config) { c.DeclaredRemovalDooms = false })
	if got := chose(t, in, decide(t, off, in)); got != "Pass priority" {
		t.Fatalf("with DeclaredRemovalDooms off chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Sacrifice Giant" {
		t.Errorf("chose %q, want the doomed Giant sacrificed", got)
	}
}

// A bounce, an undeclared targeted spell and a modal one keep
// RemovalConfidence.
func TestUndeclaredOrBounceRemovalKeepsItsConfidence(t *testing.T) {
	for name, pv := range map[string]*protocol.PurposeView{
		"bounce":     {Answers: &[]string{"remove"}, RemovesByBounce: true},
		"undeclared": nil,
	} {
		in := doomedGiant(t, pv)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
			t.Errorf("%s: chose %q, want a pass", name, got)
		}
	}
	in := doomedGiant(t, &protocol.PurposeView{Answers: &[]string{"remove"}})
	in.View.Stack.Cards[0].Modes = &protocol.ModeSpecView{}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("modal: chose %q, want a pass", got)
	}
}

func TestDeclaredRemovalDoomsIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().DeclaredRemovalDooms || !heuristic.DefaultConfig().DeclaredRemovalDooms {
		t.Error("DeclaredRemovalDooms: want on in DefaultConfig and off in BaselineConfig")
	}
}
