package testsms

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7668: the "you may sacrifice" triggers whose payoff nothing declared.
// None is above printed; what no field names is left out: Bolg's amass,
// Undercity Eliminator's exile (declared as a destroy), Undercity
// Scavenger's scry, Vampire Gourmand's evasion, Kor's pump.
func TestNamedSacrificePayoffsAreDeclared(t *testing.T) {
	for _, tc := range []struct {
		name, oracleID string
		want           game.SacrificePayoff
	}{
		{"Bolg of the North", "88522a0f-5377-4522-97f4-4148bef954af", game.SacrificePayoff{DamageAtPower: true, DamageTo: game.SacrificeDamageToCreature}},
		{"Tiger-Tribe Hunter", "d5b4e9fd-3df6-4d1d-8135-d7c8615b05a7", game.SacrificePayoff{DamageAtPower: true, DamageTo: game.SacrificeDamageToCreature}},
		{"General Traag, Heart of Stone", "ade54bb7-3df8-4578-add8-1f85afee57ab", game.SacrificePayoff{Damage: 4, DamageTo: game.SacrificeDamageToCreature}},
		{"Fireblade Artist", "52630eaf-995e-4d08-be99-888a38b598b2", game.SacrificePayoff{Damage: 2, DamageTo: game.SacrificeDamageToOpponentOrPlaneswalker}},
		{"Boilerbilges Ripper", "0cbe2a00-4303-4ade-98b5-4172d97f15fb", game.SacrificePayoff{Damage: 2}},
		{"Dahar Master", "c9bc1a28-8d3c-4d9f-a67d-b044cfe9d6c1", game.SacrificePayoff{Damage: 2}},
		{"Cornered Crook", "4477eeab-a51a-4dc2-9c97-83f2551d8b54", game.SacrificePayoff{Damage: 3}},
		{"Cavalier of Night", "27c2b8ce-17b9-4f6c-8444-3bdc636dd413", game.SacrificePayoff{DestroysCreature: true}},
		{"Terror Ballista", "3044a00d-7f88-47e8-9110-2e898b20416c", game.SacrificePayoff{DestroysCreature: true, Of: game.SacrificeOfCreature}},
		{"Undercity Eliminator", "93cb9c7e-d6d3-4b1e-8bcf-2a4a1d95a549", game.SacrificePayoff{DestroysCreature: true}},
		{"Undercity Scavenger", "5146ae31-9578-46e3-be78-eb90e4ba48cd", game.SacrificePayoff{Counters: 2}},
		{"Harvester Troll", "28c44f88-1d47-4894-86ce-4089bd761360", game.SacrificePayoff{Counters: 2}},
		{"Hei Bai, Spirit of Balance", "8f709660-bb26-409f-9650-e5228ac8db7e", game.SacrificePayoff{Counters: 2, Of: game.SacrificeOfCreatureOrArtifact}},
		{"Echo of Death's Wail", effectsTributeBack, game.SacrificePayoff{Draws: 1}},
		{"Vampire Gourmand", "3386414c-32fa-40ae-9b30-dab976a158c1", game.SacrificePayoff{Draws: 1, Of: game.SacrificeOfCreature}},
		{"Beetle-Headed Merchants", "0e6609b4-f359-4bf1-a06e-f4317a0e7b3c", game.SacrificePayoff{Draws: 1, Counters: 1, Of: game.SacrificeOfCreatureOrArtifact}},
		{"Khan, Vengeful Heart", "d2a86d0c-a4fe-434c-a45c-812cdec9169f", game.SacrificePayoff{Draws: 2}},
		{"The Sackville-Bagginses", "e3a665f9-6e51-4e0d-923b-e9552d5978a4", game.SacrificePayoff{Draws: 1, Tokens: 1}},
		{"Kor, Cause of Vengeance", "fc8d8c51-428c-4b2f-965d-c43ec94997c3", game.SacrificePayoff{Draws: 1}},
	} {
		spec, ok := effects.Lookup(tc.oracleID)
		if !ok || spec.Name != tc.name {
			t.Errorf("%s is not registered under %s", tc.name, tc.oracleID)
			continue
		}
		var got []game.SacrificePayoff
		for _, tr := range spec.Triggered {
			if tr.Purpose.SacrificePayoff != nil {
				got = append(got, *tr.Purpose.SacrificePayoff)
			}
		}
		if len(got) != 1 || got[0] != tc.want {
			t.Errorf("%s declares %+v, want one trigger declaring %+v", tc.name, got, tc.want)
		}
	}
}

// effectsTributeBack is Tribute to Horobi's back face.
const effectsTributeBack = "81622cf6-3021-4ad4-933d-a7e3d8ac817f#1"
