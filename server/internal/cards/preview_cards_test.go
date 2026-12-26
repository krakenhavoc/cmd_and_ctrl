package cards

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
)

// A preview (spoiled) card is in the Scryfall dump before its set is out:
// released_at in the future and every format "not_legal" until release.
// The card-data path keeps it like any other card, so a player can find it,
// import a deck with it and see its image, and a Casual table can seat it
// (#8363, Nauctis: The Sunken Realm). The records below are trimmed from
// the dump's own nau / nac rows.
func TestLoadKeepsPreviewCardsOfAnUnreleasedSet(t *testing.T) {
	const (
		lotusOracle    = "3424cd7f-4fe8-4ab5-8e24-fb2eb2478d1b"
		lotusID        = "11c17570-0000-4000-8000-000000000361"
		crucibleOracle = "33c722cf-b4bf-431f-aefd-ee96241a7fbf"
	)
	notLegal := `{"commander":"not_legal","standard":"not_legal","vintage":"not_legal"}`
	dump := `[
{"id":"` + lotusID + `","oracle_id":"` + lotusOracle + `","name":"Abyssal Lotus","set":"nau","set_name":"Nauctis: The Sunken Realm","set_type":"expansion","collector_number":"361","released_at":"2027-02-05","lang":"en","layout":"normal","type_line":"Artifact","games":["paper","mtgo","arena"],"digital":false,"legalities":` + notLegal + `,"image_uris":{"normal":"https://cards.scryfall.io/normal/front/1/1/11c17570.jpg"}},
{"id":"` + uuid.New().String() + `","oracle_id":"` + crucibleOracle + `","name":"Crucible of Worlds","set":"5dn","set_name":"Fifth Dawn","set_type":"expansion","collector_number":"112","released_at":"2004-06-04","lang":"en","layout":"normal","type_line":"Artifact","games":["paper","mtgo"],"legalities":{"commander":"legal","vintage":"legal"},"image_uris":{"normal":"https://cards.scryfall.io/normal/front/a/a/old.jpg"}},
{"id":"` + uuid.New().String() + `","oracle_id":"` + crucibleOracle + `","name":"Crucible of Worlds","set":"nac","set_name":"Nauctis Commander","set_type":"commander","collector_number":"345","released_at":"2027-02-05","lang":"en","layout":"normal","type_line":"Artifact","games":["paper","mtgo"],"legalities":{"commander":"legal","vintage":"legal"},"image_uris":{"normal":"https://cards.scryfall.io/normal/front/c/1/c1509ea.jpg"}}
]`
	path := filepath.Join(t.TempDir(), "default-cards.json")
	if err := os.WriteFile(path, []byte(dump), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	idx := NewIndex()
	if n, err := idx.Load(path); err != nil || n != 3 {
		t.Fatalf("Load = %d, %v; want all 3 records", n, err)
	}

	lotus, ok := idx.FindByName("Abyssal Lotus")
	if !ok {
		t.Fatal("a preview card does not resolve by name (deck import)")
	}
	if !lotus.Playable() || lotus.ReleasedAt != "2027-02-05" || lotus.Legalities["commander"] != "not_legal" {
		t.Errorf("preview card = playable %v, released %q, commander %q; want playable, 2027-02-05, not_legal",
			lotus.Playable(), lotus.ReleasedAt, lotus.Legalities["commander"])
	}
	if _, ok := idx.FindByOracleID(uuid.MustParse(lotusOracle)); !ok {
		t.Error("a preview card does not resolve by oracle id (the catalog)")
	}
	if got, ok := idx.Get(uuid.MustParse(lotusID)); !ok || got.ImageURIs["normal"] == "" {
		t.Errorf("a preview printing has no image: %+v, %v", got.ImageURIs, ok)
	}
	found := false
	for _, c := range idx.Search("abyssal", 10) {
		found = found || c.Name == "Abyssal Lotus"
	}
	if !found {
		t.Error("a preview card is not found by search")
	}

	// A reprint in the unreleased set keeps the card's legality: Scryfall's
	// legalities are the card's, not the printing's.
	crucible, ok := idx.FindByName("Crucible of Worlds")
	if !ok || crucible.Legalities["commander"] != "legal" {
		t.Errorf("Crucible of Worlds = %v, commander %q; want legal", ok, crucible.Legalities["commander"])
	}
}
