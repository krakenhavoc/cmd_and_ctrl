package testsp

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// put_creature_rows_test.go pins the activated rows that put an untapped
// creature onto the battlefield at instant speed: each is a blocker, and so
// `makes_blocker` (ADR 0142, sweep ruling 7), never `value`, which would
// auto-pass its player while they are attacked (#9104).
func TestRowsThatPutACreatureOntoTheBattlefieldMakeABlocker(t *testing.T) {
	for _, r := range []struct{ name, oracleID string }{
		{"Aether Vial", "fc148e1e-dff0-448e-9f16-625341754356"},
		{"Bag of Tricks", "f14ce7d7-6cfa-4f88-a381-d6e912c18b5d"},
		{"Bilbo, Birthday Celebrant", "5789520c-e4b2-44b2-b756-3f6b468dc55b"},
		{"Call of the Wild", "882ee72e-2149-4778-a81c-8bf09beb5d66"},
		{"Cold Storage", "e23bf6bd-bc97-425d-902a-c6b606e82b65"},
		{"Copper Gnomes", "4fd6d9af-4d53-4e10-bc23-672454803099"},
		{"Derevi, Empyrial Tactician", "afa49a09-146f-4439-850e-dd1938c93cef"},
		{"Druidic Satchel", "75a4ddf5-1b3c-4dde-a6e4-4346e46cebf1"},
		{"Endless Sands", "c4033d97-769f-4811-8b11-f85b8817b7a2"},
		{"Grenzo, Dungeon Warden", "a374f99e-6443-486c-8026-8eba4c7e6ad7"},
		{"Grimoire of the Dead", "922c6e1b-abcf-40e0-847e-9ebb7d0b6fd4"},
		{"Kenessos, Priest of Thassa", "45b3a028-5705-4dc8-bfab-04bb5e01eea6"},
		{"Kinnan, Bonder Prodigy", "8d11aa49-d4cd-48b1-aa0f-8548fa733416"},
		{"Knights' Charge", "b4014b7c-aa1d-4feb-ab7a-4921ad150f9a"},
		{"Loot, Exuberant Explorer", "f6476884-f73f-465f-8e7f-ea312a5b306d"},
		{"Mayael the Anima", "7f546d54-584d-4bec-8fbb-1ea2f8ab277e"},
		{"Mercadian Lift", "88c3bb73-c765-4e1c-b4b9-97eaab02182f"},
		{"Metathran Aerostat", "093daf01-d83b-4d49-a6b3-ec9a799b9582"},
		{"Mindwrack Liege", "c24b3135-5f23-461c-9e57-de747ca8978a"},
		{"Monster Manual", "6d4e7943-1fdf-4085-8af0-658badbd0cb8"},
		{"Myr Turbine", "b9043dcd-234f-4144-80db-1cb903c009ea"},
		{"Northampton Farm", "e05f1a43-16ce-4e88-b0ad-2202efb25516"},
		{"Oviya, Automech Artisan", "b01649b8-b0b5-4cf6-aea7-291f3407859e"},
		{"Riptide Shapeshifter", "49f292ab-0533-436b-a309-8bc795b66e5c"},
		{"Shilgengar, Sire of Famine", "71ac4d8c-5b58-4ea8-996b-f0289717c4bb"},
		{"Sisters of Stone Death", "38e64b15-47c0-4453-a51e-a53c1aebc8d0"},
		{"Tatsumasa, the Dragon's Fang", "ab739c7e-246a-45ac-bbec-ba44d044dd03"},
		{"Timmy, Power Gamer", "c32f282f-c9c6-48f2-b226-f0f9e851c69c"},
		{"Tomb of the Dusk Rose", "a656ad7f-133f-4d93-919a-43bcf1f815f3#1"},
		{"Triassic Egg", "4f27abe8-3e98-4bb8-afdb-e4b718d83032"},
		{"Vivien's Arkbow", "efe3204d-2013-47a1-ad68-adfbb2d0be8f"},
		{"Yisan, the Wanderer Bard", "7f4b0233-a2b0-41a2-8448-2df1f845148c"},
		{"Zoologist", "878e4e3b-c546-4174-906e-6fe8e64d9d41"},
		{"Chief Montgomery Scott", "07f9c121-8a12-4f28-ae89-ec71f073b9ba"},
	} {
		spec, ok := effects.Lookup(r.oracleID)
		if !ok {
			t.Errorf("%s: not in the catalog", r.name)
			continue
		}
		if spec.Name != r.name {
			t.Errorf("%s: the oracle ID is %s's", r.name, spec.Name)
		}
		found := false
		for _, ab := range spec.Activated {
			found = found || ab.Purpose.Answers.Has(game.AnswerMakesBlocker)
		}
		if !found {
			t.Errorf("%s: no activated row declares makes_blocker", r.name)
		}
	}
}
