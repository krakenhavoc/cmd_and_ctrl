package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// item_beyond_destroy_test.go covers Config.ThreatReadsItemRemoval
// (#8196): an exile or a bounce declared by a trigger or a bounce spell is
// no threat Flawless Maneuver's indestructible answers.

const castManeuver = "Cast Flawless Maneuver"

func itemRemovalOff() *heuristic.Policy {
	// IndestructibleReadsItemText (#9886) reads the same trigger's text.
	return withConfig(func(c *heuristic.Config) { c.ThreatReadsItemRemoval, c.IndestructibleReadsItemText = false, false })
}

func maneuverBoard() []protocol.CardView {
	return []protocol.CardView{
		creature(cardID(1), 0, "Aurelia, the Law Above", 4, 4, commander(), keywords("flying", "vigilance", "haste")),
		manaLand(cardID(2), 0, "Plains", "Basic Land — Plains", "{W}"),
		manaLand(cardID(3), 0, "Plains", "Basic Land — Plains", "{W}"),
		manaLand(cardID(4), 0, "Plains", "Basic Land — Plains", "{W}"),
	}
}

func withManeuver(v *protocol.GameView) {
	v.Seats[0].Hand = protocol.ZoneView{Kind: "hand", Owner: v.Seats[0].ID, Count: 1, Cards: []protocol.CardView{maneuver(cardID(20))}}
}

// forager is seed 11600015's Bronzebeak Foragers, its enters trigger on
// the stack at Aurelia.
func foragerWindow(t *testing.T, exiles bool) protocol.GameView {
	t.Helper()
	const row = "For each opponent, exile up to one target nonland permanent that player controls until this creature leaves the battlefield"
	f := creature(cardID(9), 1, "Bronzebeak Foragers", 3, 4)
	f.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: row, Enters: true}}
	if exiles {
		f.Purpose = &protocol.PurposeView{EntersExilesEachOpponent: true}
	}
	item := protocol.StackItemView{
		ID: "item-forager", Kind: "triggered", Controller: seatID(1).String(), SourceCardID: f.InstanceID,
		Label:   "Bronzebeak Foragers — " + "for each opponent, exile up to one target nonland permanent that player controls until this creature leaves the battlefield",
		Targets: []protocol.TargetRefView{{Kind: "card", ID: cardID(1)}},
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(append(maneuverBoard(), f)...), withStackItems(item), withTurn(5, 1, "precombat_main"))
	withManeuver(&v)
	return v
}

func TestIndestructibleShieldDoesNotAnswerAnExileTrigger(t *testing.T) {
	v := foragerWindow(t, true)
	in := input(0, v, passMove(0), castMove(t, 0, cardID(20), castManeuver))
	if got := chose(t, in, decide(t, itemRemovalOff(), in)); got != castManeuver {
		t.Fatalf("with the switch off chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("under Bronzebeak Foragers' exile chose %q, want the shield kept", got)
	}
	// The same trigger from a card that declares no exile is read as a
	// destroy by its declarations, and the shield still answers it there;
	// its text says exile, which IndestructibleReadsItemText (#9886) reads.
	v = foragerWindow(t, false)
	in = input(0, v, passMove(0), castMove(t, 0, cardID(20), castManeuver))
	if got := chose(t, in, decide(t, itemTextOff(), in)); got != castManeuver {
		t.Errorf("under an undeclared trigger chose %q, want the shield cast", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("under an undeclared exile trigger chose %q, want the shield kept by its text", got)
	}
}

// bounceWindow is an opponent's Into the Roil at Aurelia: a spell whose
// card declares RemovesByBounce. Seed 11600212's Cryptic Command declares
// its bounce on a mode: aiseat's modal_bounce_shield_test.go (#8210).
func bounceWindow(t *testing.T) protocol.GameView {
	t.Helper()
	c := spell(cardID(9), 1, "Into the Roil", "{1}{U}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, RemovesByBounce: true}
	item := protocol.StackItemView{
		ID: "item-roil", Kind: "spell", Controller: seatID(1).String(), SourceCardID: c.InstanceID,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: cardID(1)}},
	}
	v := respond(maneuverBoard(), c, item)
	withManeuver(&v)
	return v
}

func TestIndestructibleShieldDoesNotAnswerABounce(t *testing.T) {
	v := bounceWindow(t)
	in := input(0, v, passMove(0), castMove(t, 0, cardID(20), castManeuver))
	if got := chose(t, in, decide(t, itemRemovalOff(), in)); got != castManeuver {
		t.Fatalf("with the switch off chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("under Into the Roil chose %q, want the shield kept", got)
	}
}

func TestThreatReadsItemRemovalIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().ThreatReadsItemRemoval || !heuristic.DefaultConfig().ThreatReadsItemRemoval {
		t.Error("ThreatReadsItemRemoval: want on in DefaultConfig and off in BaselineConfig")
	}
}
