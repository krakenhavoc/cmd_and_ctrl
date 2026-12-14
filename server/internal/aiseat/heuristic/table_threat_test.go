package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// table_threat_test.go pins the shared threat model (table_threat.go,
// #3615): who leads a four-player table, by how much, and whether the
// bot is the archenemy.

func assess(v protocol.GameView, me int) *heuristic.TableThreat {
	evals := heuristic.DefaultWeights().Evaluate(v)
	return heuristic.DefaultTableWeights().AssessTable(&v, evals, seatID(me).String())
}

// TestTableThreatRanksTheBoardNotTheMissingLife: seat 1 is on 8 with
// nothing on the battlefield, seat 2 on 40 with a 4/4 flier. Weights.Threat
// ranks the seat at 8 first, as a place to point damage; the threat
// model ranks the flier's controller first, because that is the seat
// that wins if nobody stops it.
func TestTableThreatRanksTheBoardNotTheMissingLife(t *testing.T) {
	v := newView(
		[]protocol.PlayerView{newSeat(0), newSeat(1, withLife(8), withHandCount(3)), newSeat(2, withHandCount(3)), newSeat(3, withHandCount(3))},
		withBattlefield(
			creature(cardID(20), 2, "Drake", 4, 4, keywords("flying")),
			creature(cardID(30), 3, "Bear", 2, 2),
		),
	)
	tt := assess(v, 0)
	if l := tt.Leader(); l == nil || l.Seat != 2 {
		t.Fatalf("leader = %+v, want seat 2", l)
	}
	if got := [3]int{tt.Ranked[0].Seat, tt.Ranked[1].Seat, tt.Ranked[2].Seat}; got != [3]int{2, 3, 1} {
		t.Fatalf("ranked %v, want [2 3 1]", got)
	}
	s2 := tt.Of(seatID(2).String())
	if s2.Power != 4 || s2.EvasivePower != 4 || s2.Clock != 2 {
		t.Errorf("seat 2: power %d evasive %d clock %d, want 4, 4, 2 (seat 1 on 8)", s2.Power, s2.EvasivePower, s2.Clock)
	}
	w := heuristic.DefaultWeights()
	ev := w.Evaluate(v)
	if w.Threat(ev[seatID(1).String()]) <= w.Threat(ev[seatID(3).String()]) {
		t.Errorf("Weights.Threat no longer puts the seat on 8 above the Bear; this test's contrast is stale")
	}
}

// TestTableThreatCountsCommanderDamage: seat 1's commander has dealt 18
// to seat 2. That is most of a kill, and it makes seat 1 the leader over
// seat 3, whose board is otherwise the same.
func TestTableThreatCountsCommanderDamage(t *testing.T) {
	cmd := creature(cardID(10), 1, "Voltron", 3, 3, commander())
	victim := newSeat(2)
	victim.CommanderDamage = map[string]int{cardID(10): 18}
	v := newView(
		[]protocol.PlayerView{newSeat(0), newSeat(1), victim, newSeat(3)},
		withBattlefield(cmd, creature(cardID(30), 3, "Bear", 3, 3)),
	)
	tt := assess(v, 0)
	s1 := tt.Of(seatID(1).String())
	if s1.CommanderDamage != 18 {
		t.Fatalf("seat 1 commander damage %d, want 18", s1.CommanderDamage)
	}
	if l := tt.Leader(); l.Seat != 1 {
		t.Fatalf("leader seat %d, want seat 1", l.Seat)
	}
}

// TestTableThreatCommanderInTheCommandZone: damage dealt by a commander
// that has since gone back to the command zone still counts for its
// owner.
func TestTableThreatCommanderInTheCommandZone(t *testing.T) {
	owner := newSeat(3)
	owner.Command.Cards = []protocol.CardView{{InstanceID: cardID(40), Name: "Voltron", Owner: seatID(3).String(), IsCommander: true}}
	owner.Command.Count = 1
	victim := newSeat(1)
	victim.CommanderDamage = map[string]int{cardID(40): 9}
	tt := assess(newView([]protocol.PlayerView{newSeat(0), victim, newSeat(2), owner}), 0)
	if got := tt.Of(seatID(3).String()).CommanderDamage; got != 9 {
		t.Fatalf("seat 3 commander damage %d, want 9", got)
	}
}

// TestTableThreatArchenemy: with a board far ahead of every opponent's,
// the bot is the archenemy; level with them, it is not.
func TestTableThreatArchenemy(t *testing.T) {
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	ahead := assess(newView(seats, withBattlefield(
		creature(cardID(10), 0, "Dragon", 6, 6, keywords("flying")),
		creature(cardID(11), 0, "Dragon", 6, 6, keywords("flying")),
		creature(cardID(20), 1, "Bear", 2, 2),
	)), 0)
	if !ahead.Archenemy() {
		t.Fatalf("two Dragons against a Bear: margin %.2f, want the archenemy", ahead.Margin(seatID(0).String()))
	}
	if ahead.Share(seatID(0).String()) <= 0.5 {
		t.Errorf("share %.2f, want more than half the table", ahead.Share(seatID(0).String()))
	}
	level := assess(newView(seats, withBattlefield(
		creature(cardID(10), 0, "Bear", 2, 2),
		creature(cardID(20), 1, "Bear", 2, 2),
	)), 0)
	if level.Archenemy() {
		t.Fatalf("a Bear each: margin %.2f, not the archenemy", level.Margin(seatID(0).String()))
	}
	if m := level.Margin(seatID(0).String()); m != 0 {
		t.Errorf("level margin %.2f, want 0", m)
	}
}

