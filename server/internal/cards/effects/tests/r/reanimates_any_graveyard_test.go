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
