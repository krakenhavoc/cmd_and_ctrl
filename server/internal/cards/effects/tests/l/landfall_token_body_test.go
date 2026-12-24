package testsl

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// landfall_token_body_test.go — #7684: a landfall row that always makes
// the same creature token declares that token's printed body.

func TestLandfallTokenBodies(t *testing.T) {
	cases := []struct {
		oracle, name     string
		power, toughness int
		keywords         string
	}{
		{"1816eede-c5bd-49df-958f-a3af64cb2932", "Omnath, Locus of Rage", 5, 5, ""},
		{"2d3e6549-6cc6-434f-a189-ba3b55e64c34", "Rampaging Baloths", 4, 4, ""},
		{"ea6616e4-db8d-4905-80f8-cb0162906850", "Emeria Angel", 1, 1, "flying"},
		{"1be56a3d-a6c0-4b65-ae71-3d90ceefc6c0", "Sporemound", 1, 1, ""},
		{"46c3a69a-4984-40b0-905f-4b0762c7ad72", "Titania, Nature's Force", 5, 3, ""},
		{"a842cc2b-52eb-4dc5-86c6-6575c2ed913d", "Zendikar's Roil", 2, 2, ""},
		{"f6771d32-395e-4832-b33d-cbc12dff1516", "Thranduil, Sindarin Liege", 1, 1, ""},
		{"7bef91cd-df65-4135-86a6-d17b71470452", "Thranduil, the Strategist", 1, 1, ""},
		{"2f3f5a1c-8b88-4080-bd80-14db4d6c8c50", "Eusocial Engineering", 2, 2, ""},
		{"f6abdf34-cfdc-465c-b067-cdebb659406e", "Elfsworn Giant", 1, 1, ""},
		{"b80879d3-5abd-47e5-8b8c-61db120854e4", "Cleveland Booker, Empath", 2, 2, ""},
		{"7522f7fd-6fda-4ed3-9131-21bf91616a73", "Chocobo Racetrack", 2, 2, ""},
		{"2ac2d483-2d2a-4912-8db4-04a5a2080831", "Greensleeves, Maro-Sorcerer", 3, 3, ""},
		{"8bcbae66-1854-480e-a449-33e5389610ab", "Sapling Nursery", 3, 4, "reach"},
		{"0a2075b5-9609-433d-bcd2-e0a637456cf8", "Maja, Bretagard Protector", 1, 1, ""},
		{"e3491542-569e-48a8-b625-fa7c4aa2792a", "Down in the Valley", 1, 1, ""},
		{"0acc9372-58b4-43bf-ab82-1f95831c81d4", "Nesting Dragon", 0, 2, "defender"},
		// Not a creature token, or not always the same one.
		{"e6555cca-e608-4c87-b835-9cd47fd1f543", "Tireless Tracker", 0, 0, ""},
		{"ab8d5f5c-1976-4f77-8ed2-8d28ee666741", "Tireless Provisioner", 0, 0, ""},
		{"aa854d50-444c-49d9-bfb1-5476b33c1c0b", "Scute Swarm", 0, 0, ""},
		{"b981af39-4ee6-4fbc-9a89-618dcad9dfbf", "The Necrobloom", 0, 0, ""},
		{"8a3ad2ef-8bcb-40c0-85de-f03328c2b644", "Springheart Nantuko", 0, 0, ""},
		{"75bf0f27-9df1-4ab4-97a8-94bb3223bdf9", "Zimone, Mystery Unraveler", 0, 0, ""},
	}
	for _, c := range cases {
		spec, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Errorf("%s is not registered", c.name)
			continue
		}
		rows := spec.Triggered
		for _, g := range spec.Grants { // Down in the Valley's chapter II
			rows = append(rows[:len(rows):len(rows)], g.Triggered...)
		}
		found := 0
		for _, tr := range rows {
			l := tr.Purpose.LandfallPayoff
			if l == nil {
				continue
			}
			found++
			if l.Tokens != 1 || l.TokenPower != c.power || l.TokenToughness != c.toughness || l.TokenKeywords != c.keywords {
				t.Errorf("%s declares %+v, want one %d/%d token %q", c.name, *l, c.power, c.toughness, c.keywords)
			}
		}
		if found != 1 {
			t.Errorf("%s declares %d landfall payoffs, want one", c.name, found)
		}
	}
}

func TestLandfallTokenBodyGuard(t *testing.T) {
	cases := []struct {
		name string
		l    game.LandfallPayoff
		want string // "" = accepted
	}{
		{"a 5/5", game.LandfallPayoff{Tokens: 1, TokenPower: 5, TokenToughness: 5}, ""},
		{"a 0/2 defender", game.LandfallPayoff{Tokens: 1, TokenToughness: 2, TokenKeywords: "defender"}, ""},
		{"no tokens", game.LandfallPayoff{Draws: 1, TokenPower: 5, TokenToughness: 5}, "landfall token's body"},
		{"no toughness", game.LandfallPayoff{Tokens: 1, TokenPower: 5}, "landfall token's body"},
		{"keywords alone", game.LandfallPayoff{Tokens: 1, TokenKeywords: "flying"}, "landfall token's body"},
		{"capitalised", game.LandfallPayoff{Tokens: 1, TokenPower: 1, TokenToughness: 1, TokenKeywords: "Flying"}, "TokenKeywords"},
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
				effects.CheckPurpose("Test Card", "triggered ability 0", effects.PurposeOnTriggered, game.Purpose{LandfallPayoff: &c.l})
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
