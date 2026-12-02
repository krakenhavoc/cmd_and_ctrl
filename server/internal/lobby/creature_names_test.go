package lobby

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// creature_names_test.go — #6097: the search behind a "choose a creature
// card name" prompt answers the seat that owes the prompt, with creature
// card names from the database, and nothing else.

type lobbyCreatureNames []string

func (f lobbyCreatureNames) CreatureCardName(name string) (string, bool) {
	for _, n := range f {
		if strings.EqualFold(n, strings.TrimSpace(name)) {
			return n, true
		}
	}
	return "", false
}

func (f lobbyCreatureNames) SearchCreatureCardNames(q string, limit int) []string {
	var out []string
	for _, n := range f {
		if strings.Contains(strings.ToLower(n), strings.ToLower(q)) && len(out) < limit {
			out = append(out, n)
		}
	}
	return out
}

func TestCreatureNameSearchAnswersTheChooser(t *testing.T) {
	prev := game.CreatureCardNames
	game.CreatureCardNames = lobbyCreatureNames{"Grizzly Bears", "Runeclaw Bear", "Serra Angel"}
	t.Cleanup(func() { game.CreatureCardNames = prev })

	f := newPreviewFixture(t)
	g, err := f.lobby.LookupGame(f.gameID)
	if err != nil {
		t.Fatal(err)
	}
	var plainID, creatureID uuid.UUID
	g.WithWriteLock(func() {
		plainID = g.QueueCardNamePromptForEffect(game.CardNamePrompt{Chooser: f.alice, Reason: "Pithing Needle"})
		creatureID = g.QueueCardNamePromptForEffect(game.CardNamePrompt{
			Chooser: f.alice, Reason: "Psychic Paper", CreatureCardName: true,
		})
	})
	if plainID == uuid.Nil || creatureID == uuid.Nil {
		t.Fatal("no prompt queued")
	}

	base := "/games/" + f.gameID.String() + "/creature-names"
	resp := f.get(base + "?choice=" + creatureID.String() + "&q=bear")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		Names []string `json:"names"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if len(body.Names) != 2 || body.Names[0] != "Grizzly Bears" || body.Names[1] != "Runeclaw Bear" {
		t.Errorf("names %v, want the two Bears", body.Names)
	}

	for path, want := range map[string]int{
		// A card-name prompt with no vocabulary has nothing to search.
		base + "?choice=" + plainID.String() + "&q=bear": http.StatusNotFound,
		base + "?choice=" + uuid.NewString() + "&q=bear": http.StatusNotFound,
		base + "?choice=nope&q=bear":                     http.StatusBadRequest,
	} {
		r := f.get(path)
		r.Body.Close()
		if r.StatusCode != want {
			t.Errorf("GET %s: status %d, want %d", path, r.StatusCode, want)
		}
	}
}
