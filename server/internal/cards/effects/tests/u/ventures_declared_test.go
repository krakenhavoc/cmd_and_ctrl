package testsu

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestVenturesAreDeclared (#8338): a spell or an enters effect that
// ventures into the dungeon declares Ventures on the card, and an
// activated row that does declares it on the row, so the bot prices the
// room it would enter (venture_value.go).
func TestVenturesAreDeclared(t *testing.T) {
	for _, c := range []struct{ name, oracle string }{
		{"Barrowin of Clan Undurr", "c16d5daf-4995-4342-815c-a6b29d594f26"},
		{"Precipitous Drop", "d60c8cfe-435c-419e-a44b-b47d49d1afef"},
		{"Find the Path", "860eb9eb-c318-4eae-9b54-088f667115ec"},
		{"Veteran Dungeoneer", "1ce7b966-2a10-4250-8c0d-525e73efe2f4"},
		{"Eccentric Apprentice", "27dbe95e-6274-416a-a45b-a2a0a64d5403"},
		{"Cloister Gargoyle", "e1e84b14-c521-4eb7-92ed-bde1131e8662"},
		{"Displacer Beast", "7f24c0b7-1d39-48b6-969f-ee97fdf99305"},
		{"Nadaar, Selfless Paladin", "0e3f9345-d986-4d60-a343-45598ab59aff"},
		{"Radiant Solar", "21a86dcd-03e3-409b-b214-5feed07db584"},
		{"Bar the Gate", "11f55ec5-b9a3-4670-8afb-31d29478fb59"},
		{"Kick in the Door", "d3278ddb-c198-450d-946e-8547e5c96dd1"},
		{"Fates' Reversal", "8cd88e87-6585-437a-bcad-b494fffc0544"},
	} {
		s, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", c.name)
			continue
		}
		if s.Purpose.Ventures != 1 {
			t.Errorf("%s declares %+v, want Ventures 1 on the card", c.name, s.Purpose)
		}
	}
	for _, c := range []struct{ name, oracle string }{
		{"Dungeon Map", "20f1bba5-d398-4d6e-a76a-75e29df42aec"},
		{"Secret Door", "a53baf90-8d0c-4900-9f24-893ad31628ec"},
		{"Ranger's Hawk", "44924f1e-edc4-481b-93f3-78606d4fd691"},
		{"Dungeon Descent", "f086a63c-0c62-4674-bd27-82e7aed12b1a"},
		{"Fifty Feet of Rope", "66aa6905-86f9-4800-988d-ffebafd4a9dc"},
		{"Ellywick Tumblestrum", "d0375311-b0ea-4870-bc2c-4894da088dc3"},
	} {
		s, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", c.name)
			continue
		}
		found := false
		for _, a := range s.Activated {
			if strings.Contains(a.Label, ": Venture into the dungeon.") {
				found = true
				if a.Purpose.Ventures != 1 {
					t.Errorf("%s's row %q declares %+v, want Ventures 1", c.name, a.Label, a.Purpose)
				}
			} else if a.Purpose.Ventures != 0 {
				t.Errorf("%s's row %q declares Ventures, but does not venture", c.name, a.Label)
			}
		}
		if !found {
			t.Errorf("%s has no venture row", c.name)
		}
	}
}

// TestVenturesRefusedOffTheCardAndItsRows (#8338).
func TestVenturesRefusedOffTheCardAndItsRows(t *testing.T) {
	refused := func(slot effects.PurposeSlot, p game.Purpose) (bad bool) {
		defer func() { bad = recover() != nil }()
		effects.CheckPurpose("Test Card", "ability 0", slot, p)
		return false
	}
	if !refused(effects.PurposeOnTriggered, game.Purpose{Ventures: 1}) {
		t.Error("Ventures on a triggered row was accepted")
	}
	if !refused(effects.PurposeOnCard, game.Purpose{Ventures: -1}) {
		t.Error("Ventures below zero was accepted")
	}
	if refused(effects.PurposeOnActivated, game.Purpose{Ventures: 1}) || refused(effects.PurposeOnCard, game.Purpose{Ventures: 1}) {
		t.Error("Ventures on the card or an activated row was refused")
	}
}
