package heuristic

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// rock_funds_activation_test.go — #7622: a rock whose mana pays for the
// activation after it goes first, on judged-dd718204-901-s2's board (Sol
// Ring and a Mountain untapped, Arcane Signet in hand, Ransom Note's
// {2} on offer).

func rockFundsPick(t *testing.T, in aiseat.Input, on bool) string {
	t.Helper()
	cfg := DefaultConfig()
	cfg.RockFundsActivation = on
	// #9698: these boards pin the order of a rock and an activation worth
	// paying for. Since PriceChosenGoadMode, Ransom Note's goad at
	// Titania is priced as a goad, worth less than the Note, so the
	// activation is left as it was priced when the window was captured.
	cfg.PriceChosenGoadMode = false
	d, err := NewWithConfig(cfg).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return in.Moves[d.Index].Label
}

func TestRockBeforeTheActivationItFunds(t *testing.T) {
	in := loadStrengthPosition(t, "judged-dd718204-901-s2")
	if got := rockFundsPick(t, in, false); !strings.HasPrefix(got, "Ransom Note") {
		t.Fatalf("switch off: %q; this board no longer shows the problem", got)
	}
	if got := rockFundsPick(t, in, true); got != "Cast Arcane Signet" {
		t.Errorf("chose %q, want Arcane Signet first", got)
	}
}

// The activation keeps its place when the mana pays for both in either
// order, when it pays for only one of them, and when an instant in hand
// wants the mana the rock would take.
func TestActivationKeepsItsPlace(t *testing.T) {
	setTapped := func(in *aiseat.Input, name string, tapped bool, n int) {
		for i := range in.View.Battlefield.Cards {
			c := &in.View.Battlefield.Cards[i]
			if n > 0 && c.Controller == in.Seat.String() && c.Name == name && c.Tapped != tapped {
				c.Tapped = tapped
				n--
			}
		}
		if n > 0 {
			t.Fatalf("%d more %s wanted", n, name)
		}
	}
	for _, tc := range []struct {
		name string
		edit func(in *aiseat.Input)
	}{
		{"mana for both either way", func(in *aiseat.Input) { setTapped(in, "Mountain", false, 1) }},
		{"mana for one", func(in *aiseat.Input) { setTapped(in, "Mountain", true, 1) }},
		{"an instant in hand", func(in *aiseat.Input) {
			for i := range in.View.Seats {
				if s := &in.View.Seats[i]; s.ID == in.Seat.String() {
					s.Hand.Cards = append(s.Hand.Cards, protocol.CardView{InstanceID: "bolt", Name: "Lightning Bolt",
						TypeLine: "Instant", ManaCost: "{R}", Owner: in.Seat.String(), Controller: in.Seat.String(), KnownByYou: true})
					s.Hand.Count++
				}
			}
		}},
	} {
		in := loadStrengthPosition(t, "judged-dd718204-901-s2")
		tc.edit(&in)
		if got := rockFundsPick(t, in, true); !strings.HasPrefix(got, "Ransom Note") {
			t.Errorf("%s: chose %q, want the activation", tc.name, got)
		}
	}
}
