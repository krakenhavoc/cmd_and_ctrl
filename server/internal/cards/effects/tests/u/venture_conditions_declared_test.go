package testsu

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestConditionalVentureTriggersAreDeclared (#8338): the venturers whose
// firing needs a condition or an event of its own say so, one venture a
// firing (heuristic/venture_conditions.go).
func TestConditionalVentureTriggersAreDeclared(t *testing.T) {
	for _, c := range []struct {
		name, oracle string
		want         game.Purpose
	}{
		{"Zombie Ogre", "0898fb77-d304-496c-8f2e-1cfe50cc5507", game.Purpose{Fires: game.FiresYourEndStep, FiresIf: game.FiresIfCreatureDied}},
		{"Wandering Troubadour", "1a304703-6b48-4f3f-bd41-7f10ce0a751c", game.Purpose{Fires: game.FiresYourEndStep, FiresIf: game.FiresIfLandEntered}},
		{"Intrepid Outlander", "ff8d3532-bf4f-4209-ac01-351ddc9b9423", game.Purpose{Fires: game.FiresSelfAttacks, FiresIf: game.FiresIfPackTactics}},
		{"Delver's Torch", "a1c8b833-8c74-4f95-8a47-1dd41ef99361", game.Purpose{Fires: game.FiresHostAttacks}},
		{"Zalto, Fire Giant Duke", "fb1c507d-ef94-438e-bee5-29eb48dc8e70", game.Purpose{Fires: game.FiresSelfDamaged}},
		{"Immovable Rod", "ec664e13-b7c4-4ca3-80d6-55a564d97937", game.Purpose{Fires: game.FiresSelfUntaps}},
		{"Sefris of the Hidden Ways", "9b21e056-57e7-4e39-b2b4-2fdf8719d0d2", game.Purpose{Fires: game.FiresYourCreatureCardBinned, OncePerTurn: true}},
		{"Thorough Investigation", "e7504407-bb72-4baf-be4a-8152e4198e2b", game.Purpose{Fires: game.FiresYouSacrificeClue}},
	} {
		s, ok := effects.Lookup(c.oracle)
		if !ok || s.Name != c.name {
			t.Errorf("%s is not in the catalog under %s", c.name, c.oracle)
			continue
		}
		c.want.Ventures = 1
		n := 0
		for _, r := range s.Triggered {
			if r.Purpose.Ventures == 0 {
				continue
			}
			n++
			if r.Purpose != c.want {
				t.Errorf("%s's row declares %+v, want %+v", c.name, r.Purpose, c.want)
			}
		}
		if n != 1 {
			t.Errorf("%s declares Ventures on %d triggered rows, want 1", c.name, n)
		}
	}
}

// TestFiresIfIsAVentureRowsOnly (#8338): nothing but the venture price
// reads the condition, so it is refused beside any other amount.
func TestFiresIfIsAVentureRowsOnly(t *testing.T) {
	refused := func(p game.Purpose) (bad bool) {
		defer func() { bad = recover() != nil }()
		effects.CheckPurpose("Test Card", "ability 0", effects.PurposeOnTriggered, p)
		return false
	}
	ok := game.Purpose{Fires: game.FiresYourEndStep, FiresIf: game.FiresIfCreatureDied, Ventures: 1}
	if refused(ok) {
		t.Error("a conditional end-step venture was refused")
	}
	for name, p := range map[string]game.Purpose{
		"an end-step venture with no condition":   {Fires: game.FiresYourEndStep, Ventures: 1},
		"a condition beside a draw":               {Fires: game.FiresYourEndStep, FiresIf: game.FiresIfCreatureDied, Draws: 1},
		"a condition beside a venture and a draw": {Fires: game.FiresYourEndStep, FiresIf: game.FiresIfCreatureDied, Ventures: 1, Draws: 1},
		"an unknown condition":                    {Fires: game.FiresYourEndStep, FiresIf: "sunny", Ventures: 1},
		"a condition with no frequency":           {FiresIf: game.FiresIfCreatureDied, Ventures: 1},
	} {
		if !refused(p) {
			t.Errorf("%s was accepted", name)
		}
	}
}
