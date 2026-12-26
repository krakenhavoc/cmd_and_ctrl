package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keep_answers_modes_test.go is Config.KeepAnswersReadBareModes: Abrade's
// "Destroy target artifact." mode, which declares no purpose of its own,
// is kept for a real threat as its damage mode is (arena seed 1584001,
// round 2: the only answer in hand at an opponent's Wayfarer's Bauble).

func noKeepBareModes() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.KeepAnswersReadBareModes = false
	return heuristic.NewWithConfig(c)
}

func TestAKeptAnswerReadsABareMode(t *testing.T) {
	bauble := artifact(cardID(1), 1, "Mind Stone")
	id := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myAbrade(id))), newSeat(1, withHandCount(5)), newSeat(2, withHandCount(5))},
		withBattlefield(append([]protocol.CardView{bauble}, manaLands(2, 0, 100)...)...),
		withTurn(2, 0, "precombat_main"),
	)
	const label = "Abrade the Mind Stone"
	in := input(0, v, passMove(0), abradeMove(t, id, label, 1, bauble.InstanceID))
	if got := chose(t, in, decide(t, noKeepBareModes(), in)); got != label {
		t.Fatalf("switch off: chose %q, want the old %q: the test shows nothing", got, label)
	}
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Pass priority" {
		t.Errorf("chose %q (%q), want Abrade kept for a real threat", chose(t, in, d), d.Reason)
	}
}

func TestKeepAnswersReadBareModesIsOffInTheBaseline(t *testing.T) {
	if !heuristic.DefaultConfig().KeepAnswersReadBareModes || heuristic.BaselineConfig().KeepAnswersReadBareModes {
		t.Error("want KeepAnswersReadBareModes on by default and off in the baseline")
	}
}
