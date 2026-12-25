package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answer_window_body_spell_test.go — #8171, pass50: an opponent's
// untargeted instant or sorcery that declares a body (Draws, Tutors,
// ExtraLandDrops, a life drain) but no answers read as a possible wipe
// (untargetedSpellReaches, CR 115.10) and held every saving row at the
// table: Carrion Feeder under Explore (seed 5500000, turn 2), Heroic
// Intervention under Exsanguinate (5502005, turn 6). When the card's text
// names no harm, only restrict and graveyard match it, as for a declared
// `value` spell.
func TestAnswersNowBodyOnlySpellIsValue(t *testing.T) {
	explore := game.Card{Name: "Explore", TypeLine: "Sorcery", ManaCost: "{1}{G}", OracleID: "b8f566ea-8283-4afa-9ac8-737e26419283"}
	tutor := game.Card{Name: "Demonic Tutor", TypeLine: "Sorcery", ManaCost: "{1}{B}", OracleID: "82004860-e589-4e38-8d61-8c0210e4ea39"}
	drain := game.Card{Name: "Exsanguinate", TypeLine: "Sorcery", ManaCost: "{X}{B}{B}", OracleID: "8164b1e8-3350-465e-8a17-75f57d326344"}
	explosion := game.Card{Name: "Ill-Timed Explosion", TypeLine: "Sorcery", ManaCost: "{2}{U}{R}", OracleID: "6e3b3a3f-e32f-4c72-a9fb-dd1e877876b6"}
	texts := map[string]string{
		explore.OracleID:   "You may play an additional land this turn.\nDraw a card.",
		tutor.OracleID:     "Search your library for a card, put that card into your hand, then shuffle.",
		drain.OracleID:     "Each opponent loses X life. You gain life equal to the life lost this way.",
		explosion.OracleID: "Draw two cards. Then you may discard two cards. When you do, Ill-Timed Explosion deals X damage to each creature, where X is the greatest mana value among cards discarded this way.",
	}
	run := func(t *testing.T, c game.Card, want game.Answers) {
		t.Helper()
		b := newKindBoard(t, 1, false)
		advanceTo(t, b.g, game.StepPrecombatMain)
		pushSpellAW(b.g, b.active, c)
		givePriority(b.g, b.seat)
		b.check(t, want)
	}
	for _, c := range []game.Card{explore, tutor, drain} {
		t.Run(c.Name, func(t *testing.T) {
			withOracleTexts(t, texts)
			run(t, c, onSpell)
		})
	}
	// Ill-Timed Explosion declares Draws too, but its text deals damage to
	// each creature: it still holds every saving row.
	t.Run("a body-only row whose text names harm", func(t *testing.T) {
		withOracleTexts(t, texts)
		run(t, explosion, saving|onSpell)
	})
	// Without readable text the body can't be trusted, as before.
	t.Run("a body-only row with no text", func(t *testing.T) {
		withOracleTexts(t, map[string]string{})
		run(t, explore, saving|onSpell)
	})
}