// TestTableThreatSkipsEliminatedSeats: an eliminated seat has no read,
// is never the leader, and a two-player endgame still ranks the one
// opponent left.
func TestTableThreatSkipsEliminatedSeats(t *testing.T) {
	v := newView(
		[]protocol.PlayerView{newSeat(0), newSeat(1, withEliminated()), newSeat(2, withEliminated()), newSeat(3)},
		withBattlefield(creature(cardID(10), 1, "Dragon", 6, 6)),
	)
	tt := assess(v, 0)
	if tt.Of(seatID(1).String()) != nil {
		t.Fatal("eliminated seat 1 has a read")
	}
	if len(tt.Ranked) != 1 || tt.Leader().Seat != 3 {
		t.Fatalf("ranked %d seats, leader %+v; want only seat 3", len(tt.Ranked), tt.Leader())
	}
	if tt.Score(seatID(2).String()) != 0 || tt.Share(seatID(2).String()) != 0 {
		t.Error("an eliminated seat scores")
	}
}

// TestTableThreatTiesBreakBySeat: four empty seats rank in seat order,
// share the table evenly, and nobody is the archenemy.
func TestTableThreatTiesBreakBySeat(t *testing.T) {
	tt := assess(newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}), 2)
	var got []int
	for _, s := range tt.Ranked {
		got = append(got, s.Seat)
	}
	if len(got) != 3 || got[0] != 0 || got[1] != 1 || got[2] != 3 {
		t.Fatalf("ranked %v, want [0 1 3]", got)
	}
	if s := tt.Share(seatID(2).String()); s != 0.25 {
		t.Errorf("share %.3f, want 0.25", s)
	}
	if tt.Archenemy() {
		t.Error("an empty table has an archenemy")
	}
	var nilTable *heuristic.TableThreat
	if nilTable.Leader() != nil || nilTable.Of("x") != nil || nilTable.Archenemy() {
		t.Error("a nil model answers")
	}
}

// TestThreatWeightedAttacksPressureTheLeader: the bot's Bear can hit
// seat 1, on 30 with nothing on the battlefield, for free, or seat 2,
// whose two Dragons are tapped from attacking, also for free. Both are
// "undefended" at the flat price, and seat 1, first in seat order, was
// taken. Weighted by the threat model, the damage at the seat with the
// Dragons is worth more, and the Bear goes there.
func TestThreatWeightedAttacksPressureTheLeader(t *testing.T) {
	v := newView(
		[]protocol.PlayerView{newSeat(0), newSeat(1, withLife(30)), newSeat(2, withLife(30)), newSeat(3, withLife(30))},
		withBattlefield(
			creature(cardID(10), 0, "Bear", 2, 2),
			creature(cardID(20), 2, "Dragon", 5, 5, keywords("flying"), tapped()),
			creature(cardID(21), 2, "Dragon", 5, 5, keywords("flying"), tapped()),
			creature(cardID(30), 3, "Wall", 0, 6),
		),
		withTurn(20, 0, "declare_attackers"),
	)
	in := input(0, v, passMove(0),
		attackMove(t, 0, cardID(10), 1), attackMove(t, 0, cardID(10), 2), attackMove(t, 0, cardID(10), 3),
	)
	pick := func(on bool) string {
		cfg := heuristic.DefaultConfig()
		cfg.ThreatWeightedAttacks = on
		cfg.FocusBonus = 0
		return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
	}
	if got := pick(false); got != "Attack Seat1 with "+cardID(10) {
		t.Fatalf("knob off: chose %q; want seat 1, the first free damage", got)
	}
	if got := pick(true); got != "Attack Seat2 with "+cardID(10) {
		t.Fatalf("knob on: chose %q; want seat 2, the leader", got)
	}
}

// TestTableThreatNoArchenemyInADuel: two Dragons against one opponent's
// Bear is far ahead, but with one opponent left there is no table to
// gang up on the bot, so it is not the archenemy.
func TestTableThreatNoArchenemyInADuel(t *testing.T) {
	duel := assess(newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2, withEliminated()), newSeat(3, withEliminated())}, withBattlefield(
		creature(cardID(10), 0, "Dragon", 6, 6, keywords("flying")),
		creature(cardID(11), 0, "Dragon", 6, 6, keywords("flying")),
		creature(cardID(20), 1, "Bear", 2, 2),
	)), 0)
	if duel.Margin(seatID(0).String()) < 8 {
		t.Fatalf("margin %.2f; the fixture should be far ahead", duel.Margin(seatID(0).String()))
	}
	if duel.Archenemy() {
		t.Fatal("archenemy in a duel")
	}
}
