package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// primordial_mist_payment_test.go — #8243. Primordial Mist's "Exile a
// face-down permanent you control face up: You may play that card this
// turn." saves only the face-down permanent it exiles, its payment.
// Declared `sac_outlet | protect | survive`, it matched removal aimed at
// any permanent of yours. pass52 saw it stop the seat under Beast Within,
// Swords to Plowshares and Unexplained Absence at face-up creatures (seed
// 5203003, turns 8–10). Declared `sac_outlet` alone, #7925's payment
// narrowing reads it.

const oraclePrimordialMistPM = "afc9e1d3-b012-49e9-8d22-89abbee03c22"

// mistBoard is surviveBoard plus Primordial Mist and a manifested
// creature of the seat's.
func mistBoard(t *testing.T) (g *game.Game, me, opp *game.Player, mist, bear, manifest uuid.UUID) {
	t.Helper()
	g, me, opp, _, bear, _, _ = surviveBoard(t)
	mist = battlefieldCard(g, me, game.Card{Name: "Primordial Mist", TypeLine: "Enchantment", OracleID: oraclePrimordialMistPM, ManaCost: "{4}{U}"})
	manifest = battlefieldCard(g, me, game.Card{Name: "Manifested", TypeLine: "Creature", FaceDown: true, FaceDownKind: game.FaceDownManifested, Power: 2, Toughness: 2})
	return g, me, opp, mist, bear, manifest
}

func mistVerdicts(t *testing.T, g *game.Game, me *game.Player, mist uuid.UUID) []string {
	t.Helper()
	givePriority(g, me)
	moves := legal.EnumerateFor(g, me.ID)
	got := movesFrom(moves, mist, legal.KindActivate)
	if len(got) == 0 {
		t.Fatalf("no Primordial Mist activation: %v", labels(moves))
	}
	out := make([]string, 0, len(got))
	for _, m := range got {
		out = append(out, verdictString(m.AnswersNow))
	}
	return out
}

func TestAnswersNowPrimordialMistAnswersOnlyForItsPayment(t *testing.T) {
	murder := game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oidMurderST}
	t.Run("a destroy at your face-up Bear", func(t *testing.T) {
		g, me, opp, mist, bear, _ := mistBoard(t)
		pushSpellAW(g, opp, murder, game.TargetRef{Kind: game.TargetCard, ID: bear})
		for _, v := range mistVerdicts(t, g, me, mist) {
			if v == "true" {
				t.Errorf("Primordial Mist under a destroy at a face-up creature: answers_now %s, want not true", v)
			}
		}
	})
	t.Run("a destroy at the face-down permanent it exiles", func(t *testing.T) {
		g, me, opp, mist, _, manifest := mistBoard(t)
		pushSpellAW(g, opp, murder, game.TargetRef{Kind: game.TargetCard, ID: manifest})
		for _, v := range mistVerdicts(t, g, me, mist) {
			if v != "true" {
				t.Errorf("Primordial Mist under a destroy at its own payment: answers_now %s, want true", v)
			}
		}
	})
	t.Run("a sweep", func(t *testing.T) {
		g, me, opp, mist, _, _ := mistBoard(t)
		pushSpellAW(g, opp, game.Card{Name: "Wrath of God", TypeLine: "Sorcery", ManaCost: "{2}{W}{W}", OracleID: oracleWrathOfGodAW})
		for _, v := range mistVerdicts(t, g, me, mist) {
			if v != "true" {
				t.Errorf("Primordial Mist under Wrath of God: answers_now %s, want true", v)
			}
		}
	})
}
