package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answer_window_survive_sweep_test.go is #7704: an opponent's sweep
// matched `survive` whatever it did, so Selfless Spirit stopped you under a
// Farewell that exiles your creatures. Indestructible and regeneration save
// nothing from an exile, a bounce, a toughness cut to 0 or a sacrifice
// (CR 702.12b, 701.19a, 704.5f), so a sweep whose every declared How is one
// of those matches the saving kinds except `survive`.

const (
	oracleFarewellSS       = "4eb813fd-2d5a-4b02-8193-662681ef4e7d"
	oracleDamnationSS      = "d57a8f0b-7989-4db5-8756-6f2690097252"
	oracleToxicDelugeSS    = "afaef788-34d1-460b-b884-9d7ae6ddeb18"
	oracleEvacuationSS     = "fdd94383-b573-439a-8e1c-925af887c5a6"
	oracleAustereCommandSS = "09cc8709-fe10-472a-b05c-e89f3523018d"
)

func TestAnswersNowSurviveReadsWhatASweepDoes(t *testing.T) {
	saving := game.AnswerProtect | game.AnswerSurvive | game.AnswerPump | game.AnswerPrevent | game.AnswerSacOutlet
	spell := func(name, typeLine, cost, oracle string, modes ...int) func(b *kindBoard) {
		return func(b *kindBoard) {
			id := pushSpellAW(b.g, b.active, game.Card{Name: name, TypeLine: typeLine, ManaCost: cost, OracleID: oracle})
			if len(modes) > 0 {
				b.g.WithWriteLock(func() { b.g.StackMeta[id].Modes = modes })
			}
		}
	}
	cases := []struct {
		name string
		push func(b *kindBoard)
		want game.Answers
	}{
		{"Farewell exiling creatures", spell("Farewell", "Sorcery", "{4}{W}{W}", oracleFarewellSS, 1), saving &^ game.AnswerSurvive},
		{"Farewell exiling artifacts, creatures and enchantments", spell("Farewell", "Sorcery", "{4}{W}{W}", oracleFarewellSS, 0, 1, 2), saving &^ game.AnswerSurvive},
		{"Toxic Deluge's -X/-X", spell("Toxic Deluge", "Sorcery", "{2}{B}", oracleToxicDelugeSS), saving &^ game.AnswerSurvive},
		{"Evacuation's bounce", spell("Evacuation", "Instant", "{3}{U}{U}", oracleEvacuationSS), saving &^ game.AnswerSurvive},
		// Unchanged: a destroy keeps survive.
		{"Damnation", spell("Damnation", "Sorcery", "{2}{B}{B}", oracleDamnationSS), saving},
		{"Austere Command destroying creatures", spell("Austere Command", "Sorcery", "{4}{W}{W}", oracleAustereCommandSS, 2, 3), saving},
		// Unchanged: a chosen mode that declares no sweep keeps it.
		{"Farewell exiling creatures and graveyards", spell("Farewell", "Sorcery", "{4}{W}{W}", oracleFarewellSS, 1, 3), saving},
		// Unchanged: an undeclared untargeted sorcery could be anything.
		{"an undeclared untargeted sorcery", spell("Mystery", "Sorcery", "{3}", ""), saving},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, 1, false)
			advanceTo(t, b.g, game.StepPrecombatMain)
			tc.push(b)
			givePriority(b.g, b.seat)
			// restrict and graveyard match any opponent's spell.
			b.check(t, tc.want|game.AnswerRestrict|game.AnswerGraveyard)
		})
	}
}
