package testsbr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #6696: "your opponents can't cast spells during your turn" is marked on
// its row, and a narrower or conditional lock is not.
func TestLocksOpponentsOnYourTurnRowsAreReadOffTheRestriction(t *testing.T) {
	cases := []struct {
		name, oracle string
		want         bool
	}{
		{"Dragonlord Dromoka", "82cdd612-3322-4372-810f-1ff106ea8e6a", true},
		{"Grand Abolisher", "c749f23c-40c0-4159-b84c-a70cbb062c14", true},
		{"Voice of Victory", "b12cbda1-ac09-49eb-96b3-a4df27bc37ea", true},
		{"Myrel, Shield of Argive", "503094aa-6f8f-42c1-ad5a-9305934e5f0c", true},
		{"Kutzil, Malamet Exemplar", "3233af43-7826-4895-b67e-03c6102c2cd5", true},
		{"Tidal Barracuda", "edfc0a46-414e-467d-9f27-e42d08ec127a", true},
		// Only while attached, and only during combat.
		{"Conqueror's Flail", "9aace0d3-89e6-4254-b96f-ee3a878f2f91", false},
		{"Marisi, Breaker of the Coil", "17475cf0-661d-4361-827b-1e4d638089f1", false},
	}
	for _, c := range cases {
		got, rows := false, game.AbilityRowsOf(game.Card{OracleID: c.oracle})
		for _, r := range rows {
			got = got || (r.Kind == game.AbilityRowStatic && r.LocksOpponentsOnYourTurn)
		}
		if len(rows) == 0 || got != c.want {
			t.Errorf("%s: locks_opponents_on_your_turn row = %v of %d rows, want %v", c.name, got, len(rows), c.want)
		}
	}
}
