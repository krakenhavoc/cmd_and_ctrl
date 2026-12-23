package testsp

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #6665: these loyalty abilities always draw their controller a fixed
// number of cards and declared nothing, so the heuristic priced them as if
// they did nothing but move loyalty.
func TestLoyaltyDrawsDeclareTheirCards(t *testing.T) {
	for _, c := range []struct {
		name, id, row string
		want          game.Purpose
	}{
		{"The Aetherspark", "483c747a-b602-4747-95bc-72c2c17ed509", "−5:", game.Purpose{Draws: 2}},
		{"Dovin Baan", "5b33bfbf-e4e1-43de-9c96-ccdc2916510a", "−1:", game.Purpose{Draws: 1, LifeGain: 2}},
		{"Jace, Multiverse Architect", "3321c134-bf5b-4f63-8035-fca0bbdfa86b", "+1:", game.Purpose{Draws: 2}},
		{"Jace, Wielder of Mysteries", "5277a68e-1ceb-4b40-8e10-3d0564f5d7be", "+1:", game.Purpose{Draws: 1}},
		{"Kaya, Ghost Assassin", "5e4c81b9-a31e-45e6-983f-30f11b8a05c0", "−2:", game.Purpose{Draws: 1}},
		{"Mu Yanling", "34e1477a-c0fb-4364-bb93-04a85c0c2517", "−3:", game.Purpose{Draws: 2}},
		{"Narset of the Ancient Way", "b7ac6e89-941f-4ad9-a437-38ec38ec5263", "−2:", game.Purpose{Draws: 1}},
		{"Professor Dellian Fel", "8c5fe985-69e1-4a03-99fc-a6fd2314a9a7", "0:", game.Purpose{Draws: 1}},
		{"Teferi Akosa of Zhalfir", effects.InvasionOfNewPhyrexiaOracleID + "#1", "+1:", game.Purpose{Draws: 2}},
		{"The Theorist, Jace Beleren", "89a6e876-0b00-4671-9652-766fd7ef9bf2", "−6:", game.Purpose{Draws: 3}},
		{"Ugin, Eye of the Storms", "5c58353a-fd60-4528-bf0d-669626cda0b2", "+2:", game.Purpose{Draws: 1, LifeGain: 3}},
		{"Ugin, the Spirit Dragon", "eecb3047-a563-441a-9175-200421981ac3", "−10:", game.Purpose{Draws: 7, LifeGain: 7}},
	} {
		spec, ok := effects.Lookup(c.id)
		if !ok || spec.Name != c.name {
			t.Errorf("%s is not registered under %s", c.name, c.id)
			continue
		}
		found := false
		for _, a := range spec.Activated {
			if !strings.HasPrefix(a.Label, c.row) {
				continue
			}
			found = true
			if a.Purpose != c.want {
				t.Errorf("%s's %s declares %+v, want %+v", c.name, c.row, a.Purpose, c.want)
			}
		}
		if !found {
			t.Errorf("%s has no %s row", c.name, c.row)
		}
	}
}
