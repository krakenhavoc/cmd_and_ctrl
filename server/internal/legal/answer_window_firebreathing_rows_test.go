package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_firebreathing_rows_test.go — #7195: 73 firebreathing rows
// ("{cost}: This creature gets +N/+0 until end of turn.") declared `pump`
// with no Pump body, so smart auto-pass couldn't tell they raise only
// power (#7077) and #7194's narrowing to the row's own creature never
// applied. Each now declares Pump{Power: N}. This pins three of the real
// rows the way TestAnswersNowShivanDragonPumpAtHome pins Shivan Dragon's:
// no stop at an attack on you before blockers (power saves nothing there,
// CR 704.5f, 704.5g) or in your attack without it, a stop while it attacks.
func TestAnswersNowFirebreathingRowsMatchOnlyTheirOwnFight(t *testing.T) {
	for _, card := range []game.Card{
		{Name: "Inferno Titan", TypeLine: "Creature — Giant", ManaCost: "{4}{R}{R}",
			Power: 6, Toughness: 6, OracleID: "0ce47c8b-1e1f-463f-94f0-35ca00be89e6"},
		{Name: "Furnace Hellkite", TypeLine: "Artifact Creature — Dragon", ManaCost: "{6}{R}{R}",
			Power: 5, Toughness: 5, OracleID: "647980b2-088c-43a4-bdc4-5865f03a4fc4"},
		{Name: "Bold Impaler", TypeLine: "Creature — Vampire Knight", ManaCost: "{R}",
			Power: 1, Toughness: 2, OracleID: "374e6c1b-5a9a-4d3f-8bff-2f6bc0419391"},
	} {
		for _, tc := range []struct {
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
			t.Run(card.Name+"/"+tc.name, func(t *testing.T) {
				b := newKindBoard(t, tc.offset, false)
				lands(b.g, b.seat, "Mountain", "Mountain", 3)
				id := battlefieldCard(b.g, b.seat, card)
				tc.build(t, b, id)
				givePriority(b.g, b.seat)
				wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), card.Name, id, legal.KindActivate, verdict(tc.want))
			})
		}
	}
}
