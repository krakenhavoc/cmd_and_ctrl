package testsru

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7482: every "you may sacrifice …; when you do / if you do, <payoff>"
// trigger whose payoff a SacrificePayoff field names declares it, as
// Skyfisher Spider's does, so Config.PriceSacrificePayoffs prices its
// prompt instead of choosing nothing. None is declared above printed:
// Surtland Flinger's doubling for a Giant is left out. The two that fire
// on the attack also name what they take (Of, #8698).
func TestMaySacrificeTriggersDeclareTheirPayoff(t *testing.T) {
	for _, tc := range []struct {
		name, oracleID string
		want           game.SacrificePayoff
	}{
		{"Ruthless Lawbringer", "82b6a283-9897-4ce1-8de3-e7579cc9b75b", game.SacrificePayoff{DestroysNonland: true}},
		{"Heart-Piercer Manticore", "253bec96-108c-4880-9c04-8bc99ceafa64", game.SacrificePayoff{DamageAtPower: true}},
		{"Surtland Flinger", "f701ada1-e9e1-42ce-9a62-c11bcec03da7", game.SacrificePayoff{DamageAtPower: true, Of: game.SacrificeOfCreature}},
		{"Benthic Criminologists", "5539d78c-1acc-46dd-ba6d-cc0cdad6ff44", game.SacrificePayoff{Draws: 1, Of: game.SacrificeOfArtifact}},
		{"Buzzard-Wasp Colony", "29fd050c-dd1d-4e1b-b3cc-f7d8d18e4dcb", game.SacrificePayoff{Draws: 1}},
		{"Swarm Culler", "a6c28bde-10d9-471b-acd0-32a1c6195805", game.SacrificePayoff{Draws: 1}},
		{"Wilhelt, the Rotcleaver", "eada96a1-4964-4ad0-b0e3-2df08d6ae188", game.SacrificePayoff{Draws: 1}},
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
