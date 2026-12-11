package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answers_spells_spotcheck_test.go — ADR 0009's amendment of 2026-10-30
// (#4734): the review of #6528's judgement calls. A `value` cast does not
// stop smart autopass on an opponent's spell, so a card declared `value`
// that can answer one passes a window it could use. These were: a creature
// put onto the battlefield untapped (Collected Company, Fated Return; sweep
// ruling 7), a pump (When We Were Young, Ambitious Assault), removal
// (Summary Dismissal, Practiced Tactics, Parting Gust), graveyard hate
// (Honor the Fallen, Krosan Reclamation) and an untap (Infuse, Jolt; sweep
// ruling 14). Night and Start, the instant halves of Night // Day and
// Start // Finish, declared nothing while their other halves did, and
// Tawnos Endures exiles any creature, so it also removes. Reckless
// Abandon's sac_outlet was written inside effects.WithRiders, which
// dropped it until #4734 made WithRiders carry Answers. Sudden Spoiling
// (remove|restrict) and Illusionist's Gambit (prevent|combat_grant) were
// reviewed and stand.

// TestSpotCheckedDeclarations pins every spec of the batch.
func TestSpotCheckedDeclarations(t *testing.T) {
	for _, r := range []struct {
		oracleID, name string
		want           game.Answers
	}{
		{"15692698-ef57-4672-bf76-5fe4a00c693a", "Aethermage's Touch", game.AnswerMakesBlocker},
		{"3fb399fa-123f-448e-a473-573a1fab2c78", "Ambitious Assault", game.AnswerPump},
		{"a6436330-f35a-4d31-9230-03e0c62f9e7e", "Calamity's Wake", game.AnswerRestrict | game.AnswerGraveyard},
		{"0bbcb563-09b3-499d-a9cc-3a6d7501dd81", "Collected Company", game.AnswerMakesBlocker},
		{"dda8bf18-9396-45e6-829c-8691f49f7290", "Dramatic Entrance", game.AnswerMakesBlocker},
		{"2ee08dcd-5558-45be-b619-8a550f3865ad", "Experimental Augury", game.AnswerPump},
		{"0eeab568-9186-4813-87e7-9c1e6a7c76e7", "Fated Return", game.AnswerMakesBlocker},
		{"c019ed4d-33a3-48be-a38e-93e5d6161b1f", "Force of Rage", game.AnswerMakesBlocker},
		{"3be6e78f-f9ec-4bf4-b70f-40ba677aaa48", "Fresh Meat", game.AnswerMakesBlocker},
		{"db557d5e-eecd-4891-90fa-c5bcb8532015", "Honor the Fallen", game.AnswerGraveyard},
		{"fa2a275a-a28b-45cd-b8ca-a93247ff59bc", "Illicit Masquerade", game.AnswerSurvive},
		{"6035303e-22b3-4b64-8160-1f46ae3dad55", "Infuse", game.AnswerCombatGrant},
		{"eedb1527-548a-435a-a3e1-8ad7d9d6d8a9", "Intrude on the Mind", game.AnswerMakesBlocker},
		{"13f69c70-dc93-4983-b649-d91b22633eb9", "Jolt", game.AnswerRestrict | game.AnswerCombatGrant},
		{"e69252a6-8c27-4af9-8cbe-11eb416a6a46", "Krosan Reclamation", game.AnswerGraveyard},
		{"36b67014-0507-4976-ad52-a2a36676197d", "Memory Plunder", game.AnswerRemove},
		{"75e9ac31-5993-4039-93b2-9380ced2499a", "Memory's Journey", game.AnswerGraveyard},
		{"cb32ab3e-ef76-4afb-959f-f8cc2d18416e", "Night", game.AnswerRemove},
		{"367bb252-41e1-4f98-9d22-442dd332cccf", "Parting Gust", game.AnswerSurvive | game.AnswerRemove},
		{"3098626a-b786-4f54-83df-51833729c1ec", "Polymorphous Rush", game.AnswerPump},
		{"612c9079-adae-4fe5-9a72-8efc09ddfe5c", "Practiced Tactics", game.AnswerRemove},
		{"9d612686-2d7f-49a3-b9c4-1e99a30134f6", "Rally the Ancestors", game.AnswerMakesBlocker},
		{"acd81d2c-e438-44db-86eb-32fc9cb3fd8f", "Rampaging Growth", game.AnswerMakesBlocker},
		{"f24d5187-0f80-4528-bf44-03ae146f3551", "Reckless Abandon", game.AnswerRemove | game.AnswerSacOutlet},
		{"15cef63b-903e-4f1b-a128-e59157e07c36", "Second Sunrise", game.AnswerMakesBlocker},
		{"4ae2750e-3650-42df-a539-ea4cb72fa136", "Start", game.AnswerMakesBlocker},
		{"9013214f-c066-4a09-871f-e9f8396f38a4", "Stream of Consciousness", game.AnswerGraveyard},
		{"f69d65e0-4d8a-4e27-b4dd-dd8c50acb8eb", "Summary Dismissal", game.AnswerRemove},
		{"6be1555e-6af9-400c-88b0-81e2be4429df", "Tawnos Endures", game.AnswerProtect | game.AnswerRemove},
		{"53807ded-5bbb-44a1-9c22-ffdd4b8523e0", "Warm Welcome", game.AnswerMakesBlocker},
		{"1f27aa69-d17e-4f1f-9aba-cee205036f93", "When We Were Young", game.AnswerPump},
	} {
		if got := declaredAnswersOf(t, r.oracleID, r.name); got != r.want {
			t.Errorf("%s (%s) declares %s, want %s", r.name, r.oracleID, got, r.want)
		}
	}
}
