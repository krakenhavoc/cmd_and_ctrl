package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answer_window_value_sorcery_test.go — #7193, passaudit7 (Standard 1v1):
// #7078's and #7167's shape on four more sorceries. An opponent's
// untargeted instant or sorcery that declares no answers reads as a
// possible wipe (untargetedSpellReaches, CR 115.10) and holds every
// saving row at the table. Overrun pumps only its caster's creatures, and
// Gruesome Fate, Bond of Agony and Decode Transmissions only draw and
// take life, so each declares `value`: only restrict and graveyard match
// it, as for any opponent's spell. In 600 Standard 1v1 games every one of
// the 14 Giant Growth stops under an opponent's Overrun was idle.
func TestAnswersNowLifeLossAndTeamPumpSorceriesAreValue(t *testing.T) {
	for _, c := range []game.Card{
		{Name: "Overrun", TypeLine: "Sorcery", ManaCost: "{2}{G}{G}{G}", OracleID: "204f9afe-c20b-4933-b5cd-aa572784762a"},
		{Name: "Gruesome Fate", TypeLine: "Sorcery", ManaCost: "{2}{B}", OracleID: "cf874feb-00fe-4e48-b57a-cf8b9855c057"},
		{Name: "Bond of Agony", TypeLine: "Sorcery", ManaCost: "{X}{B}", OracleID: "8e7bd5ae-005a-47d8-90bc-69f48cd8793d"},
		{Name: "Decode Transmissions", TypeLine: "Sorcery", ManaCost: "{2}{B}", OracleID: "42510758-6167-420b-bb70-65f914b7a259"},
	} {
		t.Run(c.Name, func(t *testing.T) {
			b := newKindBoard(t, 1, false)
			advanceTo(t, b.g, game.StepPrecombatMain)
			pushSpellAW(b.g, b.active, c)
			givePriority(b.g, b.seat)
			b.check(t, onSpell)
		})
	}
	// The same table under an undeclared untargeted sorcery still holds
	// every saving row: Boltwave stays that way on purpose (#7193), since
	// a prevent row answers damage to its player.
	t.Run("an undeclared untargeted sorcery", func(t *testing.T) {
		b := newKindBoard(t, 1, false)
		advanceTo(t, b.g, game.StepPrecombatMain)
		pushSpellAW(b.g, b.active, game.Card{Name: "Mystery Sorcery", TypeLine: "Sorcery", ManaCost: "{2}{B}"})
		givePriority(b.g, b.seat)
		b.check(t, saving|onSpell)
	})
}
