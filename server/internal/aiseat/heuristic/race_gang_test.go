package heuristic

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestRaceDefenderGangsTheBestAttacker is #7545's shape: Satya (3/5, the
// bot's commander) attacks beside a bigger body into a Tarmogoyf (4/5) and
// a 1/1 Human. The Tarmogoyf lives in front of either, and the matching
// puts it on the bigger one; with the Human beside it, it kills Satya.
func TestRaceDefenderGangsTheBestAttacker(t *testing.T) {
	satya := raceCommander(raceBody("satya", "me", 3, 5))
	bigger := raceBody("bigger", "me", 4, 6)
	bear := raceBody("bear", "me", 2, 2)
	goyf := raceBody("goyf", "def", 4, 5)
	wall := raceBody("goyf", "def", 0, 5)
	human := raceBody("human", "def", 1, 1)
	for _, tc := range []struct {
		name  string
		cards []protocol.CardView
		life  int
		on    bool
		dead  bool
	}{
		{"the gang is found", []protocol.CardView{satya, bigger, goyf, human}, 31, true, true},
		{"switch off", []protocol.CardView{satya, bigger, goyf, human}, 31, false, false},
		{"no join kills him", []protocol.CardView{satya, bigger, wall, human}, 31, true, false},
		{"the block that keeps it alive comes first", []protocol.CardView{satya, bigger, goyf, human}, 4, true, false},
		{"nothing else attacks", []protocol.CardView{satya, goyf, human}, 31, false, true},
		{"a dead Bear is not the kill to look for", []protocol.CardView{satya, bear, goyf, human}, 31, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st, def := raceTradeState(tc.cards...)
			def.Life = tc.life
			cfg := DefaultConfig()
			cfg.RaceDefenderTrades = false
			cfg.RaceFindsGangKill = tc.on
			var swing, blockers []*protocol.CardView
			for i := range tc.cards {
				if tc.cards[i].Controller == "me" {
					swing = append(swing, cardIn(st, tc.cards[i].InstanceID))
				} else {
					blockers = append(blockers, cardIn(st, tc.cards[i].InstanceID))
				}
			}
			e := NewWithConfig(cfg).raceNumbers(st, def, swing, blockers)
			if e.d.guessed {
				t.Fatal("the model only guessed; the board pins nothing")
			}
			if e.mineDead["satya"] != tc.dead {
				t.Errorf("Satya dead = %v (blocked by %v), want %v", e.mineDead["satya"], e.d.blockedBy["satya"], tc.dead)
			}
		})
	}
}

// TestATradingDefenderNeverHelpsARace: the defender may decline a trade or
// a gang, so on any board the race's numbers with the switches on are no
// better for the bot than with them off.
func TestATradingDefenderNeverHelpsARace(t *testing.T) {
	on := DefaultConfig()
	off := on
	off.RaceDefenderTrades, off.RaceFindsGangKill = false, false
	rng := rand.New(rand.NewPCG(7544, 7545))
	turned := 0
	for i := range 3000 {
		var cards []protocol.CardView
		for n := range 2 + rng.IntN(9) {
			seat := []string{"me", "def"}[rng.IntN(2)]
			c := raceBody(fmt.Sprint("c", n), seat, rng.IntN(7), 1+rng.IntN(6))
			for _, k := range []string{"flying", "deathtouch", "trample", "menace", "first strike"} {
				if rng.IntN(6) == 0 {
					c.Abilities = append(c.Abilities, k)
				}
			}
			c.IsToken = rng.IntN(3) == 0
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
		a := NewWithConfig(on).raceNumbers(st, def, swing, blockers)
		b := NewWithConfig(off).raceNumbers(st, def, swing, blockers)
		if a.d.turned {
			turned++
		}
		if a.now+a.next > b.now+b.next || a.crack < b.crack || a.sure() > b.sure() {
			t.Fatalf("board %d: now %d next %d crack %d sure %d with the switches on; now %d next %d crack %d sure %d off",
				i, a.now, a.next, a.crack, a.sure(), b.now, b.next, b.crack, b.sure())
		}
	}
	if turned < 100 {
		t.Errorf("only %d boards had a trade or a gang; the test pins too little", turned)
	}
}
