package testsr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestReturnsUnderYourControlDeclareReanimation is #7071's catalog
// sweep: every row that puts a card from any graveyard, or from an
// opponent's, onto the battlefield under its controller's control for good
// declares its pick with effects.Reanimates, so the bot prices an
// opponent's card as the permanent it becomes rather than at the flat
// graveyard-target price. A temporary steal (Puppeteer Clique, Macabre
// Mockery, Coalstoke Gearhulk), a return that rewrites the card (The
// Master, Transcendent) and an Aura or land return are left out.
func TestReturnsUnderYourControlDeclareReanimation(t *testing.T) {
	rows := []struct{ name, oracleID string }{
		{"Agadeem Occultist", "9c462cd8-36f9-4e39-adf3-310ad4d76051"},
		{"Ashen Powder", "d906965a-0f33-4d75-8abe-66f2cf4817b8"},
		{"Ashiok, Sculptor of Fears", "ce79bbd2-edf0-4d5e-9aaf-717ec3960c48"},
		{"Chainer, Dementia Master", "cb905eb0-bb20-41c0-9695-0f5c71972561"},
		{"Debtors' Knell", "a9ff368b-5208-4ada-bb99-eccbf8eaea28"},
		{"Endless Obedience", "312a831a-5da9-4a22-9974-f2d90ae3eb75"},
		{"Fated Return", "0eeab568-9186-4813-87e7-9c1e6a7c76e7"},
		{"Gravespawn Sovereign", "4235c99b-50de-4190-8938-3ce5ec5c5248"},
		{"Grixis", "1aaa60e4-47a8-4255-8a09-5f00922ccf6d"},
		{"Ink-Eyes, Servant of Oni Avatar", "ea8a4fe4-d595-4d82-acb9-17f8734f3fe2"},
		{"My Undead Horde Awakens", "040e7562-239c-4186-93d1-d5f448244bab"},
		{"Necromantic Summons", "2f921740-de98-4276-8196-47a38a1e4591"},
		{"Pet Project", "9eb767ec-9770-4401-bc41-071a16187ed8"},
		{"Portal to Phyrexia", "301d1d8e-d3fc-4010-8b29-4724fa0b31cd"},
		{"Quest for the Necropolis", "407d9d09-3db6-49b0-9e80-4e1538156e44"},
		{"Rise from the Grave", "4e769107-0f32-4181-9e57-ffebc2228d3a"},
		{"Staff of Eden, Vault's Key", "c4fe63e7-bb4c-4aff-b74f-d385d0128def"},
		{"Teneb, the Harvester", "d41f0357-f1d6-45cc-b8ea-4efa41da1448"},
		{"The Cruelty of Gix", "2b5c62af-af5f-4beb-9688-19604ca46918"},
		{"Too Greedily, Too Deep", "af65bbf9-e328-4b8b-8caa-c6dff743867b"},
	}
	for _, r := range rows {
		s, ok := effects.Lookup(r.oracleID)
		if !ok {
			t.Errorf("%s: not in the catalog", r.name)
			continue
		}
		if s.Name != r.name {
			t.Errorf("%s: oracle id names %q", r.name, s.Name)
		}
		purposes := []game.Purpose{s.Purpose}
		for _, a := range s.Activated {
			purposes = append(purposes, a.Purpose)
		}
		for _, tr := range s.Triggered {
			purposes = append(purposes, tr.Purpose)
		}
		if !declaresReanimation(purposes) {
			t.Errorf("%s: no row declares Reanimates for its graveyard pick", r.name)
		}
	}
}

