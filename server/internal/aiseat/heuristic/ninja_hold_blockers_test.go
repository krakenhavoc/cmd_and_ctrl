package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ninja_hold_blockers_test.go pins Config.HoldNinjasPastBlockers
// (#7352): a Ninja waits for its ninjutsu when an attacker gets past
// blockers that would only die blocking it.

// infiltratorTable is judged-7eb69bae-820-s3 cut down: dimir-ninjas'
// first main phase, four lands open (two Islands, two Swamps), Ingenious
// Infiltrator in hand, Yuriko, Solemn Simulacrum and Ink-Eyes on board,
// and `theirs` on seat 1's side.
func infiltratorTable(t *testing.T, step string, theirs ...protocol.CardView) aiseat.Input {
	t.Helper()
	inf := creature(cardID(1), 0, "Ingenious Infiltrator", 2, 3)
	inf.TypeLine = "Creature — Vedalken Ninja"
	inf.ManaCost = "{2}{U}{B}"
	inf.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Draw a card"}}
	inf.ZoneAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: "Ninjutsu {U}{B}", ManaCost: "{U}{B}"}}
	var bf []protocol.CardView
	for i := range 4 {
		l := island(cardID(100+i), 0)
		prod := "{U}"
		if i >= 2 {
			l.Name, l.TypeLine, prod = "Swamp", "Basic Land — Swamp", "{B}"
		}
		l.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: prod}}
		bf = append(bf, l)
	}
	yur := creature(cardID(2), 0, "Yuriko, the Tiger's Shadow", 1, 3, commander())
	yur.TypeLine = "Legendary Creature — Human Ninja"
	solemn := creature(cardID(3), 0, "Solemn Simulacrum", 2, 2)
	solemn.TypeLine = "Artifact Creature — Golem"
	inkEyes := creature(cardID(4), 0, "Ink-Eyes, Servant of Oni", 5, 4)
	inkEyes.TypeLine = "Legendary Creature — Rat Ninja"
	bf = append(bf, yur, solemn, inkEyes)
	bf = append(bf, theirs...)
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(inf)),
		newSeat(1, withHandCount(3)),
	},
		withBattlefield(bf...),
		withTurn(19, 0, step),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, inf.InstanceID, "Cast Ingenious Infiltrator"))
}

// Seat 1's 1/1 and 2/2 die blocking Ink-Eyes and do not kill it: the
// Infiltrator waits for its ninjutsu.
func TestNinjaWaitsPastBlockersThatOnlyDie(t *testing.T) {
	in := infiltratorTable(t, "precombat_main",
		creature(cardID(30), 1, "Rat", 1, 1), creature(cardID(31), 1, "Bear", 2, 2))
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold for ninjutsu") {
		t.Errorf("chose %q (%q), want the Infiltrator kept for ninjutsu", got, d.Reason)
	}
	off := withConfig(func(c *heuristic.Config) { c.HoldNinjasPastBlockers = false })
	if got := chose(t, in, decide(t, off, in)); got != "Cast Ingenious Infiltrator" {
		t.Errorf("switch off: chose %q; the test shows nothing", got)
	}
	in.View.Turn.Step = "postcombat_main"
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Ingenious Infiltrator" {
		t.Errorf("postcombat main: chose %q, want the cast", got)
	}
}

// A 6/6 kills Ink-Eyes, and a 2/4 blocks Yuriko and Solemn for free:
// no attacker gets past, so the Infiltrator is cast.
func TestNinjaIsCastWhenABlockProfits(t *testing.T) {
	in := infiltratorTable(t, "precombat_main",
		creature(cardID(30), 1, "Wurm", 6, 6), creature(cardID(31), 1, "Wall", 2, 4))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Ingenious Infiltrator" {
		t.Errorf("chose %q, want the cast", got)
	}
}
