package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #8706: the two attack self-mills #8654 could not declare. Blight
// Titan's one "enters or attacks" row declares its mill as an attack's
// and shows OwnEntry, so the bot's cast reads it too
// (heuristic/enters_self_mill.go); The Sabertooth Wizard's mill of its
// power is SelfMillsCounted source_power (heuristic/attack_self_mill.go).
func TestCountedAndEntersOrAttacksSelfMillsAreDeclared(t *testing.T) {
	cases := []struct {
		name, oracle string
		mills        int
		counted      game.MillCount
		ownEntry     bool
	}{
		{"Blight Titan", "f2c75577-c9be-48f3-8398-3020c79bd34e", 2, "", true},
		{"The Sabertooth Wizard", "374e71f6-a667-4a07-98c4-e1d4598acffd", 0, game.MillCountSourcePower, false},
	}
	for _, c := range cases {
		found := false
		for _, r := range game.AbilityRowsOf(game.Card{OracleID: c.oracle}) {
			if r.Kind != game.AbilityRowTriggered || r.Purpose.Fires != game.FiresSelfAttacks {
				continue
			}
			found = true
			if r.Purpose.SelfMills != c.mills || r.Purpose.SelfMillsCounted != c.counted || r.OwnEntry != c.ownEntry || r.Enters {
				t.Errorf("%s: row SelfMills %d, SelfMillsCounted %q, OwnEntry %v, Enters %v; want %d, %q, %v, false",
					c.name, r.Purpose.SelfMills, r.Purpose.SelfMillsCounted, r.OwnEntry, r.Enters, c.mills, c.counted, c.ownEntry)
			}
		}
		if !found {
			t.Errorf("%s: no self_attacks row", c.name)
		}
	}
}
