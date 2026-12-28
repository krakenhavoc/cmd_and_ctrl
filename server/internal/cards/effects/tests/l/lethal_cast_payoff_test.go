package testsl

import (
	"slices"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// lethal_cast_payoff_test.go — #6610: a "whenever you cast" row that
// damages each opponent declares what it pays per cast, Veyran declares
// its doubler, and Akroma's Will each mode's team grant.

func TestCastPayoffDeclarations(t *testing.T) {
	non := func(n int) game.CastPayoff {
		return game.CastPayoff{Spells: game.CastPayoffNoncreature, DamageEachOpponent: n}
	}
	is := func(n int) game.CastPayoff {
		return game.CastPayoff{Spells: game.CastPayoffInstantOrSorcery, DamageEachOpponent: n}
	}
	cases := []struct {
		oracle, name string
		want         game.CastPayoff
	}{
		{"eadd9559-6dcb-4b96-8c95-58abddd0e120", "Kessig Flamebreather", non(1)},
		{"2e9289d6-dbc6-456d-88cf-d1f534e731d6", "Firebrand Archer", non(1)},
		{"88bb91b5-2ccd-4ce9-8cd4-e54d63c12abf", "Coruscation Mage", non(1)},
		{"0452be2a-e97a-4269-a9e3-b616265ecb2e", "Vivi Ornitier", non(1)},
		{"1cad92ce-55c8-4b78-8d8c-56645ef8e6ee", "Firespitter Whelp", non(1)},
		{"c6bdaf76-6a03-4695-9c4b-f040e73435af", "Guttersnipe", is(2)},
		{"2fa94a07-c932-4f85-b6e0-a97d2b29eb52", "Electrostatic Field", is(1)},
		{"6eb93545-a1a6-4447-82c5-421d8e9f023d", "Erebor Flamesmith", is(1)},
		{"111889d4-bcca-4b1f-ad48-3077e2f5136f", "Fiery Inscription", is(2)},
		{"3268251a-8292-44f9-9267-c961b182f739", "Y'shtola, Night's Blessed", game.CastPayoff{Spells: game.CastPayoffNoncreature, MinManaValue: 3, DamageEachOpponent: 2}},
		{"10d482fd-e034-4187-b148-51fe15885360", "Sunbird's Invocation", game.CastPayoff{FreeCast: true, FromHand: true}},
		// #9665: the copies a copy engine makes of the spell.
		{"4a7a5ea9-b633-459f-bcd4-40de53afce0e", "Swarm Intelligence", game.CastPayoff{Spells: game.CastPayoffInstantOrSorcery, Copies: 1}},
		{"6629a48b-be9a-4636-8add-69d096a1ca7e", "Double Vision", game.CastPayoff{Spells: game.CastPayoffInstantOrSorcery, FirstEachTurn: true, Copies: 1}},
		{"53231b31-fb3c-4b30-bfe9-0ee8e754247b", "Chandra, Hope's Beacon", game.CastPayoff{Spells: game.CastPayoffInstantOrSorcery, FirstEachTurn: true, Copies: 1}},
		{"dd4cf149-2fae-40e5-b50b-639f6bcec65e", "Thousand-Year Storm", game.CastPayoff{Spells: game.CastPayoffInstantOrSorcery, CopiesEarlierCasts: true}},
	}
	for _, c := range cases {
		spec, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Errorf("%s is not registered", c.name)
			continue
		}
		var got []game.CastPayoff
		for _, tr := range spec.Triggered {
			if tr.Purpose.CastPayoff != nil {
				got = append(got, *tr.Purpose.CastPayoff)
			}
		}
		if len(got) != 1 || got[0] != c.want {
			t.Errorf("%s declares %+v, want exactly %+v", c.name, got, c.want)
		}
	}
	if spec, ok := effects.Lookup("d57a6b19-bd06-4b07-8ee1-0b45612ba9e4"); !ok || spec.Purpose.InstantSorceryExtraTriggers != 1 {
		t.Errorf("Veyran declares InstantSorceryExtraTriggers %d, want 1", spec.Purpose.InstantSorceryExtraTriggers)
	}
	spec, ok := effects.Lookup("fd949f82-fc10-4e37-8aa9-6c7569fe3c55")
	if !ok || spec.Modes == nil || len(spec.Modes.Options) != 2 {
		t.Fatal("Akroma's Will is not a two-mode spell")
	}
	if tp := spec.Modes.Options[0].Purpose.TeamPump; tp == nil || !slices.Contains(tp.Keywords, "double strike") {
		t.Errorf("Akroma's Will's first mode declares %+v, want double strike", tp)
	}
	if tp := spec.Modes.Options[1].Purpose.TeamPump; tp == nil || !slices.Contains(tp.Keywords, game.ProtectionFromColor("W")) {
		t.Errorf("Akroma's Will's second mode declares %+v, want protection from each colour", tp)
	}
}

func TestCastPayoffGuard(t *testing.T) {
	ok := &game.CastPayoff{Spells: game.CastPayoffNoncreature, DamageEachOpponent: 1}
	cases := []struct {
		name string
		slot effects.PurposeSlot
		p    game.Purpose
		want string // "" = accepted
	}{
		{"a triggered row", effects.PurposeOnTriggered, game.Purpose{CastPayoff: ok}, ""},
		{"on the card", effects.PurposeOnCard, game.Purpose{CastPayoff: ok}, "off a triggered row"},
		{"pays nothing", effects.PurposeOnTriggered, game.Purpose{CastPayoff: &game.CastPayoff{Spells: "noncreature"}}, "pays nothing"},
		{"an unknown kind", effects.PurposeOnTriggered, game.Purpose{CastPayoff: &game.CastPayoff{Spells: "artifact", DamageEachOpponent: 1}}, "unknown kind"},
		{"a negative amount", effects.PurposeOnTriggered, game.Purpose{CastPayoff: &game.CastPayoff{DamageEachOpponent: -1}}, "negative"},
		{"a copy engine", effects.PurposeOnTriggered, game.Purpose{CastPayoff: &game.CastPayoff{Spells: game.CastPayoffInstantOrSorcery, Copies: 1}}, ""},
		{"a negative copy count", effects.PurposeOnTriggered, game.Purpose{CastPayoff: &game.CastPayoff{Copies: -1, DamageEachOpponent: 1}}, "negative"},
		{"copies counted two ways", effects.PurposeOnTriggered, game.Purpose{CastPayoff: &game.CastPayoff{Copies: 1, CopiesEarlierCasts: true}}, "pick one"},
		{"a doubler on a row", effects.PurposeOnTriggered, game.Purpose{InstantSorceryExtraTriggers: 1}, "off the card"},
		{"a team pump on a spell's mode", effects.PurposeOnSpellMode, game.Purpose{TeamPump: &game.Pump{Keywords: []string{"double strike"}}}, ""},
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
				effects.CheckPurpose("Test Card", "ability 0", c.slot, c.p)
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
