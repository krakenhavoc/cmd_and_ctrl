package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_power_rows_test.go — #7277, passaudit9: #7195 gave 73
// firebreathing rows a Pump{Power: N} body, so #7194's narrowing (a pump
// that raises only its own creature's power matches only while that
// creature fights) reads them. Rows of the same shape written with
// ThisGetsUntilEndOfTurn(N, 0) or a BoostUntilEOT of the source, or under
// an activation limit (Vampire Bats, Pit Imp, Blazing Rootwalla), were left
// with a bare `pump` and kept stopping the player for every combat of any
// creature of theirs. Each now declares the body. This pins four of them
// as the firebreathing test pins its rows.
func TestAnswersNowPowerOnlySelfRowsMatchOnlyTheirOwnFight(t *testing.T) {
	for _, tc := range []struct {
		card game.Card
		land string
	}{
		{game.Card{Name: "Vampire Bats", TypeLine: "Creature — Bat", ManaCost: "{B}",
			Power: 0, Toughness: 1, OracleID: "da66f1db-0fde-4112-ae8e-0e63fc686835"}, "Swamp"},
		{game.Card{Name: "Spitting Drake", TypeLine: "Creature — Drake", ManaCost: "{3}{R}",
			Power: 2, Toughness: 2, OracleID: "bfbc12ec-ecc0-4e23-a9d1-d13babd99a46"}, "Mountain"},
		{game.Card{Name: "Stormcloud Djinn", TypeLine: "Creature — Djinn", ManaCost: "{4}{U}",
			Power: 3, Toughness: 3, OracleID: "e0209690-71f1-41f3-860a-a0737edaf1f9"}, "Mountain"},
		{game.Card{Name: "Vaevictis Asmadi", TypeLine: "Legendary Creature — Elder Dragon", ManaCost: "{2}{B}{R}{G}",
			Power: 7, Toughness: 7, OracleID: "4d2cc2a8-e08a-420a-8922-c63e39129e23"}, "Swamp"},
	} {
		for _, step := range []struct {
			name   string
			offset int
			build  func(t *testing.T, b *kindBoard, id uuid.UUID)
			want   bool
		}{
			{"an attack on you, before blockers", 1, func(t *testing.T, b *kindBoard, _ uuid.UUID) {
				b.attack(t, battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3)), b.seat.ID)
			}, false},
			{"your attack without it", 0, func(t *testing.T, b *kindBoard, _ uuid.UUID) {
				b.attack(t, b.bear, b.other.ID)
			}, false},
			{"your attack with it", 0, func(t *testing.T, b *kindBoard, id uuid.UUID) {
				b.attack(t, id, b.other.ID)
			}, true},
		} {
			t.Run(tc.card.Name+"/"+step.name, func(t *testing.T) {
				b := newKindBoard(t, step.offset, false)
				lands(b.g, b.seat, tc.land, tc.land, 3)
				id := battlefieldCard(b.g, b.seat, tc.card)
				step.build(t, b, id)
				givePriority(b.g, b.seat)
				wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), tc.card.Name, id, legal.KindActivate, verdict(step.want))
			})
		}
	}
}