// TestOwnGraveyardReturnsDeclareReanimation is #6699's sweep of the bot's
// decks: a row that puts a card from its controller's graveyard onto the
// battlefield for good declares its pick with effects.Reanimates, so the
// bot prices what the card does when it comes back. Whip of Erebos (exiled
// at end of turn), Immortal Obligation (its owner's control), a clause built
// as it triggers (Marshal's Anthem) and the land returns are left out.
func TestOwnGraveyardReturnsDeclareReanimation(t *testing.T) {
	rows := []struct {
		name, oracleID string
		losesLife      bool
	}{
		{"Admiral Brass, Unsinkable", "4df179b4-7c6b-4e63-9d7d-62f4df377989", false},
		{"Artisan of Kozilek", "19409704-09c4-4a4b-a5a7-f95120b425db", false},
		{"Betor, Ancestor's Voice", "990b5e12-6e04-4832-9d64-87278f12cbda", false},
		{"Cauldron of Essence", "a2f8cde8-bf7b-4234-89f0-a95f9dc937e3", false},
		{"Mirko, Obsessive Theorist", "1692f19e-4906-4808-965f-5f0284004f55", false},
		{"Persist", "367d4cf2-270f-4236-af10-7d5e8ea8c9fe", false},
		{"Phyrexian Delver", "a13cbac0-4c76-4970-b61e-5f4e020ee95c", true},
		{"Queen's Bay Paladin", "60b18d94-8ae5-4508-b4db-18f92c2d39fd", true},
		{"Redemption Choir", "90c62b27-027a-44a3-8d21-3c62701b18a8", false},
		{"Reveillark", "1be13ede-98f8-497e-800c-03e5802932b3", false},
		{"Sheoldred, Whispering One", "9218b56d-aaec-482f-99e9-d95d227bfe25", false},
		{"The Night of the Doctor", "a9c1fa95-34a8-42ef-af2f-1394df23cad8", false},
		{"Vat of Rebirth", "10c31317-71e8-42e0-85e0-3e64bd0c3dd3", false},
	}
	for _, r := range rows {
		s, ok := effects.Lookup(r.oracleID)
		if !ok || s.Name != r.name {
			t.Errorf("%s: not in the catalog under %s", r.name, r.oracleID)
			continue
		}
		purposes := []game.Purpose{s.Purpose}
		for _, a := range s.Activated {
			purposes = append(purposes, a.Purpose)
		}
		loses := false
		for _, tr := range s.Triggered {
			purposes = append(purposes, tr.Purpose)
			loses = loses || tr.Purpose.LosesLifeTargetManaValue
		}
		if !declaresReanimation(purposes) {
			t.Errorf("%s: no row declares Reanimates for its graveyard pick", r.name)
		}
		if loses != r.losesLife {
			t.Errorf("%s: a trigger declares LosesLifeTargetManaValue = %v, want %v", r.name, loses, r.losesLife)
		}
	}
}

// TestEntersRemovalDeclared is #6699's half of #7040: the bot decks'
// creatures whose enters trigger destroys or exiles any creature say so on
// the card.
func TestEntersRemovalDeclared(t *testing.T) {
	for name, id := range map[string]string{
		"Amphin Mutineer":        "8910f79a-66c9-41b3-b55a-e3e651ae6f26",
		"Meteor Golem":           "d9f11aa1-9219-42a8-85a9-a8f204160706",
		"Noxious Gearhulk":       "a77b5be2-f361-4135-ba25-670a74d268ac",
		"Overseer of the Damned": "c1f085ce-5b52-45b3-aef0-f77f36b3da36",
		"Patron of the Vein":     "8dbc8fdb-36ce-4f30-b679-9c2029fcd9c6",
	} {
		s, ok := effects.Lookup(id)
		if !ok || s.Name != name || s.Purpose.EntersRemovesCreature != 1 {
			t.Errorf("%s: EntersRemovesCreature = %d (found %v), want 1", name, s.Purpose.EntersRemovesCreature, ok)
		}
	}
}

func declaresReanimation(ps []game.Purpose) bool {
	for _, p := range ps {
		if p.Targets == nil {
			continue
		}
		for _, e := range *p.Targets {
			if e.Reanimates {
				return true
			}
		}
	}
	return false
}
