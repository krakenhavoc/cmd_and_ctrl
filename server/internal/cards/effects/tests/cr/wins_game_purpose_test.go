package testscr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// wins_game_purpose_test.go — #8277: a card that wins the game when a
// condition holds (CR 104.2b) declares what the condition counts, for the
// bot (Purpose.WinsGame). The card's own trigger or replacement does the
// win; nothing in the engine reads the declaration.

func TestWinsGameDeclarations(t *testing.T) {
	cases := []struct {
		oracle, name string
		want         game.WinCondition
	}{
		{"e4125377-34c0-4b54-bdf8-4e88f5d24565", "Approach of the Second Sun", game.WinCondition{Kind: game.WinSecondCast}},
		{"45aeac84-4705-4179-be3f-b31bde844ea0", "Azor's Elocutors", game.WinCondition{Kind: game.WinSelfCountersAtLeast, N: 5, Counter: "filibuster"}},
		{"e99fde0d-ca28-4a49-abe0-d01cf4e322b6", "Biovisionary", game.WinCondition{Kind: game.WinControlsNamedAtLeast, N: 4}},
		{"8bd33b5c-0777-41ef-9e17-fb30ce69ec25", "Chance Encounter", game.WinCondition{Kind: game.WinSelfCountersAtLeast, N: 10, Counter: "luck"}},
		{"bc483bab-14fb-498d-9310-9c070766c7ae", "Darksteel Reactor", game.WinCondition{Kind: game.WinSelfCountersAtLeast, N: 20, Counter: game.CounterCharge}},
		{"6f34ee2c-6e0b-4c71-9bdd-6ac55a323849", "Epic Struggle", game.WinCondition{Kind: game.WinControlsAtLeast, N: 20, Type: "Creature"}},
		{"5ae3cbb9-9f0c-4077-ae7c-fba660d7fb4b", "Felidar Sovereign", game.WinCondition{Kind: game.WinLifeAtLeast, N: 40}},
		{"9ddc5a06-b4e1-459a-9e39-7cd1aa994fe1", "Helix Pinnacle", game.WinCondition{Kind: game.WinSelfCountersAtLeast, N: 100, Counter: "tower"}},
		{"d9b066ff-9519-415c-ae17-bfea703c9889", "Hellkite Tyrant", game.WinCondition{Kind: game.WinControlsAtLeast, N: 20, Type: "Artifact"}},
		{"5277a68e-1ceb-4b40-8e10-3d0564f5d7be", "Jace, Wielder of Mysteries", game.WinCondition{Kind: game.WinDrawFromEmptyLibrary}},
		{"aa286dd5-aa19-446d-9003-684d81eb57ca", "Laboratory Maniac", game.WinCondition{Kind: game.WinDrawFromEmptyLibrary}},
		{"6cb9ca93-e0bb-4758-bf0d-c9a8fce5f11f", "Mayael's Aria", game.WinCondition{Kind: game.WinPowerAtLeast, N: 20}},
		{"dc9d1d0c-5310-460a-a3cd-1ff1f4f83c8f", "Mortal Combat", game.WinCondition{Kind: game.WinGraveyardCreaturesAtLeast, N: 20}},
		{"cc3fcd26-c088-4335-9a35-0e11019e3d5b", "Revel in Riches", game.WinCondition{Kind: game.WinControlsAtLeast, N: 10, Type: "Treasure"}},
		{"57c1a98e-c4fb-4144-9e3e-d0fe6789ba26", "Simic Ascendancy", game.WinCondition{Kind: game.WinSelfCountersAtLeast, N: 20, Counter: "growth"}},
		{"ffdad8fb-69ee-40d3-b2eb-b0aee0a5becc", "Test of Endurance", game.WinCondition{Kind: game.WinLifeAtLeast, N: 50}},
		{"1de1b591-a73f-4974-b507-8c63e07a0868", "Thassa's Oracle", game.WinCondition{Kind: game.WinDevotionCoversLibrary, Color: "U"}},
		{"ef238ba8-acf0-4e62-9abd-5291886a32e8", "Triskaidekaphile", game.WinCondition{Kind: game.WinHandExactly, N: 13}},
	}
	for _, c := range cases {
		spec, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Errorf("%s is not registered", c.name)
			continue
		}
		if spec.Name != c.name {
			t.Errorf("%s: the oracle id is %s's", c.name, spec.Name)
		}
		if w := spec.Purpose.WinsGame; w == nil || *w != c.want {
			t.Errorf("%s declares %+v, want %+v", c.name, w, c.want)
		}
	}
}
