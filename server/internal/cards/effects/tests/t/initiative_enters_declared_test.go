package testst

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// TestInitiativeEntersDeclareIt (#8332): every "When this enters, you take
// the initiative" row declares it, so the bot prices the cast with the
// initiative it takes (aiseat/heuristic/crown_cast.go).
func TestInitiativeEntersDeclareIt(t *testing.T) {
	for _, c := range []struct{ name, oracle string }{
		{"Aarakocra Sneak", "c1882cb4-f69e-441e-8871-743ed636cad0"},
		{"Avenging Hunter", "e0aa5e3d-17c0-4ac7-9d76-9ce579d1eb2b"},
		{"Bloodboil Sorcerer", "acdcffa0-87e5-48a2-93d2-572febfc9d52"},
		{"Caves of Chaos Adventurer", "e4d2dcbb-9910-482e-9e46-dfed2097509b"},
		{"Feywild Caretaker", "f319b671-0388-48e8-ba98-04161a3e7f1a"},
		{"Goliath Paladin", "269a02ca-1425-4b32-81f3-440e1caadb17"},
		{"Passageway Seer", "2d8ebb48-5f37-4b7e-b8ec-3296d9a039c7"},
		{"Ravenloft Adventurer", "1822f924-51ba-4f81-92cc-6c5d741a33f9"},
		{"Rilsa Rael, Kingpin", "57f6a8c2-9d84-4640-9b92-8b8611e05773"},
		{"Sarevok's Tome", "6ec54d84-7026-45a3-a7d7-37cd5c9a8463"},
		{"Seasoned Dungeoneer", "5ea675aa-88d6-4387-a14d-e606fa9c3aec"},
		{"Stirring Bard", "2583836d-7fd3-47b3-9b69-6814efe54a90"},
		{"Tomb of Horrors Adventurer", "4f429b99-6aca-409f-9d2e-5743d81f1f22"},
		{"Trailblazer's Torch", "1cdac498-3c94-48d6-b94c-1d98697370ea"},
		{"Undercellar Sweep", "2a747cdb-afbe-451d-8b1b-9458401a5419"},
		{"Underdark Explorer", "7647682d-d491-4cb1-add7-b4d745994e62"},
		{"Undermountain Adventurer", "2e5e0abd-38a6-46ca-b922-556db52f1332"},
		{"White Plume Adventurer", "51f091a7-9b0b-4362-8e9c-c174752f369b"},
	} {
		s, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", c.name)
			continue
		}
		found := false
		for _, r := range s.Triggered {
			found = found || r.Purpose.TakesInitiative
		}
		if !found {
			t.Errorf("%s declares no TakesInitiative row", c.name)
		}
	}
}
