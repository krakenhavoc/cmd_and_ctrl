package lobby

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9407: the preview's `taps` is what a convoke cast's creatures may pay,
// for the client's picker, and is absent for a card without the keyword.
func TestAutoTapPreviewReportsTheTapShape(t *testing.T) {
	f, _ := lifeOwedBoard(t, 20, 2)
	stoke := f.spawn(f.alice, game.ZoneHand, game.Card{Name: "Stoke the Flames", TypeLine: "Instant", ManaCost: "{2}{R}{R}", OracleID: "2249001c-08d5-4c0a-86f8-d97519a39f37"}, 1)[0]
	deluge := f.spawn(f.alice, game.ZoneHand, game.Card{Name: "Toxic Deluge", TypeLine: "Sorcery", ManaCost: "{2}{B}", OracleID: lifeOwedToxicDelugeOracle}, 1)[0]
	var got, none struct {
		Taps *game.CastTapShape `json:"taps"`
	}
	f.previewInto(t, stoke, "", &got)
	if s := got.Taps; s == nil || s.Max != 4 || s.Generic != 2 || len(s.Symbols) != 2 || len(s.Symbols[0]) != 1 || s.Symbols[0][0] != "R" {
		t.Errorf("Stoke the Flames: taps = %+v, want 4 at most, 2 generic and {R}{R}", s)
	}
	f.previewInto(t, deluge, "", &none)
	if none.Taps != nil {
		t.Errorf("Toxic Deluge: taps = %+v, want none", none.Taps)
	}
}
