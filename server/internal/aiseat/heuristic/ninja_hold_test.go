package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ninja_hold_test.go — #6879: a Ninja in hand waits for this turn's
// ninjutsu (ninja_hold.go) instead of being cast in the first main phase.

// ninjaHoldTable is the bot's first main phase on turn 6, four Islands
// untapped, Ninja of the Deep Hours in hand, `mine` on its side and
// `theirs` on seat 1's.
func ninjaHoldTable(t *testing.T, step string, mine, theirs []protocol.CardView) aiseat.Input {
	t.Helper()
	ninja := ninjaCard(cardID(1))
	var bf []protocol.CardView
	for i := range 4 {
		isl := island(cardID(100+i), 0)
		isl.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{U}"}}
		bf = append(bf, isl)
	}
	bf = append(bf, mine...)
	bf = append(bf, theirs...)
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(ninja)),
		newSeat(1, withHandCount(3)),
	},
		withBattlefield(bf...),
		withTurn(6, 0, step),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, ninja.InstanceID, "Cast Ninja of the Deep Hours"))
}

func flier(id string, controller int) protocol.CardView {
	c := creature(id, controller, "Faerie", 1, 1, keywords("flying"))
	c.ManaCost = "{1}{U}"
	return c
}

// A 1/1 flier the opponent cannot block attacks this turn: the Ninja
// waits for its ninjutsu ({1}{U}, two less than its cast).
func TestNinjaWaitsForNinjutsuWithAnUnblockableAttacker(t *testing.T) {
	bear := creature(cardID(30), 1, "Bear", 2, 2)
	in := ninjaHoldTable(t, "precombat_main", []protocol.CardView{flier(cardID(2), 0)}, []protocol.CardView{bear})
	off := withConfig(func(c *heuristic.Config) { c.HoldNinjas = false })
	if got := chose(t, in, decide(t, off, in)); got != "Cast Ninja of the Deep Hours" {
		t.Fatalf("with HoldNinjas off the bot chose %q; the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold for ninjutsu") {
		t.Errorf("chose %q (%q), want the Ninja kept for ninjutsu", got, d.Reason)
	}
	// After combat the attack is over: the second main phase casts it.
	in.View.Turn.Step = "postcombat_main"
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Ninja of the Deep Hours" {
		t.Errorf("postcombat main: chose %q, want the cast", got)
	}
}

// No attacker gets through: the opponent's untapped flier can block ours,
// a summoning-sick creature cannot attack, and an empty board has no
// attacker at all. The Ninja is cast.
func TestNinjaIsCastWithNoAttackerThatGetsThrough(t *testing.T) {
	sick := flier(cardID(3), 0)
	sick.SummoningSick = true
	cases := map[string]aiseat.Input{
		"blocked flier": ninjaHoldTable(t, "precombat_main", []protocol.CardView{flier(cardID(2), 0)}, []protocol.CardView{flier(cardID(31), 1)}),
		"sick flier":    ninjaHoldTable(t, "precombat_main", []protocol.CardView{sick}, []protocol.CardView{creature(cardID(30), 1, "Bear", 2, 2)}),
		"no creature":   ninjaHoldTable(t, "precombat_main", nil, nil),
	}
	for name, in := range cases {
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Ninja of the Deep Hours" {
			t.Errorf("%s: chose %q, want the cast", name, got)
		}
	}
}

// An empty opposing board blocks nothing: a ground creature gets through.
func TestNinjaWaitsWhenTheOpponentHasNoBlockers(t *testing.T) {
	bear := creature(cardID(2), 0, "Bear", 2, 2)
	bear.ManaCost = "{1}{G}"
	in := ninjaHoldTable(t, "precombat_main", []protocol.CardView{bear}, nil)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("chose %q, want the Ninja kept for ninjutsu", got)
	}
}

func TestHoldNinjasIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().HoldNinjas || heuristic.BaselineConfig().HoldNinjas {
		t.Error("want HoldNinjas on in DefaultConfig and off in BaselineConfig")
	}
}
