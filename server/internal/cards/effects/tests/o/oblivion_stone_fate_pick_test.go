package testso

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestOblivionStoneFateCounterIsBeneficialAndUnexplainedAbsenceReturnsACloak
// is #3615 judged83's two declarations. Oblivion Stone's fate counter
// spares its pick from the Stone's own wipe, so its clause is Beneficial:
// a pick of an opponent's permanent helps that opponent (seed 8383305,
// round 8: the bot at 1 life put it on an opponent's Gisela for +22.00).
// Unexplained Absence's picks each hand their controller a cloaked 2/2,
// declared per seat clause as Reality Shift's manifest is (#7894; seed
// 8383301, round 3: it exiled two 2-drops and a Talisman for +8.46).
func TestOblivionStoneFateCounterIsBeneficialAndUnexplainedAbsenceReturnsACloak(t *testing.T) {
	stone, ok := effects.Lookup("2fd61c9f-44d2-48d7-a271-8e4208407cca")
	if !ok {
		t.Fatal("Oblivion Stone is not registered")
	}
	if fate := stone.Activated[0].Targets; fate == nil || !fate.Beneficial || fate.Harmful {
		t.Errorf("Oblivion Stone's fate counter clause: %+v, want Beneficial", fate)
	}
	if wipe := stone.Activated[1].Targets; wipe != nil {
		t.Errorf("Oblivion Stone's wipe has a target clause: %+v", wipe)
	}
	absence, ok := effects.Lookup("71faaee5-70ff-449c-85c8-560eb189a0a7")
	if !ok {
		t.Fatal("Unexplained Absence is not registered")
	}
	if !absence.Purpose.RemovesByExile {
		t.Error("Unexplained Absence does not declare RemovesByExile")
	}
	got := map[int]bool{}
	for _, e := range absence.Purpose.Targets.List() {
		if e.Returns.FaceDown == 1 {
			got[e.Slot] = true
		}
	}
	for k := 0; k < game.MaxPlayers; k++ {
		if !got[k] {
			t.Errorf("Unexplained Absence's seat clause %d declares no face-down return", k)
		}
	}
}
