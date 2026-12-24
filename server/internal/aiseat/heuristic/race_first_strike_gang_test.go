package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestRaceDefenderSeesAFirstStrikeGang is bot62's seed 6262400, turn 21,
// cut down: Annoyed Altisaur (6/5, trample) and a 14/14 attack a seat
// holding Knight of the White Orchid (2/2) and Thalia, Heretic Cathar
// (3/2), both first strikers. Each dies to the Altisaur alone; together
// their 5 first-strike damage kill it before it deals any.
func TestRaceDefenderSeesAFirstStrikeGang(t *testing.T) {
	altisaur := raceBody("altisaur", "me", 6, 5)
	altisaur.Abilities = []string{"trample"}
	polukranos := raceBody("polukranos", "me", 14, 14)
	knight := raceBody("knight", "def", 2, 2)
	knight.Abilities = []string{"first strike"}
	thalia := raceBody("thalia", "def", 3, 2)
	thalia.Abilities = []string{"first strike"}
	bear := raceBody("bear", "def", 2, 2)
	tough := raceBody("altisaur", "me", 6, 6)
	tough.Abilities = []string{"trample"}
	striker := raceBody("altisaur", "me", 6, 5)
	striker.Abilities = []string{"trample", "first strike"}
	for _, tc := range []struct {
		name  string
		cards []protocol.CardView
		on    bool
		dead  bool
	}{
		{"the first strikers' gang is found", []protocol.CardView{altisaur, polukranos, knight, thalia}, true, true},
		{"switch off", []protocol.CardView{altisaur, polukranos, knight, thalia}, false, false},
		{"5 first-strike damage don't kill a 6/6", []protocol.CardView{tough, polukranos, knight, thalia}, true, false},
		{"an attacker with first strike deals its damage too", []protocol.CardView{striker, polukranos, knight, thalia}, true, false},
		{"one first striker and a Bear die to it", []protocol.CardView{altisaur, polukranos, knight, bear}, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st, def := raceTradeState(tc.cards...)
			def.Life = 29
			cfg := DefaultConfig()
			cfg.RaceDefenderTrades = false
			cfg.RaceFirstStrikeGang = tc.on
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
			if e.mineDead["altisaur"] != tc.dead {
				t.Errorf("Altisaur dead = %v (blocked by %v), want %v", e.mineDead["altisaur"], e.d.blockedBy["altisaur"], tc.dead)
			}
			if tc.dead {
				for _, b := range e.d.blockedBy["altisaur"] {
					if e.d.deadDef[b.InstanceID] {
						t.Errorf("%s counted dead; the first strikers kill the Altisaur before it deals damage", b.Name)
					}
				}
			}
		})
	}
}
