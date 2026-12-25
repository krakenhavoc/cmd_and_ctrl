package testst

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// team_haste_grant_declared_test.go — #8294: a permanent that prints
// "Creatures you control have haste" declares it as a standing grant, so
// the heuristic's kill search (#6724, standing_grants.go) casts it ahead
// of a swing with creatures that entered this turn.
func TestHasteAnthemsDeclareTheirStandingGrant(t *testing.T) {
	for oracle, name := range map[string]string{
		"8e0cea9c-3110-4728-9378-76849e33bb90": "Fervor",
		"e23d6f3b-0e18-423b-943b-15db7837255b": "Fires of Yavimaya",
		"212d058b-69c6-4dc2-8c93-bdfe26dc2ffe": "Hammer of Purphoros",
		"5b2ffb53-86b7-4665-a5c7-b85b035b6c81": "Urabrask the Hidden",
		"ad9b7fbc-61c8-43ee-a65c-99206fd1e4df": "Maelstrom Wanderer",
		"f45a2a66-04cc-4622-9c70-f2dfc1391bb1": "Madrush Cyclops",
		"e68dc47c-692f-4420-9799-eee104017273": "Temur Ascendancy",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name {
			t.Errorf("%s is not registered under %s", name, oracle)
			continue
		}
		g := spec.Purpose.StandingGrant
		if g == nil || g.TokensOnly || g.OpponentsLoseFlying || g.Pump.Power != 0 || g.Pump.Toughness != 0 ||
			!slices.Equal(g.Pump.Keywords, []string{"haste"}) {
			t.Errorf("%s: standing grant %+v, want haste for every creature its controller controls", name, g)
		}
	}
}
