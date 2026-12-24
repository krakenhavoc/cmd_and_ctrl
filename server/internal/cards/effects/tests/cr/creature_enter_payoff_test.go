package testscr

import (
	"reflect"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// creature_enter_payoff_test.go — #3165: a creature-enter row declares
// what it pays for each creature, and a token maker declares how many of
// its tokens are creatures.

func TestCreatureEnterPayoffDeclarations(t *testing.T) {
	cases := []struct {
		oracle, name string
		want         game.CreatureEnterPayoff
	}{
		{"4fdbbec2-e921-4b63-958d-f9ba1e417197", "Purphoros, God of the Forge", game.CreatureEnterPayoff{DamageEachOpponent: 2}},
		{"9242cd3e-1a71-4700-8182-9c1005616033", "Impact Tremors", game.CreatureEnterPayoff{DamageEachOpponent: 1}},
		{"34edbf1b-0826-49f1-a04d-15cc8c543b22", "Witty Roastmaster", game.CreatureEnterPayoff{DamageEachOpponent: 1}},
		{"90fdfba8-f29e-44f9-91d2-7bf3c458a9c1", "Molten Gatekeeper", game.CreatureEnterPayoff{DamageEachOpponent: 1}},
		{"e1a2bd31-b800-47cd-8866-1b849a601b09", "Agate Instigator", game.CreatureEnterPayoff{DamageEachOpponent: 1}},
		{"a4d33e21-d3fe-4d5b-903c-b75e859d6f7f", "Elas il-Kor, Sadistic Pilgrim", game.CreatureEnterPayoff{LifeGain: 1}},
		// #7317: rows that fire on one creature type.
		{"ad33530c-a8df-4c1c-a863-501e583290b6", "Coercive Recruiter", game.CreatureEnterPayoff{CreatureSubtype: "Pirate"}},
		{"68e45c07-96c5-4f87-a816-d9fa4f119740", "Gemcutter Buccaneer", game.CreatureEnterPayoff{Tokens: 1, CreatureSubtype: "Pirate"}},
		{"af4684cf-f109-44be-adfb-7c551a36635e", "Bishop of Wings", game.CreatureEnterPayoff{LifeGain: 4, CreatureSubtype: "Angel"}},
		{"da1e019c-2ffb-412d-90d7-f2e5e5c44c4b", "Bloomvine Regent", game.CreatureEnterPayoff{LifeGain: 3, CreatureSubtype: "Dragon"}},
		{"df63e124-1542-48d6-b255-cf45855f1e93", "Woodland Liege", game.CreatureEnterPayoff{Draws: 1, CreatureSubtype: "Beast"}},
		{"6d37ba4b-ff56-4eec-9dc2-2d7f357dc9c9", "Youthful Valkyrie", game.CreatureEnterPayoff{Counters: 1, CreatureSubtype: "Angel"}},
	}
	for _, c := range cases {
		spec, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Errorf("%s is not registered", c.name)
			continue
		}
		var got []*game.CreatureEnterPayoff
		for _, tr := range spec.Triggered {
			if tr.Purpose.CreatureEnterPayoff != nil {
				got = append(got, tr.Purpose.CreatureEnterPayoff)
			}
		}
		if len(got) != 1 || *got[0] != c.want {
			t.Errorf("%s declares %v, want exactly %+v", c.name, got, c.want)
		}
	}
}

// #7317: Coercive Recruiter's payoff is the steal its target entry
// declares, which the wrapper keeps.
func TestCoerciveRecruiterKeepsItsTargetEntry(t *testing.T) {
	spec, ok := effects.Lookup("ad33530c-a8df-4c1c-a863-501e583290b6")
	if !ok || len(spec.Triggered) != 1 {
		t.Fatal("Coercive Recruiter is not registered with one trigger")
	}
	want := game.ForTargets(effects.ThreatensTarget(0))
	if got := spec.Triggered[0].Purpose.Targets; got == nil || !reflect.DeepEqual(got, want) {
		t.Errorf("declares targets %+v, want %+v", got, want)
	}
}

