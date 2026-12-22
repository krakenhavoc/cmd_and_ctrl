package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_sacrifice_counter_rows_test.go — #7262. #7227 gave the
// adapt and monstrosity rows a SourceCounters body, so selfCountersPump
// narrows their `pump` to their own creature's fight. The rows that put a
// +1/+1 counter on their own creature for a sacrifice or a discard
// (Carrion Feeder, Bartolomé del Presidio, Scarland Thrinax, Arcbound
// Ravager, Psychic Frog and nine more) still declared a bare `pump`, which
// matched whenever any creature of the seat's attacked or blocked. Each
// now declares its counters. A row that is also a sacrifice outlet keeps
// `sac_outlet`, which matches where it did.
func TestAnswersNowSacrificeCounterRowsMatchOnlyTheirOwnFight(t *testing.T) {
	murder := game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder}
	for _, card := range []game.Card{
		{Name: "Carrion Feeder", TypeLine: "Creature — Zombie", ManaCost: "{B}",
			Power: 1, Toughness: 1, OracleID: "a1cc5e37-b09a-4b7f-afd5-77c1c35aa425"},
		{Name: "Bartolomé del Presidio", TypeLine: "Legendary Creature — Vampire Knight", ManaCost: "{W}{B}",
			Power: 2, Toughness: 1, OracleID: "f47e4c56-0a0b-422d-bf3d-7a20ee289f15"},
		{Name: "Scarland Thrinax", TypeLine: "Creature — Lizard", ManaCost: "{B}{R}{G}",
			Power: 2, Toughness: 2, OracleID: "1a185f90-69eb-496b-8e38-8dcf241a84a4"},
		{Name: "Arcbound Ravager", TypeLine: "Artifact Creature — Beast", ManaCost: "{2}",
			Power: 1, Toughness: 1, OracleID: "62e7e7b1-9887-4d15-b0e5-a8ddc711bd88"},
		{Name: "Psychic Frog", TypeLine: "Creature — Frog", ManaCost: "{U}{B}",
			Power: 1, Toughness: 2, OracleID: "e157ad1e-be35-47f3-92db-01799f8fb6a5"},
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
			{"your attack without it, after blocks", 0, func(t *testing.T, b *kindBoard, _ uuid.UUID) {
				b.attack(t, b.bear, b.other.ID)
				b.toBlockers(t, nil, b.other)
			}, false},
			{"your attack with it", 0, func(t *testing.T, b *kindBoard, id uuid.UUID) {
				b.attack(t, id, b.other.ID)
			}, true},
			{"an opponent's Murder on it", 1, func(t *testing.T, b *kindBoard, id uuid.UUID) {
				advanceTo(t, b.g, game.StepPrecombatMain)
				pushSpellAW(b.g, b.active, murder, game.TargetRef{Kind: game.TargetCard, ID: id})
			}, true},
		} {
			t.Run(card.Name+"/"+tc.name, func(t *testing.T) {
				b := newKindBoard(t, tc.offset, false)
				id := battlefieldCard(b.g, b.seat, card)
				// Something to give up: an artifact for Arcbound Ravager,
				// a card in hand for Psychic Frog (the bear is the
				// creature).
				battlefieldCard(b.g, b.seat, game.Card{Name: "Spare Relic", TypeLine: "Artifact", ManaCost: "{1}"})
				handCard(b.seat, game.Card{Name: "Spare Card", TypeLine: "Sorcery", ManaCost: "{9}"})
				tc.build(t, b, id)
				givePriority(b.g, b.seat)
				wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), card.Name, id, legal.KindActivate, verdict(tc.want))
			})
		}
	}
}
