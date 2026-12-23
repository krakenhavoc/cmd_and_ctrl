package cards

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
)

// A card whose second half is named after an older card must not take that
// name, whichever loads first (#7509).
func TestAFaceNeverTakesARealCardsName(t *testing.T) {
	oldID, newID := uuid.New(), uuid.New()
	real := Card{ID: oldID, Name: "Reanimate", TypeLine: "Sorcery", Layout: "normal",
		SetType: "masters", ReleasedAt: "2020-01-01"}
	twoPart := Card{ID: newID, Name: "Grave Researcher // Reanimate",
		TypeLine: "Creature — Zombie // Sorcery", Layout: "prepare",
		SetType: "expansion", ReleasedAt: "2026-04-24",
		CardFaces: []CardFace{{Name: "Grave Researcher"}, {Name: "Reanimate"}}}

	check := func(t *testing.T, idx *Index) {
		t.Helper()
		for name, want := range map[string]uuid.UUID{
			"Reanimate": oldID, "Grave Researcher": newID, "Grave Researcher // Reanimate": newID,
		} {
			if got, ok := idx.FindByName(name); !ok || got.ID != want {
				t.Errorf("%q resolved to %q (found %v)", name, got.Name, ok)
			}
		}
	}
	for order, list := range map[string][]Card{
		"real card first": {real, twoPart},
		"two-part first":  {twoPart, real},
	} {
		t.Run("Put/"+order, func(t *testing.T) {
			idx := NewIndex()
			for _, c := range list {
				idx.Put(c)
			}
			check(t, idx)
		})
		t.Run("Load/"+order, func(t *testing.T) {
			raw, err := json.Marshal(list)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "dump.json")
			if err := os.WriteFile(path, raw, 0o600); err != nil {
				t.Fatal(err)
			}
			idx := NewIndex()
			if _, err := idx.Load(path); err != nil {
				t.Fatal(err)
			}
			check(t, idx)
		})
	}
}
