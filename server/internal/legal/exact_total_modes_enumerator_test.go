package legal_test

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// exact_total_modes_enumerator_test.go — S9-12: the move list for Pick
// Your Poison ("Choose any number of modes that total exactly 4") offers
// only selections whose bracketed weights add up to exactly 4, and every
// one it offers is a cast the engine accepts (#544).

const oraclePickYourPoisonPlaytest = "191634b4-42e5-499f-a1a8-1d0407626be8"

func TestPickYourPoisonIsOfferedOnlyAtExactlyItsTotal(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	clearHand(active)
	spell := handCard(active, game.Card{
		Name: "Pick Your Poison", TypeLine: "Sorcery",
		OracleID: oraclePickYourPoisonPlaytest, ManaCost: "{3}{B}{G}",
	})
	lands(g, active, "Swamp", "Swamp", 3)
	lands(g, active, "Forest", "Forest", 3)
	advanceTo(t, g, game.StepPrecombatMain)

	moves := legal.EnumerateFor(g, active.ID)
	combos := explosiveDerailmentModes(castMovesFor(moves, spell), spell)
	weights := map[rune]int{'0': 1, '1': 2, '2': 4}
	for key := range combos {
		n := 0
		for _, r := range strings.ReplaceAll(key, ",", "") {
			n += weights[r]
		}
		if n != 4 {
			t.Errorf("offered modes %q, which total %d, not 4", key, n)
		}
	}
	if !combos["2"] || !combos["1,1"] {
		t.Errorf("[4] alone and [2] twice total 4 and should be offered; combos: %v", combos)
	}
	dispatchAll(t, g, active.ID, castMovesFor(moves, spell))
}

// S9-12: Main Event Horizon's named-choice additional cost ("choose A
// through M or N through Z") is offered as both branches, each a cast the
// engine accepts.
func TestMainEventHorizonIsOfferedWithEachNamedRange(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	clearHand(active)
	spell := handCard(active, game.Card{
		Name: "Main Event Horizon", TypeLine: "Sorcery",
		OracleID: "9af1c8b1-c60b-4110-b8ba-ee7e4c7d22d1", ManaCost: "{3}{W}{W}",
	})
	lands(g, active, "Plains", "Plains", 5)
	advanceTo(t, g, game.StepPrecombatMain)

	moves := castMovesFor(legal.EnumerateFor(g, active.ID), spell)
	branches := map[string]bool{}
	for _, m := range moves {
		var p struct {
			CostBranch *int `json:"cost_branch"`
		}
		if err := json.Unmarshal(m.Params, &p); err == nil && p.CostBranch != nil {
			branches[strconv.Itoa(*p.CostBranch)] = true
		}
	}
	if !branches["0"] || !branches["1"] {
		t.Errorf("both ranges should be offered; got %v", branches)
	}
	dispatchAll(t, g, active.ID, moves)
}
