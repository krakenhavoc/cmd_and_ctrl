package heuristic

import (
	"context"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// race_trade_spare_test.go pins Config.RaceDefenderTradesSpares (#7544):
// the race's defender trades a cheaper spare blocker for an ordinary
// attacker, as decideBlock would, and may also decline to.

func spareTradesOff() Config {
	cfg := DefaultConfig()
	cfg.RaceDefenderTradesSpares = false
	return cfg
}

func TestRaceDefenderTradesASpareForAnOrdinaryAttacker(t *testing.T) {
	crew := raceBody("mine", "me", 3, 2)
	token := raceBody("b", "def", 2, 2)
	token.IsToken = true
	for _, tc := range []struct {
		name    string
		mine, b protocol.CardView
		third   bool // a third player is alive, and the defender on 40
		cfg     Config
		traded  bool
	}{
		{"a 2/2 token for a 3/2", crew, token, false, DefaultConfig(), true},
		{"switch off", crew, token, false, spareTradesOff(), false},
		{"a 1/1 deathtoucher for a 5/5", raceBody("mine", "me", 5, 5), raceBody("b", "def", 1, 1, "deathtouch"), false, DefaultConfig(), true},
		{"a Bear for a Bear is no cheaper", raceBody("mine", "me", 2, 2), raceBody("b", "def", 2, 2), false, DefaultConfig(), false},
		{"a 5/2 for a 2/2", raceBody("mine", "me", 2, 2), raceBody("b", "def", 5, 2), false, DefaultConfig(), false},
		{"one creature can't block menace", raceBody("mine", "me", 5, 5, "menace"), raceBody("b", "def", 1, 1, "deathtouch"), false, DefaultConfig(), false},
		{"a chump kills nothing", raceBody("mine", "me", 5, 5), raceBody("b", "def", 1, 1), false, DefaultConfig(), false},
		{"a card for a little more, with a third player to face", raceBody("mine", "me", 2, 2), raceBody("b", "def", 2, 1), true, DefaultConfig(), false},
		{"a token, with a third player to face", crew, token, true, DefaultConfig(), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st, def := raceTradeState(tc.mine, tc.b)
			if tc.third {
				def.Life = 40
				st.opps = append(st.opps, &SeatEval{ID: "third", Life: 40})
			}
			e := NewWithConfig(tc.cfg).raceNumbers(st, def, []*protocol.CardView{cardIn(st, "mine")}, []*protocol.CardView{cardIn(st, "b")})
			if e.mineDead["mine"] != tc.traded || e.d.deadDef["b"] != tc.traded {
				t.Errorf("mine dead %v, blocker dead %v; want %v", e.mineDead["mine"], e.d.deadDef["b"], tc.traded)
			}
		})
	}
}

// TestASpareTradeNeverHelpsARace: the defender may decline the trade, so on
// any board the race's numbers with the switch on are no better for the bot
// than with it off.
func TestASpareTradeNeverHelpsARace(t *testing.T) {
	rng := rand.New(rand.NewPCG(7544, 1224))
	traded := 0
	for i := range 3000 {
		var cards []protocol.CardView
		for n := range 2 + rng.IntN(9) {
			c := raceBody(fmt.Sprint("c", n), []string{"me", "def"}[rng.IntN(2)], rng.IntN(7), 1+rng.IntN(6))
			for _, k := range []string{"flying", "deathtouch", "trample", "menace", "first strike"} {
				if rng.IntN(6) == 0 {
					c.Abilities = append(c.Abilities, k)
				}
			}
			c.IsToken = rng.IntN(3) == 0
			if n == 0 {
				c = raceCommander(c)
			}
			cards = append(cards, c)
		}
		st, def := raceTradeState(cards...)
		def.Life = 1 + rng.IntN(25)
		var swing, blockers []*protocol.CardView
		for j := range cards {
			c := cardIn(st, cards[j].InstanceID)
			switch {
			case c.Controller == "def":
				blockers = append(blockers, c)
			case rng.IntN(3) > 0:
				swing = append(swing, c)
			}
		}
		a := New().raceNumbers(st, def, swing, blockers)
		b := NewWithConfig(spareTradesOff()).raceNumbers(st, def, swing, blockers)
		if a.d.sparesTraded {
			traded++
		}
		if a.now+a.next > b.now+b.next || a.crack < b.crack || a.sure() > b.sure() {
			t.Fatalf("board %d: now %d next %d crack %d sure %d with the switch on; now %d next %d crack %d sure %d off",
				i, a.now, a.next, a.crack, a.sure(), b.now, b.next, b.crack, b.sure())
		}
	}
	if traded < 100 {
		t.Errorf("only %d boards had a spare trade; the test pins too little", traded)
	}
}

// TestCaptivatingCrewStaysOutOfSixBlockers is judged-ba78ca9d-1686-s1's
// board: Captivating Crew (3/2) and Veyran (3/3) on an attrition line of "0
// of mine for 0 of theirs and 12 sure now" at a seat with six creatures
// that can block, a 2/2 token among them. The judge rejects the Crew's attack. What the judge
// wants, the borrowed Horror alone, is not this switch's, so the position
// stays a known miss.
func TestCaptivatingCrewStaysOutOfSixBlockers(t *testing.T) {
	in := loadStrengthInput(t, "judged-ba78ca9d-1686-s1")
	const crew = "Attack heuristic3 with Captivating Crew"
	for _, tc := range []struct {
		name string
		cfg  Config
		want bool
	}{{"on", DefaultConfig(), false}, {"off", spareTradesOff(), true}} {
		d, err := NewWithConfig(tc.cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		if got := in.Moves[d.Index].Label; (got == crew) != tc.want {
			t.Errorf("switch %s: chose %q (%s)", tc.name, got, d.Reason)
		}
	}
}
