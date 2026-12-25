package testsst

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// storm_purpose_test.go — #8330: a spell's storm crosses as
// Purpose.Storm, read off its rows (effects.Storm), never declared, so the
// bot's turn plan can cast it after the spells it copies for.
func TestStormSpellsCarryTheirStormCount(t *testing.T) {
	for oracle, want := range map[string]int{
		effectstest.GrapeshotOracle:            1, // Grapeshot
		"8629fdef-dbbe-4a97-a7e1-6b1646f4ca0b": 1, // Elemental Eruption
		"dd397a32-06b0-4530-b075-412e2881aa53": 0, // Flow of Ideas: no storm
	} {
		p := game.CardPurposeOf(game.Card{OracleID: oracle})
		if p.Storm != want {
			t.Errorf("%s: Purpose.Storm %d, want %d", oracle, p.Storm, want)
		}
	}
}

// Storm alone is not a priced purpose: a storm spell that declares
// nothing else keeps the cast's proxy price.
func TestStormAloneIsNotPriced(t *testing.T) {
	if (&protocol.PurposeView{Storm: 1}).Priced() {
		t.Error("a purpose with storm alone reports Priced")
	}
}
