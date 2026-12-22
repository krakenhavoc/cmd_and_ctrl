package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_adapt_two_rows_test.go — #7227's follow-up: #7227 gave the
// 19 rows that call effects.AdaptN a SourceCounters body, so
// selfCountersPump narrows them to their own creature's fight. Five more
// adapt rows go through effects.AdaptTwo ("Adapt 2") and were left with a
// bare `pump`, which still matched wherever any creature of the seat's
// fights: Cursed Wombat, Emperor of Bones, Evolution Witness, Temperamental
// Oozewagg and Hydra Trainer. Each now declares SourceCounters: 2. This
// pins them the way TestAnswersNowBenthicBiomancerAdaptAtHome pins the
// Biomancer.
func TestAnswersNowAdaptTwoRowsMatchOnlyTheirOwnFight(t *testing.T) {
	for _, card := range []game.Card{
		{Name: "Cursed Wombat", TypeLine: "Creature — Nightmare Wombat", ManaCost: "{B}{G}",
			Power: 2, Toughness: 3, OracleID: "fd077d1a-f395-41c2-b1df-dd5e2f723abf"},
		{Name: "Emperor of Bones", TypeLine: "Creature — Skeleton Noble", ManaCost: "{1}{B}",
			Power: 2, Toughness: 2, OracleID: "cb70a360-898e-443a-b053-38e35ea2baa2"},
		{Name: "Evolution Witness", TypeLine: "Creature — Elf Shaman Mutant", ManaCost: "{2}{G}",
			Power: 2, Toughness: 2, OracleID: "0e07f1af-5ff6-4da5-8683-aea4cc390975"},
		{Name: "Temperamental Oozewagg", TypeLine: "Creature — Ooze Brushwagg", ManaCost: "{3}{G}",
			Power: 4, Toughness: 4, OracleID: "07b0b2ad-4364-4a8d-94d5-8bf984b23d05"},
		{Name: "Hydra Trainer", TypeLine: "Creature — Human Warrior", ManaCost: "{1}{G}",
			Power: 1, Toughness: 1, OracleID: "c428cbe2-17fd-4bd2-9810-de2561519f14"},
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
				lands(b.g, b.seat, "Swamp", "Swamp", 2)
				lands(b.g, b.seat, "Forest", "Forest", 3)
				id := battlefieldCard(b.g, b.seat, card)
				tc.build(t, b, id)
				givePriority(b.g, b.seat)
				wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), card.Name, id, legal.KindActivate, verdict(tc.want))
			})
		}
	}
}
