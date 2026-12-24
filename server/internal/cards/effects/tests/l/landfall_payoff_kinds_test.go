package testsl

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// landfall_payoff_kinds_test.go — #7135: three landfall rows whose payout
// no printed amount says declare doubles_counters, cost and land_subtype.

func TestLandfallPayoffKindsDeclarations(t *testing.T) {
	cases := []struct {
		oracle, name string
		want         game.LandfallPayoff
	}{
		{"84122d81-9634-4d3f-85a5-f6cf4303691a", "Mossborn Hydra", game.LandfallPayoff{DoublesCounters: true}},
		{"9929d7ba-cdc5-4099-a0ee-3a15073336f3", "Seer's Sundial", game.LandfallPayoff{Draws: 1, Cost: 2}},
		{"46c3a69a-4984-40b0-905f-4b0762c7ad72", "Titania, Nature's Force", game.LandfallPayoff{Tokens: 1, TokenPower: 5, TokenToughness: 3, LandSubtype: "Forest"}},
		{"66b16cb3-c2b1-447c-a4b0-a67326c99f20", "Hazezon, Shaper of Sand", game.LandfallPayoff{Tokens: 2, LandSubtype: "Desert"}},
	}
	for _, c := range cases {
		spec, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Errorf("%s is not registered", c.name)
			continue
		}
		var got []*game.LandfallPayoff
		for _, tr := range spec.Triggered {
			if tr.Purpose.LandfallPayoff != nil {
				got = append(got, tr.Purpose.LandfallPayoff)
			}
		}
		if len(got) != 1 {
			t.Errorf("%s declares %d landfall payoffs, want exactly one", c.name, len(got))
			continue
		}
		if *got[0] != c.want {
			t.Errorf("%s declares %+v, want %+v", c.name, *got[0], c.want)
		}
	}
}

func TestLandfallPayoffKindsGuard(t *testing.T) {
	cases := []struct {
		name string
		p    game.Purpose
		want string // "" = accepted
	}{
		{"doubling", game.Purpose{LandfallPayoff: &game.LandfallPayoff{DoublesCounters: true}}, ""},
		{"a paid draw", game.Purpose{LandfallPayoff: &game.LandfallPayoff{Draws: 1, Cost: 2}}, ""},
		{"a Forest token", game.Purpose{LandfallPayoff: &game.LandfallPayoff{Tokens: 1, LandSubtype: "Forest"}}, ""},
		{"a cost alone", game.Purpose{LandfallPayoff: &game.LandfallPayoff{Cost: 2}}, "pays nothing"},
		{"a subtype alone", game.Purpose{LandfallPayoff: &game.LandfallPayoff{LandSubtype: "Forest"}}, "pays nothing"},
		{"a negative cost", game.Purpose{LandfallPayoff: &game.LandfallPayoff{Draws: 1, Cost: -1}}, "negative landfall amount"},
		{"a creature-enter subtype", game.Purpose{CreatureEnterPayoff: &game.CreatureEnterPayoff{Tokens: 1, LandSubtype: "Forest"}}, "land subtype"},
		{"a lifegain subtype", game.Purpose{LifeGainPayoff: &game.LifeGainPayoff{Tokens: 1, LandSubtype: "Forest"}}, "land subtype"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var msg string
			func() {
				defer func() {
					if r := recover(); r != nil {
						msg, _ = r.(string)
					}
				}()
				effects.CheckPurpose("Test Card", "triggered ability 0", effects.PurposeOnTriggered, c.p)
			}()
			switch {
			case c.want == "" && msg != "":
				t.Errorf("refused: %s", msg)
			case c.want != "" && !strings.Contains(msg, c.want):
				t.Errorf("got %q, want a refusal containing %q", msg, c.want)
			}
		})
	}
}
