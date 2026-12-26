package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestALifelinkAttackerIsReadAtTheLifeItGains pins #8478's
// judged-c2fb9c43-1406-s1: at 13 life Archangel of Thune attacks a seat
// with no flier or reach, because her hit gains 4 life before the
// crack-back. The guards take the gain away one way each, and the bot
// keeps her home again.
func TestALifelinkAttackerIsReadAtTheLifeItGains(t *testing.T) {
	const position = "judged-c2fb9c43-1406-s1"
	const pass = "Pass priority"
	sends := func(label string) bool {
		return label == "Attack heuristic0 with Archangel of Thune" || label == "Attack heuristic3 with Archangel of Thune"
	}
	in := loadStrengthPosition(t, position)
	if got := choseWith(t, in, nil); !sends(got) {
		t.Errorf("chose %q, want Archangel of Thune at an open seat", got)
	}
	if got := choseWith(t, in, func(c *Config) { c.KeepCountsLifelink = false }); got != pass {
		t.Errorf("switch off: chose %q, want %q", got, pass)
	}

	in = loadStrengthPosition(t, position)
	for i := range in.View.Seats {
		if in.View.Seats[i].ID == in.Seat.String() {
			in.View.Seats[i].CantGainLife = true
		}
	}
	if got := choseWith(t, in, nil); got != pass {
		t.Errorf("the bot can't gain life: chose %q, want %q", got, pass)
	}

	// A first striker that could block her and kills her first: no damage
	// from her, so no life.
	in = loadStrengthPosition(t, position)
	editCards(t, in, "Ancient Greenwarden", func(c *protocol.CardView) {
		c.Abilities = append(c.Abilities, "first strike")
	})
	if got := choseWith(t, in, nil); strings.HasPrefix(got, "Attack") && strings.Contains(got, "Archangel") {
		t.Errorf("a first-strike reach blocker kills her first: chose %q", got)
	}
}
