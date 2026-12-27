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

// TestVentureTriggersAreDeclared (#8338): a triggered row that ventures
// on its source attacking, dealing combat damage to a player or dying
// declares Ventures beside its Fires, so the bot prices the creature's
// cast with them (venture_triggers.go).
func TestVentureTriggersAreDeclared(t *testing.T) {
	for _, c := range []struct {
		name, oracle string
		fires        game.TriggerFrequency
	}{
		{"Triumphant Adventurer", "6aac0ae4-d9a7-4c40-a39e-229186c84d74", game.FiresSelfAttacks},
		{"Planar Ally", "9ae30bd5-b638-4647-b59d-ffe08e77c182", game.FiresSelfAttacks},
		{"Yuan-Ti Malison", "f0e4dda1-2ffb-4353-a292-dcbc966967b4", game.FiresCombatDamageToPlayer},
		{"Shortcut Seeker", "27cfa916-282d-476c-8ee9-ca7f0d84f551", game.FiresCombatDamageToPlayer},
		{"Yuan-Ti Fang-Blade", "8ef06396-861d-4599-9976-6e5c04575456", game.FiresCombatDamageToPlayer},
		{"Clattering Skeletons", "9e107382-f683-44ed-ada1-775d3ac79dd0", game.FiresSelfDies},
		{"Midnight Pathlighter", "e49228d6-6488-4cbc-aa53-303afd3a549b", game.FiresCombatDamageToPlayer},
	} {
		s, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", c.name)
			continue
		}
		n := 0
		for _, r := range s.Triggered {
			if r.Purpose.Ventures != 0 {
				n++
				if r.Purpose.Ventures != 1 || r.Purpose.Fires != c.fires {
					t.Errorf("%s's row declares %+v, want Ventures 1 beside Fires %s", c.name, r.Purpose, c.fires)
				}
			}
		}
		if n != 1 {
			t.Errorf("%s declares Ventures on %d triggered rows, want 1", c.name, n)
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
		t.Error("Ventures on a triggered row without Fires was accepted")
	}
	if !refused(effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYourEndStep, Ventures: 1}) {
		t.Error("Ventures on an end-step row was accepted")
	}
	for _, f := range []game.TriggerFrequency{game.FiresSelfAttacks, game.FiresCombatDamageToPlayer, game.FiresSelfDies} {
		if refused(effects.PurposeOnTriggered, game.Purpose{Fires: f, Ventures: 1}) {
			t.Errorf("Ventures beside Fires %s was refused", f)
		}
	}
	if !refused(effects.PurposeOnCard, game.Purpose{Ventures: -1}) {
		t.Error("Ventures below zero was accepted")
	}
	if refused(effects.PurposeOnActivated, game.Purpose{Ventures: 1}) || refused(effects.PurposeOnCard, game.Purpose{Ventures: 1}) {
		t.Error("Ventures on the card or an activated row was refused")
	}
}

// TestVentureModesAreDeclared (#8338): a spell mode that ventures
// declares Ventures on that mode alone, so the bot prices the room when
// the cast names it (venture_value.go's PriceModeVentures).
func TestVentureModesAreDeclared(t *testing.T) {
	s, ok := effects.Lookup("aa7b41ba-08eb-40b8-a8d5-e67dc09c88ba")
	if !ok {
		t.Fatal("You Find a Cursed Idol is not in the catalog")
	}
	if s.Modes == nil || len(s.Modes.Options) != 3 {
		t.Fatalf("You Find a Cursed Idol's modes are %+v, want three", s.Modes)
	}
	for i, o := range s.Modes.Options {
		want := 0
		if strings.HasPrefix(o.Label, "Steal Its Eyes") {
			want = 1
		}
		if o.Purpose.Ventures != want {
			t.Errorf("mode %d %q declares Ventures %d, want %d", i, o.Label, o.Purpose.Ventures, want)
		}
	}
	if s.Purpose.Ventures != 0 {
		t.Errorf("the card declares Ventures %d; only its mode ventures", s.Purpose.Ventures)
	}
}

// TestRadiantSolarsDiscardRowDeclaresItsVenture (#8338): the hand row
// that discards Radiant Solar ventures once, so the bot weighs the room
// against the card it throws away (venture_hand_row.go).
func TestRadiantSolarsDiscardRowDeclaresItsVenture(t *testing.T) {
	s, ok := effects.Lookup("21a86dcd-03e3-409b-b214-5feed07db584")
	if !ok {
		t.Fatal("Radiant Solar is not in the catalog")
	}
	if len(s.Activated) != 1 {
		t.Fatalf("Radiant Solar has %d activated rows, want 1", len(s.Activated))
	}
	a := s.Activated[0]
	if !a.Cost.DiscardSelf || a.Purpose.Ventures != 1 {
		t.Errorf("Radiant Solar's row %q declares %+v with cost %+v, want Ventures 1 on a discard-this-card row", a.Label, a.Purpose, a.Cost)
	}
}
