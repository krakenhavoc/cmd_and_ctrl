package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// race_trade_test.go pins #7544: the race's defender trades a cheaper
// blocker, and an attrition exchange does not give the bot's commander
// away for one.

// raceTradeState is the bot's cards against def's, def on 22 life, with six
// lands of the bot's to cast a commander again.
func raceTradeState(cards ...protocol.CardView) (*state, *SeatEval) {
	const me, def = "me", "def"
	for i := range 6 {
		cards = append(cards, protocol.CardView{InstanceID: "land" + string(rune('0'+i)), Owner: me, Controller: me, TypeLine: "Basic Land — Mountain"})
	}
	view := &protocol.GameView{Seats: []protocol.PlayerView{{ID: me}, {ID: def}}}
	view.Battlefield.Cards = cards
	d := &SeatEval{ID: def, Life: 22}
	st := &state{w: DefaultWeights(), me: me, view: view, myEval: &SeatEval{ID: me, Life: 32}, opps: []*SeatEval{d}, bf: map[string]*protocol.CardView{}}
	for i := range cards {
		st.bf[cards[i].InstanceID] = &cards[i]
	}
	return st, d
}

func raceBody(id, seat string, power, toughness int, abilities ...string) protocol.CardView {
	return protocol.CardView{InstanceID: id, Owner: seat, Controller: seat, TypeLine: "Creature — Rogue",
		Power: power, Toughness: toughness, Abilities: abilities}
}

func raceCommander(c protocol.CardView) protocol.CardView {
	c.IsCommander, c.TypeLine, c.ManaCost = true, "Legendary Creature — Rogue", "{1}{R}"
	return c
}

func TestRaceDefenderTradesACheaperBlocker(t *testing.T) {
	menace := raceCommander(raceBody("mine", "me", 5, 5, "menace"))
	token := raceBody("b", "def", 2, 2)
	token.IsToken = true
	for _, tc := range []struct {
		name     string
		mine, b  protocol.CardView
		on       bool
		noSpares bool
		through  int
		mineDies bool
	}{
		{"a 1/1 deathtoucher for a 5/5", raceCommander(raceBody("mine", "me", 5, 5)), raceBody("b", "def", 1, 1, "deathtouch"), true, false, 0, true},
		{"switch off", raceCommander(raceBody("mine", "me", 5, 5)), raceBody("b", "def", 1, 1, "deathtouch"), false, false, 5, false},
		{"a 2/2 token for a 2/2 commander", raceCommander(raceBody("mine", "me", 2, 2)), token, true, false, 0, true},
		{"a Bear for a Bear is no cheaper", raceCommander(raceBody("mine", "me", 2, 2)), raceBody("b", "def", 2, 2), true, false, 2, false},
		{"a 5/2 for a 2/2", raceCommander(raceBody("mine", "me", 2, 2)), raceBody("b", "def", 5, 2), true, false, 2, false},
		{"one creature can't block menace", menace, raceBody("b", "def", 1, 1, "deathtouch"), true, false, 5, false},
		{"an ordinary attacker is traded too (#7544)", raceBody("mine", "me", 5, 5), raceBody("b", "def", 1, 1, "deathtouch"), true, false, 0, true},
		{"an ordinary attacker, RaceDefenderTradesSpares off", raceBody("mine", "me", 5, 5), raceBody("b", "def", 1, 1, "deathtouch"), true, true, 5, false},
		{"a chump kills nothing", raceCommander(raceBody("mine", "me", 5, 5)), raceBody("b", "def", 1, 1), true, false, 5, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st, def := raceTradeState(tc.mine, tc.b)
			cfg := DefaultConfig()
			cfg.RaceDefenderTrades = tc.on
			cfg.RaceDefenderTradesSpares = !tc.noSpares
			e := NewWithConfig(cfg).raceNumbers(st, def, []*protocol.CardView{cardIn(st, "mine")}, []*protocol.CardView{cardIn(st, "b")})
			if e.d.through != tc.through || e.mineDead["mine"] != tc.mineDies || e.d.deadDef["b"] != tc.mineDies {
				t.Errorf("through %d, mine dead %v, blocker dead %v; want %d, %v, %v",
					e.d.through, e.mineDead["mine"], e.d.deadDef["b"], tc.through, tc.mineDies, tc.mineDies)
			}
		})
	}
}

