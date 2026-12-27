package testss82v

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// self_attacks_declared_test.go — #8698: a legendary creature's own
// attack trigger declares what one attack makes, so the bot prices the
// attack by it (attackTriggerValue).
func TestLegendsDeclareTheirAttackTriggers(t *testing.T) {
	token := func(power, toughness int, keywords string) game.Purpose {
		return game.Purpose{Fires: game.FiresSelfAttacks, Tokens: 1, CreatureTokens: 1,
			CreatureTokenPower: power, CreatureTokenToughness: toughness, CreatureTokenKeywords: keywords}
	}
	artifact := game.Purpose{Fires: game.FiresSelfAttacks, Tokens: 1}
	for _, tc := range []struct {
		oracle, name string
		want         game.Purpose
	}{
		{"235bf0ba-658c-463f-b112-7478ba27bd7b", "Captain Lannery Storm", artifact},
		{"904b2603-00c3-44d2-a43c-c25439dd8038", "Kellogg, Dangerous Mind", artifact},
		{"fa55177c-ba65-4113-9c05-2d63318cf7c5", "Astrid Peth", artifact},
		{"872bebff-720d-459b-8f86-fb9129a8d1fb", "Svyelun of Sea and Sky", game.Purpose{Fires: game.FiresSelfAttacks, Draws: 1}},
		{"ee302659-59ed-4eef-babe-451b9ccf7f14", "Uro, Titan of Nature's Wrath", game.Purpose{Fires: game.FiresSelfAttacks, Draws: 1, LifeGain: 3}},
		{"80312910-5d53-44f1-9982-e46dc7532abb", "The Unbeatable Squirrel Girl", token(1, 1, "")},
		{"5a6f4181-f5ad-4ecf-9566-e52870af14d0", "Slimefoot and Squee", token(1, 1, "")},
		{"8abff7b5-fe27-46bd-b951-b5d9f93f3a14", "Slash, Reptile Rampager", token(2, 2, "")},
		{"c065a7c0-272b-4b7e-a41c-7164352cd189", "Jedit Ojanen of Efrava", token(2, 2, "forestwalk")},
		{"33f2c6cb-f864-4bee-b365-aedf33fbedf5", "Ultron the Annihilator", token(2, 2, "")},
		{"0527b7b5-a55d-4720-af1f-17fc1178f4a6", "Queen Brahne", token(0, 1, "")},
		{"124a5dd7-c4f8-479c-9eb0-669aca01d045", "Squee, Dubious Monarch", token(1, 1, "")},
		{"49471b65-be9d-4ded-b2e5-dfc81b306b54", "Brimaz, King of Oreskos", token(1, 1, "vigilance")},
		{"bbd84035-3efd-4301-9778-913898efd57a", "Boomerang, Blade Flinger", game.Purpose{Fires: game.FiresSelfAttacks, DamageEachOpponent: 1, LifeGain: 1}},
		{"fe1eb8b3-c605-4711-a057-ed3565bfe75c", "Michelangelo, Mutant BFF", artifact},
		{"70e247e5-6ca4-458c-9519-d19b400955f6", "Braulios of Pheres Band", game.Purpose{Fires: game.FiresSelfAttacks, Draws: 1}},
	} {
		spec, ok := effects.Lookup(tc.oracle)
		if !ok || spec.Name != tc.name {
			t.Errorf("%s is not registered under %s", tc.name, tc.oracle)
			continue
		}
		rows := 0
		for _, row := range spec.Triggered {
			if row.Purpose.Fires != game.FiresSelfAttacks {
				continue
			}
			rows++
			if row.Purpose != tc.want {
				t.Errorf("%s: %q declares %+v, want %+v", tc.name, row.Key, row.Purpose, tc.want)
			}
			watchesAttack := false
			for _, k := range row.Watches {
				watchesAttack = watchesAttack || k == game.EventAttack
			}
			if !watchesAttack {
				t.Errorf("%s: %q declares self_attacks and does not watch an attack", tc.name, row.Key)
			}
		}
		if rows != 1 {
			t.Errorf("%s: %d rows declare self_attacks, want 1", tc.name, rows)
		}
	}
}

// The attack triggers that offer a sacrifice say what may be given up, and
// Yuma's second row says a Desert makes the Plant.
func TestAttackSacrificesNameTheirClass(t *testing.T) {
	for _, tc := range []struct {
		oracle, name string
		of           game.SacrificeClass
	}{
		{"b8a0b967-3b5b-46f5-830b-5c8f1037784a", "Yuma, Proud Protector", game.SacrificeOfLand},
		{"3044a00d-7f88-47e8-9110-2e898b20416c", "Terror Ballista", game.SacrificeOfCreature},
		{"3386414c-32fa-40ae-9b30-dab976a158c1", "Vampire Gourmand", game.SacrificeOfCreature},
		{"0e6609b4-f359-4bf1-a06e-f4317a0e7b3c", "Beetle-Headed Merchants", game.SacrificeOfCreatureOrArtifact},
		{"5539d78c-1acc-46dd-ba6d-cc0cdad6ff44", "Benthic Criminologists", game.SacrificeOfArtifact},
		{"8f709660-bb26-409f-9650-e5228ac8db7e", "Hei Bai, Spirit of Balance", game.SacrificeOfCreatureOrArtifact},
	} {
		spec, ok := effects.Lookup(tc.oracle)
		if !ok || spec.Name != tc.name || len(spec.Triggered) == 0 {
			t.Errorf("%s is not registered under %s", tc.name, tc.oracle)
			continue
		}
		pp := spec.Triggered[0].Purpose
		if pp.Fires != game.FiresSelfAttacks || pp.SacrificePayoff == nil || pp.SacrificePayoff.Of != tc.of {
			t.Errorf("%s declares fires %q and %+v, want self_attacks giving up %q", tc.name, pp.Fires, pp.SacrificePayoff, tc.of)
		}
	}
	yuma, _ := effects.Lookup("b8a0b967-3b5b-46f5-830b-5c8f1037784a")
	want := game.Purpose{Fires: game.FiresYourCardBinned, FiresSubtype: "Desert", Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 4, CreatureTokenToughness: 2, CreatureTokenKeywords: "reach"}
	if len(yuma.Triggered) != 2 || yuma.Triggered[1].Purpose != want {
		t.Errorf("Yuma's Desert row does not declare %+v", want)
	}
}
