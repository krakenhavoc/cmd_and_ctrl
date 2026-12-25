package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keep_sorcery_test.go is #8227's Config.KeepSorceryAnswers, cut down
// from bot120's seed 12012003 R2: Feed the Swarm at a 1/1 Walking
// Ballista beside a two-drop the bot could cast instead.

func noKeepSorceries() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.KeepSorceryAnswers = false
	return heuristic.NewWithConfig(c)
}

// mySwarm is the bot's Feed the Swarm-like sorcery: it declares only that
// it removes its pick.
func mySwarm(id string) protocol.CardView {
	c := spell(id, 0, "Feed the Swarm", "{1}{B}")
	c.TypeLine = "Sorcery"
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	return c
}

// sorceryKeepTable is the bot's own postcombat main phase (no attack
// ahead to open) with the sorcery and extra in hand, seat 1's target, and
// opponentCards cards in each opponent's hand.
func sorceryKeepTable(t *testing.T, target protocol.CardView, opponentCards int, extra ...protocol.CardView) (aiseat.Input, string) {
	t.Helper()
	mine := cardID(20)
	hand := append([]protocol.CardView{mySwarm(mine)}, extra...)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1, withHandCount(opponentCards)), newSeat(2, withHandCount(opponentCards))},
		withBattlefield(append([]protocol.CardView{target}, manaLands(2, 0, 100)...)...),
		withTurn(3, 0, "postcombat_main"),
	)
	label := "Feed the Swarm at the " + target.Name
	return input(0, v, passMove(0), castMove(t, 0, mine, label, cardTarget(target.InstanceID))), label
}

func TestASorceryAnswerIsKeptForARealThreat(t *testing.T) {
	ballista := creature(cardID(1), 1, "Walking Ballista", 1, 1)
	big := creature(cardID(1), 1, "Dragon", 6, 6, func(c *protocol.CardView) { c.Abilities = []string{"flying"} })
	for _, tc := range []struct {
		name   string
		target protocol.CardView
		cards  int
		extra  []protocol.CardView
		keep   bool
	}{
		{"a 1/1", ballista, 5, nil, true},
		{"a 6/6 flyer", big, 5, nil, false},
		{"a 1/1, no card left to come", ballista, 0, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, label := sorceryKeepTable(t, tc.target, tc.cards, tc.extra...)
			if got := chose(t, in, decide(t, noKeepSorceries(), in)); got != label {
				t.Fatalf("with KeepSorceryAnswers off the heuristic chose %q, want %q: the test shows nothing", got, label)
			}
			d := decide(t, heuristic.New(), in)
			got := chose(t, in, d)
			if tc.keep && got != "Pass priority" {
				t.Errorf("chose %q (%q), want the sorcery kept", got, d.Reason)
			}
			if !tc.keep && got != label {
				t.Errorf("chose %q (%q), want %q", got, d.Reason, label)
			}
		})
	}
	if heuristic.BaselineConfig().KeepSorceryAnswers {
		t.Fatal("baseline must cast sorcery answers as before")
	}
}

// Kept, the sorcery leaves the mana to the two-drop beside it.
func TestAKeptSorceryLetsTheBotDevelop(t *testing.T) {
	ballista := creature(cardID(1), 1, "Walking Ballista", 1, 1)
	mine, bear := cardID(20), cardID(22)
	twoDrop := creature(bear, 0, "Charismatic Conqueror", 2, 2)
	twoDrop.ManaCost = "{1}{W}"
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(mySwarm(mine), twoDrop)), newSeat(1, withHandCount(6)), newSeat(2, withHandCount(6))},
		withBattlefield(append([]protocol.CardView{ballista}, manaLands(2, 0, 100)...)...),
		withTurn(2, 0, "postcombat_main"),
	)
	in := input(0, v, passMove(0),
		castMove(t, 0, mine, "Feed the Swarm at the Walking Ballista", cardTarget(ballista.InstanceID)),
		castMove(t, 0, bear, "Cast Charismatic Conqueror"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Charismatic Conqueror" {
		t.Errorf("chose %q, want the two-drop with the sorcery kept", got)
	}
	if got := chose(t, in, decide(t, noKeepSorceries(), in)); got != "Feed the Swarm at the Walking Ballista" {
		t.Errorf("with KeepSorceryAnswers off the heuristic chose %q; the test no longer shows #8227", got)
	}
}
