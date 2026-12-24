package lobby

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// auto_tap_preview_x_best_test.go — #7578. Asked with ?x_best=1, the
// preview reports the largest X the auto-tapper can pay for, the X
// picker's opening number: the cost's pips and {X} slots come off
// the mana, which the client's old count of untapped sources never knew.
func TestAutoTapPreviewReportsTheLargestPayableX(t *testing.T) {
	f := newPreviewFixture(t)
	f.mainPhase()
	f.mountains(5)
	fireball := f.spawn(f.alice, game.ZoneHand, game.Card{
		Name: "Plain X", TypeLine: "Sorcery", ManaCost: "{X}{R}",
	}, 1)[0]
	ballista := f.spawn(f.alice, game.ZoneHand, game.Card{
		Name: "Double X", TypeLine: "Artifact Creature — Construct", ManaCost: "{X}{X}",
	}, 1)[0]
	wave := f.spawn(f.alice, game.ZoneHand, game.Card{
		Name: "Green X", TypeLine: "Sorcery", ManaCost: "{X}{G}{G}{G}",
	}, 1)[0]
	flat := f.spawn(f.alice, game.ZoneHand, game.Card{
		Name: "No X", TypeLine: "Sorcery", ManaCost: "{2}{R}",
	}, 1)[0]

	read := func(query string) *int {
		t.Helper()
		resp := f.get("/games/" + f.gameID.String() + "/auto-tap-preview?" + query)
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: status %d", query, resp.StatusCode)
		}
		var body struct {
			XBest *int `json:"x_best"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		return body.XBest
	}
	if got := read("card=" + fireball.String() + "&x_best=1"); got == nil || *got != 4 {
		t.Errorf("{X}{R} from five Mountains: x_best = %v, want 4", got)
	}
	if got := read("card=" + ballista.String() + "&x=9&x_best=1"); got == nil || *got != 2 {
		t.Errorf("{X}{X} from five Mountains: x_best = %v, want 2 (whatever x is asked)", got)
	}
	if got := read("card=" + wave.String() + "&x_best=1"); got != nil {
		t.Errorf("{X}{G}{G}{G} with no green: x_best = %d, want absent", *got)
	}
	if got := read("card=" + flat.String() + "&x_best=1"); got != nil {
		t.Errorf("a cost with no {X}: x_best = %d, want absent", *got)
	}
	if got := read("card=" + fireball.String() + "&x=2"); got != nil {
		t.Errorf("not asked for: x_best = %d, want absent", *got)
	}
	resp := f.get("/games/" + f.gameID.String() + "/auto-tap-preview?card=" + fireball.String() + "&x_best=maybe")
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("x_best=maybe: status %d, want 400", resp.StatusCode)
	}
}
