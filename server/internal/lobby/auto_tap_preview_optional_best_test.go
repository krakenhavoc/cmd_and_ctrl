package lobby

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// auto_tap_preview_optional_best_test.go — #7760. Asked with
// ?optional_best=1, the preview reports how many times the auto-tapper
// can pay each optional cost with a mana part: the cost picker's hint,
// which used to offer a kicker the mana couldn't pay and a multikicker
// stepper up to its printed cap.
func TestAutoTapPreviewReportsTheOptionalCostsTheManaPays(t *testing.T) {
	const kicked = "test-lobby-optbest-kicker"
	const multi = "test-lobby-optbest-multikicker"
	prev := game.CatalogOptionalCosts
	game.CatalogOptionalCosts = func(id string) []game.AdditionalCost {
		switch id {
		case kicked:
			return []game.AdditionalCost{{Optional: true, Key: game.KickerKey, ManaCost: "{2}{R}", Label: "Kicker {2}{R}"}}
		case multi:
			return []game.AdditionalCost{
				{Optional: true, Key: game.MultikickerKey, ManaCost: "{1}", Repeat: 20, Label: "Multikicker {1}"},
				{Optional: true, Key: "test/energy", Energy: 1, Label: "Pay {E}"},
			}
		}
		if prev != nil {
			return prev(id)
		}
		return nil
	}
	t.Cleanup(func() { game.CatalogOptionalCosts = prev })

	f := newPreviewFixture(t)
	f.mainPhase()
	f.mountains(4)
	bolt := f.spawn(f.alice, game.ZoneHand, game.Card{
		Name: "Kicked Bolt", TypeLine: "Instant", ManaCost: "{1}{R}", OracleID: kicked,
	}, 1)[0]
	hydra := f.spawn(f.alice, game.ZoneHand, game.Card{
		Name: "Multikicked", TypeLine: "Sorcery", ManaCost: "{R}", OracleID: multi,
	}, 1)[0]
	pricey := f.spawn(f.alice, game.ZoneHand, game.Card{
		Name: "Out of Reach", TypeLine: "Sorcery", ManaCost: "{4}{R}", OracleID: multi,
	}, 1)[0]

	type entry struct {
		Index int `json:"index"`
		Best  int `json:"best"`
	}
	read := func(query string) ([]entry, bool) {
		t.Helper()
		resp := f.get("/games/" + f.gameID.String() + "/auto-tap-preview?" + query)
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: status %d", query, resp.StatusCode)
		}
		var body struct {
			OK           bool    `json:"ok"`
			OptionalBest []entry `json:"optional_best"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		return body.OptionalBest, body.OK
	}

	// {1}{R} kicked by {2}{R} is five mana; four Mountains pay the cast only.
	if got, ok := read("card=" + bolt.String() + "&optional_best=1"); !ok || len(got) != 1 || got[0] != (entry{0, 0}) {
		t.Errorf("{1}{R}, kicker {2}{R}, four Mountains: optional_best = %v (ok %v), want [{0 0}]", got, ok)
	}
	// {R} and multikicker {1}: three kicks, not twenty, and the energy
	// cost has no mana part, so it is not answered.
	if got, _ := read("card=" + hydra.String() + "&optional_best=1"); len(got) != 1 || got[0] != (entry{0, 3}) {
		t.Errorf("{R}, multikicker {1}, four Mountains: optional_best = %v, want [{0 3}]", got)
	}
	// Announced kicks don't count against their own row.
	if got, _ := read("card=" + hydra.String() + "&optional_costs=0,0&optional_best=1"); len(got) != 1 || got[0] != (entry{0, 3}) {
		t.Errorf("two kicks announced: optional_best = %v, want [{0 3}]", got)
	}
	// A cast that can't be paid at all answers nothing.
	if got, ok := read("card=" + pricey.String() + "&optional_best=1"); ok || len(got) != 0 {
		t.Errorf("{4}{R} from four Mountains: optional_best = %v (ok %v), want none", got, ok)
	}
	if got, _ := read("card=" + hydra.String()); len(got) != 0 {
		t.Errorf("not asked for: optional_best = %v, want absent", got)
	}
	resp := f.get("/games/" + f.gameID.String() + "/auto-tap-preview?card=" + hydra.String() + "&optional_best=maybe")
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("optional_best=maybe: status %d, want 400", resp.StatusCode)
	}
}