// The blocker spent is the cheapest that kills, and a creature that
// still has a block it lives through keeps it.
func TestRaceDefenderSpendsTheCheapestTrade(t *testing.T) {
	st, def := raceTradeState(raceCommander(raceBody("big", "me", 5, 5)), raceBody("small", "me", 1, 1),
		raceBody("dear", "def", 5, 3), raceBody("cheap", "def", 1, 1, "deathtouch"))
	d := New().blockToSurvive(st, def, []*protocol.CardView{cardIn(st, "small"), cardIn(st, "big")},
		[]*protocol.CardView{cardIn(st, "dear"), cardIn(st, "cheap")})
	if by := d.blockedBy["big"]; len(by) != 1 || by[0].InstanceID != "cheap" {
		t.Errorf("big blocked by %v; want the deathtoucher alone", by)
	}
	if d.deadDef["dear"] || !d.deadDef["cheap"] || d.through != 0 {
		t.Errorf("dead %v, through %d; want the deathtoucher dead and nothing through", d.deadDef, d.through)
	}
}

// TestAttritionPricesMyCommander: the exchange counts creatures, so a
// commander cast again was no loss whatever killed it.
func TestAttritionPricesMyCommander(t *testing.T) {
	olivia := raceCommander(raceBody("mine", "me", 5, 5))
	for _, tc := range []struct {
		name    string
		blocker protocol.CardView
		on      bool
		refused bool
	}{
		{"for a 1/1 deathtoucher", raceBody("b", "def", 1, 1, "deathtouch"), true, true},
		{"switch off", raceBody("b", "def", 1, 1, "deathtouch"), false, false},
		{"for a body worth its own and the tax", raceBody("b", "def", 9, 5), true, false},
		{"for a commander", raceCommander(raceBody("b", "def", 5, 5)), true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st, def := raceTradeState(olivia, tc.blocker)
			cfg := DefaultConfig()
			cfg.AttritionPricesCommander = tc.on
			p := NewWithConfig(cfg)
			c, b := cardIn(st, "mine"), cardIn(st, "b")
			e := raceEval{d: defence{through: 0, deadDef: map[string]bool{"b": true}, blockedMine: map[string]bool{"mine": true},
				blockedBy: map[string][]*protocol.CardView{"mine": {b}}}, mineDead: map[string]bool{"mine": true}}
			o := p.outcomeOf(st, def, e, true)
			if !o.mineBack[c.InstanceID] {
				t.Fatal("the commander is not cast again; the board no longer pins #7544")
			}
			if x := st.exchangeOf(def, e, o); x.mine != 0 {
				t.Fatalf("exchange counts %d of mine dead, want 0", x.mine)
			}
			if got := p.commanderForLess(st, def, e, o) != ""; got != tc.refused {
				t.Errorf("refused = %v, want %v", got, tc.refused)
			}
		})
	}
}

// A second trade in a line costs the tax of the first (CR 903.8).
func TestAttackerWorthCountsTheTax(t *testing.T) {
	st, _ := raceTradeState(raceCommander(raceBody("mine", "me", 2, 2)))
	first := st.attackerWorth(cardIn(st, "mine"))
	st.view.Seats[0].CommanderCasts = map[string]int{"mine": 2}
	if got := st.attackerWorth(cardIn(st, "mine")); got != first+2*st.w.CommanderTax {
		t.Errorf("worth %v after two casts, want %v", got, first+2*st.w.CommanderTax)
	}
}
