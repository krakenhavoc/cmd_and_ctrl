package cards

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
)

// A deck list's "Reanimate" loaded as Grave Researcher // Reanimate, a
// newer expansion printing whose second face shares the name, and the deck
// was refused for two Grave Researchers. The card's own name wins in either
// order, through Put and Load alike.
func TestACardsOwnNameBeatsAnotherCardsFace(t *testing.T) {
	card := Card{ID: uuid.New(), OracleID: uuid.New(), Name: "Reanimate", Layout: "normal", SetType: "commander", TypeLine: "Sorcery", ReleasedAt: "2024-09-27"}
	prepare := Card{
		ID: uuid.New(), OracleID: uuid.New(), Name: "Grave Researcher // Reanimate", Layout: "prepare", SetType: "expansion", ReleasedAt: "2026-04-24",
		TypeLine: "Creature — Troll Warlock // Sorcery", CardFaces: []CardFace{{Name: "Grave Researcher"}, {Name: "Reanimate"}},
	}
	// A token never takes a playable card's face name.
	token := Card{ID: uuid.New(), OracleID: uuid.New(), Name: "Grave Researcher", Layout: "token", SetType: "token", TypeLine: "Token Creature — Troll"}

	put := func(t *testing.T, cs []Card) *Index {
		idx := NewIndex()
		for _, c := range cs {
			idx.Put(c)
		}
		return idx
	}
	load := func(t *testing.T, cs []Card) *Index {
		b, err := json.Marshal(cs)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "dump.json")
		if err := os.WriteFile(path, b, 0o600); err != nil {
			t.Fatal(err)
		}
		idx := NewIndex()
		if _, err := idx.Load(path); err != nil {
			t.Fatal(err)
		}
		return idx
	}
	for how, build := range map[string]func(*testing.T, []Card) *Index{"Put": put, "Load": load} {
		for order, cs := range map[string][]Card{
			"card first": {card, prepare, token},
			"face first": {prepare, token, card},
		} {
			t.Run(how+"/"+order, func(t *testing.T) {
				idx := build(t, cs)
				for name, want := range map[string]uuid.UUID{
					"Reanimate":                     card.ID,
					"Grave Researcher":              prepare.ID,
					"Grave Researcher // Reanimate": prepare.ID,
				} {
					if got, ok := idx.FindByName(name); !ok || got.ID != want {
						t.Errorf("%q resolved to %q", name, got.Name)
					}
				}
			})
		}
	}
}
