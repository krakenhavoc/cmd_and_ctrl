package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// answer_threat_internal_test.go is Config.AnswersByThreat (#9287): a
// counterspell boosts the seat that is winning, as removal does, not the
// seat that is closest to dying.

// answerTable is a three-seat table, the bot at seat A with a 3/3: seat B
// on 6 life behind seven 0/7 walls, seat C on 40 with two 4/2 fliers, three
// cards in each hand. Weights.Threat's leader is B, for its board and the
// life it has lost; the table threat model's is C, for the power it
// swings with and its life. A 4/4 creature spell cast by caster is on the
// stack.
func answerTable(t *testing.T, cfg Config, caster string) *state {
	t.Helper()
	a, b, c := seatA.String(), seatB.String(), seatC.String()
	v := protocol.GameView{Turn: protocol.TurnView{Seq: 9, Number: 9, Step: "precombat_main", ActiveSeat: 2}}
	for i, s := range []struct {
		id         string
		life, hand int
	}{{a, 30, 3}, {b, 6, 3}, {c, 40, 3}} {
		v.Seats = append(v.Seats, protocol.PlayerView{ID: s.id, Seat: i, Life: s.life, Hand: protocol.ZoneView{Kind: "hand", Count: s.hand}})
	}
	body := func(id, ctl string, p, tough int, kw ...string) protocol.CardView {
		return protocol.CardView{InstanceID: id, Name: id, Owner: ctl, Controller: ctl,
			TypeLine: "Creature — Beast", Power: p, Toughness: tough, Abilities: kw, ManaCost: "{3}{G}"}
	}
	cards := []protocol.CardView{body("mine", a, 3, 3)}
	for _, id := range []string{"wall1", "wall2", "wall3", "wall4", "wall5", "wall6", "wall7"} {
		cards = append(cards, body(id, b, 0, 7, "defender"))
	}
	for _, id := range []string{"drake1", "drake2"} {
		cards = append(cards, body(id, c, 4, 2, "flying"))
	}
	v.Battlefield = protocol.ZoneView{Kind: "battlefield", Cards: cards}
	spell := body("spell", caster, 4, 4)
	v.Stack = protocol.ZoneView{Kind: "stack", Cards: []protocol.CardView{spell}}
	v.StackItems = []protocol.StackItemView{{ID: "item", Kind: "spell", SourceCardID: "spell", Controller: caster}}
	st := NewWithConfig(cfg).newState(aiseat.Input{View: v, Seat: seatA})
	if st.leader != b {
		t.Fatalf("Weights.Threat's leader is %s, want seat B on 6 life", st.leader)
	}
	if l := st.table().Leader(); l == nil || l.ID != c {
		t.Fatalf("the table threat model's leader is not seat C")
	}
	return st
}

func answerOff() Config {
	c := DefaultConfig()
	c.AnswersByThreat = false
	return c
}

func counterPrice(t *testing.T, cfg Config, caster string) float64 {
	t.Helper()
	st := answerTable(t, cfg, caster)
	v, _, ok := st.counterThreatOf(cfg, st.stack["spell"])
	if !ok {
		t.Fatalf("no counter price for the 4/4")
	}
	return v
}

// The same 4/4 creature spell is worth more to counter from the seat that
// is winning than from the seat on 6 with a Bear. With the switch off it
// was the other way round.
func TestACounterIsWorthMoreAtTheTableLeadersSpell(t *testing.T) {
	b, c := seatB.String(), seatC.String()
	off := answerOff()
	if fromB, fromC := counterPrice(t, off, b), counterPrice(t, off, c); fromB <= fromC {
		t.Fatalf("switch off: the 4/4 from B %.2f is not above the 4/4 from C %.2f; the test shows nothing", fromB, fromC)
	}
	on := DefaultConfig()
	fromB, fromC := counterPrice(t, on, b), counterPrice(t, on, c)
	if fromC <= fromB {
		t.Errorf("a counter at the leader's 4/4 priced %.2f, not above the same 4/4 from the seat on 6 (%.2f)", fromC, fromB)
	}
	st := answerTable(t, on, c)
	if want := st.removalSeatBoost(on, c) * counterPrice(t, on, b); fromC < want-1e-9 || fromC > want+1e-9 {
		t.Errorf("the leader's 4/4 priced %.2f, want the removal boost on the body, %.2f", fromC, want)
	}
}
