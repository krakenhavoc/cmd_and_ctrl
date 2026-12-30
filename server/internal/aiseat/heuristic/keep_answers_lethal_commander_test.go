package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keep_answers_lethal_commander_test.go covers
// Config.KeepAnswersForLethalCommander (#10322): while an opposing
// commander in the command zone would deal the bot lethal commander
// damage with its next hit, the last instant answer waits for it.

// lethalCommanderTable is keepTable's end step with seat 2's 4-power,
// flying, hasty commander (cast before) in its command zone, having dealt
// the bot `dealt` commander damage.
func lethalCommanderTable(t *testing.T, target protocol.CardView, dealt int) (aiseat.Input, string) {
	t.Helper()
	in, label := keepTable(t, target, 5)
	aur := creature(cardID(40), 2, "Aurelia", 4, 4, func(c *protocol.CardView) {
		c.IsCommander = true
		c.TypeLine = "Legendary Creature — Angel"
		c.Abilities = []string{"flying", "vigilance", "haste"}
	})
	s := &in.View.Seats[2]
	s.Command = protocol.ZoneView{Kind: "command", Owner: s.ID, Count: 1, Cards: []protocol.CardView{aur}}
	s.CommanderCasts = map[string]int{aur.InstanceID: 4}
	in.View.Seats[0].CommanderDamage = map[string]int{aur.InstanceID: dealt}
	return in, label
}

func lethalCommanderOff() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.KeepAnswersForLethalCommander = false
	return heuristic.NewWithConfig(c)
}

// Seed 18710409 (#10322): at 17 from a 4-power commander, the only
// answer isn't spent on a 6/6 flyer the knob off removes.
func TestTheLastAnswerWaitsForACommanderWhoseNextHitKills(t *testing.T) {
	big := creature(cardID(1), 1, "Dragon", 6, 6, func(c *protocol.CardView) { c.Abilities = []string{"flying"} })
	in, label := lethalCommanderTable(t, big, 17)
	if got := chose(t, in, decide(t, lethalCommanderOff(), in)); got != label {
		t.Fatalf("knob off chose %q, want %q: the test shows nothing", got, label)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Errorf("at 17 from a 4-power commander: chose %q (%q), want the answer kept", got, d.Reason)
	}
}

// At 10 the commander's next hit doesn't kill: the 6/6 goes as before.
func TestACommanderStillTwoHitsAwayHoldsNoAnswer(t *testing.T) {
	big := creature(cardID(1), 1, "Dragon", 6, 6, func(c *protocol.CardView) { c.Abilities = []string{"flying"} })
	in, label := lethalCommanderTable(t, big, 10)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != label {
		t.Errorf("at 10: chose %q, want %q", got, label)
	}
}

// A second instant answer is spare: one goes at the 6/6, one stays.
func TestASecondAnswerIsSpareBesideALethalCommander(t *testing.T) {
	big := creature(cardID(1), 1, "Dragon", 6, 6, func(c *protocol.CardView) { c.Abilities = []string{"flying"} })
	in, label := lethalCommanderTable(t, big, 17)
	second := myMortify(cardID(21))
	second.Name = "Hero's Downfall"
	h := &in.View.Seats[0].Hand
	h.Cards = append(h.Cards, second)
	h.Count = len(h.Cards)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != label {
		t.Errorf("two answers at 17: chose %q, want %q", got, label)
	}
}