func TestCreatureTokenDeclarations(t *testing.T) {
	for _, c := range []struct {
		oracle, name string
		tokens       int
	}{
		{"a6450b8e-eb18-431c-9eb7-7daf107978b2", "Hordeling Outburst", 3},
		{"d0d2c45b-b6e3-4999-bdab-976e8f0d6617", "Dragon Fodder", 2},
		{"9cfe86ae-eebe-44aa-a956-4b3e9e621105", "Krenko's Command", 2},
		// #7317: the creatures whose enter trigger makes them.
		{"ddc7f59a-bbb1-4ba1-82c8-6813fd191940", "Siege-Gang Commander", 3},
		{"f5c5f64c-6911-430c-a825-b32b96d39c7d", "Beetleback Chief", 2},
		{"4e93b23c-a7f7-4bdd-bbca-0dc48bb5c223", "Sling-Gang Lieutenant", 2},
		{"8b022754-6d16-470e-b754-4df6e4f4709e", "Goblin Instigator", 1},
		{"7b8f4879-578e-40e4-863a-41d0c32c6bdd", "Mogg War Marshal", 1},
		{"4bc91d7d-37aa-475c-8fe9-763975d51add", "Goblin Marshal", 2},
	} {
		spec, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Errorf("%s is not registered", c.name)
			continue
		}
		if spec.Purpose.Tokens != c.tokens || spec.Purpose.CreatureTokens != c.tokens {
			t.Errorf("%s declares %+v, want %d creature tokens", c.name, spec.Purpose, c.tokens)
		}
	}
	krenko, ok := effects.Lookup("68418069-f615-40ef-ae0d-764192acae00")
	if !ok || len(krenko.Activated) != 1 || krenko.Activated[0].Purpose.TokensPerControlled != "goblin" {
		t.Errorf("Krenko, Mob Boss does not declare goblin tokens per controlled Goblin")
	}
}

func TestCreatureEnterPayoffGuard(t *testing.T) {
	ok := &game.CreatureEnterPayoff{DamageEachOpponent: 1}
	cases := []struct {
		name string
		slot effects.PurposeSlot
		p    game.Purpose
		want string // "" = accepted
	}{
		{"a triggered row", effects.PurposeOnTriggered, game.Purpose{CreatureEnterPayoff: ok}, ""},
		{"on the card", effects.PurposeOnCard, game.Purpose{CreatureEnterPayoff: ok}, "off a triggered row"},
		{"on an activated row", effects.PurposeOnActivated, game.Purpose{CreatureEnterPayoff: ok}, "off a triggered row"},
		{"pays nothing", effects.PurposeOnTriggered, game.Purpose{CreatureEnterPayoff: &game.CreatureEnterPayoff{}}, "pays nothing"},
		// #7317: a reader adds both forms up, so a row may not carry both.
		{"beside Fires creature_enters", effects.PurposeOnTriggered, game.Purpose{CreatureEnterPayoff: ok, Fires: game.FiresCreatureEnters, Draws: 1}, "beside a payoff that already says when it pays"},
		{"a creature subtype with an amount", effects.PurposeOnTriggered, game.Purpose{CreatureEnterPayoff: &game.CreatureEnterPayoff{Tokens: 1, CreatureSubtype: "Pirate"}}, ""},
		{"a creature subtype alone", effects.PurposeOnTriggered, game.Purpose{CreatureEnterPayoff: &game.CreatureEnterPayoff{CreatureSubtype: "Pirate"}}, "pays nothing"},
		{"a landfall creature subtype", effects.PurposeOnTriggered, game.Purpose{LandfallPayoff: &game.LandfallPayoff{Tokens: 1, CreatureSubtype: "Pirate"}}, "creature subtype"},
		{"a lifegain creature subtype", effects.PurposeOnTriggered, game.Purpose{LifeGainPayoff: &game.LifeGainPayoff{Tokens: 1, CreatureSubtype: "Pirate"}}, "creature subtype"},
		{"creature tokens within tokens", effects.PurposeOnCard, game.Purpose{Tokens: 2, CreatureTokens: 2}, ""},
		{"more creature tokens than tokens", effects.PurposeOnCard, game.Purpose{Tokens: 1, CreatureTokens: 2}, "more CreatureTokens"},
		{"per controlled on an activated row", effects.PurposeOnActivated, game.Purpose{TokensPerControlled: "goblin"}, ""},
		{"per controlled on the card", effects.PurposeOnCard, game.Purpose{TokensPerControlled: "goblin"}, "off a triggered or activated row"},
		{"per controlled not lowercase", effects.PurposeOnActivated, game.Purpose{TokensPerControlled: "Goblin"}, "not one lowercase word"},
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
