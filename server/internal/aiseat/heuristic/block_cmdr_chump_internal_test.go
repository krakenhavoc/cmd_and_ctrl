package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestOwnCommanderChumpForCommanderDamageWaits pins #8542's
// judged-6d39e7ab-765-s0 (seed 9610104, round 5): at 27 life with 9 of 21
// from Bello, Bard of the Brambles, a 9/9 Bello without trample attacks and
// Aurelia, the Law Above is the only blocker. The hit leaves 3 on the track
// and none of it is lethal now, so the bot takes it and keeps Aurelia. With
// the switch off it chumps, as on develop.
//
// The guards keep today's chump: a blocker that isn't the bot's commander,
// and a hit that finishes the track this combat.
func TestOwnCommanderChumpForCommanderDamageWaits(t *testing.T) {
	const position = "judged-6d39e7ab-765-s0"
	const chump = "Block Bello, Bard of the Brambles with Aurelia, the Law Above"
	const take = "No blocks"

	in := loadStrengthPosition(t, position)
	if got := choseWith(t, in, nil); got != take {
		t.Errorf("chose %q, want %q", got, take)
	}
	if got := choseWith(t, in, func(c *Config) { c.CommanderChumpWaits = false }); got != chump {
		t.Errorf("switch off: chose %q, want %q", got, chump)
	}

	// Aurelia not a commander: an ordinary chump keeps the price.
	in = loadStrengthPosition(t, position)
	editCards(t, in, "Aurelia, the Law Above", func(c *protocol.CardView) { c.IsCommander = false })
	if got := choseWith(t, in, nil); got != chump {
		t.Errorf("Aurelia not a commander: chose %q, want %q", got, chump)
	}

	in = loadStrengthPosition(t, position)
	var bello string
	for _, c := range in.View.Battlefield.Cards {
		if c.Name == "Bello, Bard of the Brambles" {
			bello = c.InstanceID
		}
	}
	for i := range in.View.Seats {
		if in.View.Seats[i].ID == in.Seat.String() {
			in.View.Seats[i].CommanderDamage = map[string]int{bello: 13}
		}
	}
	if got := choseWith(t, in, nil); got != chump {
		t.Errorf("13 of 21 already, the 9 is lethal on the track: chose %q, want %q", got, chump)
	}
}
