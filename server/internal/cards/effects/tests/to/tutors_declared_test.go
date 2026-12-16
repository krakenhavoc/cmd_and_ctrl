package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// tutors_declared_test.go — the round 7 never-cast sweep (#3615). A
// spell whose resolution searches out a card to its controller's hand
// or library top declares Purpose.Tutors (ADR 0126 §6). Without it the
// heuristic priced the spell at its mana value, below the card it costs:
// in 144 all-heuristic games on decks dealt from the dump, Diabolic
// Intent was cast in 0 of 6 games it was offered in, Merchant Scroll in
// 1 of 7, Open the Armory in 1 of 5 and Grim Tutor in 3 of 10.
//
// Summoner's Pact is left out on purpose: a pact's upkeep cost loses the
// game when it cannot be paid, and the price of a tutor does not see it.
func TestPlainTutorSpellsDeclareTheirTutors(t *testing.T) {
	for _, tc := range []struct {
		oracleID, name string
		want           game.Purpose
	}{
		{"038519b9-bca8-4b27-b5ac-2409595469d0", "Diabolic Intent", game.Purpose{Tutors: 1}},
		{"e62f8d69-a559-4f13-a5c9-5fb750b4af2c", "Grim Tutor", game.Purpose{Tutors: 1}},
		{"86cebe2a-95e7-4f22-99cc-e805aeaf347e", "Merchant Scroll", game.Purpose{Tutors: 1}},
		{"2ecf7771-8061-4710-ad2e-80b092ae0b4b", "Open the Armory", game.Purpose{Tutors: 1}},
		{"57c9ff89-dd30-467b-bb3e-499eeea8cb94", "Idyllic Tutor", game.Purpose{Tutors: 1}},
		{"422e1869-134f-463d-9fa1-86b66a998b3e", "Fabricate", game.Purpose{Tutors: 1}},
		{"f02682f0-26c0-4032-9df3-273b6a45d0a8", "Solve the Equation", game.Purpose{Tutors: 1}},
		{"d9abda7e-6ca2-42ea-ab24-c542e57014f1", "Steelshaper's Gift", game.Purpose{Tutors: 1}},
		{"53cbc12d-e182-4cde-8967-9b2664daa817", "Demonic Collusion", game.Purpose{Tutors: 1}},
		{"712e3479-722c-40a1-9b61-d5bdde93042b", "Demonic Counsel", game.Purpose{Tutors: 1}},
		{"ee24bf27-484d-4e1c-998e-6a74e3d3f6c4", "Sylvan Scrying", game.Purpose{Tutors: 1}},
		{"a54f0869-94c8-42af-9080-166efb9486a4", "Gamble", game.Purpose{Tutors: 1, Discards: 1}},
		{"f1ea7dc5-01cb-4780-947c-08ea9324c52f", "Reckless Handling", game.Purpose{Tutors: 1, Discards: 1}},
		{"a5852994-d816-4e62-8a03-254223714544", "Final Parting", game.Purpose{Tutors: 1, SelfMillTutor: 1}},
		{"81d72511-88b4-45ec-a5a9-e722caf55577", "Mystical Teachings", game.Purpose{Tutors: 1, Answers: game.AnswerValue}},
		{"4acb6612-54e8-428d-acb6-c7259a5ad6a8", "Eladamri's Call", game.Purpose{Tutors: 1, Answers: game.AnswerValue}},
		{"c4f7cdb7-aef9-4ab8-995b-4e5180d47214", "Sarkhan's Triumph", game.Purpose{Tutors: 1, Answers: game.AnswerValue}},
		{"da422b3e-1092-47ad-97d6-a7a3ef060a53", "Scour for Scrap", game.Purpose{Tutors: 1, Answers: game.AnswerValue}},
		{"c5229c17-b7be-4b05-b683-f2277edc4849", "Enlightened Tutor", game.Purpose{Tutors: 1, Answers: game.AnswerValue}},
		{"e8863518-0bfa-49c3-8c6e-6c9116a81051", "Worldly Tutor", game.Purpose{Tutors: 1, Answers: game.AnswerValue}},
		{"fb81f95c-70f8-4eb7-8d15-15d0ae23ec03", "Mystical Tutor", game.Purpose{Tutors: 1, Answers: game.AnswerValue}},
		{"16cd0b90-f70c-4efa-b252-8de8784ef9a3", "Imperial Seal", game.Purpose{Tutors: 1}},
	} {
		spec, ok := effects.Lookup(tc.oracleID)
		if !ok || spec.Name != tc.name {
			t.Errorf("%s (%s) is not registered under that oracle ID (got %q)", tc.name, tc.oracleID, spec.Name)
			continue
		}
		got := spec.Purpose
		if got.Tutors != tc.want.Tutors || got.Discards != tc.want.Discards ||
			got.SelfMillTutor != tc.want.SelfMillTutor || got.Answers != tc.want.Answers {
			t.Errorf("%s declares tutors %d, discards %d, self-mill %d, answers %v; want %d, %d, %d, %v",
				tc.name, got.Tutors, got.Discards, got.SelfMillTutor, got.Answers,
				tc.want.Tutors, tc.want.Discards, tc.want.SelfMillTutor, tc.want.Answers)
		}
	}
}
