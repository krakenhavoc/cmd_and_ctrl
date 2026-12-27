package lobby

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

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

// #8888: convoke and delve fold {X} into the generic as they pay, so the
// preview's final cost had no {X} left and x_best went missing: Chord of
// Calling's and Logic Knot's X picker opened with no number.
func TestAutoTapPreviewReportsTheLargestXBesideConvokeAndDelve(t *testing.T) {
	const (
		chordOracle = "6789a170-f2c5-4fc0-8a45-2b2361e67410"
		knotOracle  = "b2da7acb-d80c-414c-9f7d-753a5d6ccad9"
	)
	f := newPreviewFixture(t)
	f.mainPhase()
	f.spawn(f.alice, game.ZoneBattlefield, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"}, 5)
	f.spawn(f.alice, game.ZoneBattlefield, game.Card{Name: "Island", TypeLine: "Basic Land — Island"}, 2)
	bears := f.spawn(f.alice, game.ZoneBattlefield, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Colors: []string{"G"}}, 2)
	dead := f.spawn(f.alice, game.ZoneGraveyard, game.Card{Name: "Dead", TypeLine: "Instant"}, 3)
	chord := f.spawn(f.alice, game.ZoneHand, game.Card{
		Name: "Chord of Calling", TypeLine: "Instant", ManaCost: "{X}{G}{G}{G}", OracleID: chordOracle,
	}, 1)[0]
	knot := f.spawn(f.alice, game.ZoneHand, game.Card{
		Name: "Logic Knot", TypeLine: "Instant", ManaCost: "{X}{U}{U}", OracleID: knotOracle,
	}, 1)[0]
	csv := func(ids []uuid.UUID) string {
		out := make([]string, len(ids))
		for i, id := range ids {
			out[i] = id.String()
		}
		return strings.Join(out, ",")
	}

	for _, tc := range []struct {
		name, query string
		want        int
	}{
		{"Chord, no creature chosen", "card=" + chord.String(), 4},
		{"Chord, two creatures chosen", "card=" + chord.String() + "&tap_ids=" + csv(bears), 6},
		{"Logic Knot, nothing exiled", "card=" + knot.String(), 5},
		{"Logic Knot, three cards exiled", "card=" + knot.String() + "&delve_ids=" + csv(dead), 8},
	} {
		resp := f.get("/games/" + f.gameID.String() + "/auto-tap-preview?" + tc.query + "&x_best=1")
		var body struct {
			XBest *int `json:"x_best"`
		}
		err := json.NewDecoder(resp.Body).Decode(&body)
		resp.Body.Close()
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: status %d, %v", tc.name, resp.StatusCode, err)
		}
		if body.XBest == nil {
			t.Errorf("%s: x_best is absent, want %d", tc.name, tc.want)
		} else if *body.XBest != tc.want {
			t.Errorf("%s: x_best = %d, want %d", tc.name, *body.XBest, tc.want)
		}
	}
}
