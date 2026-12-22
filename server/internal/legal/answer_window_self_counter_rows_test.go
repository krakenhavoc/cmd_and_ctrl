package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_self_counter_rows_test.go — #7227's second follow-up.
// #7227 (feat/pass10-1, feat/pass11-1) gave the adapt and monstrosity rows
// a SourceCounters body, so selfCountersPump narrows their `pump` to their
// own creature's fight. Rows that print "Put a +1/+1 counter on this
// creature" outright have the same shape (selfCountersPump's own comment
// names them) and were left with a bare `pump`, which matched whenever
// any creature of the seat's attacked or blocked: Walking Ballista (in
// 12 arena decks), Fire Sages, Verdant Automaton, Jungle Delver,
// Sledding Otter-Penguin and 22 more. Each now declares its counters.
func TestAnswersNowSelfCounterRowsMatchOnlyTheirOwnFight(t *testing.T) {
	for _, card := range []game.Card{
		{Name: "Walking Ballista", TypeLine: "Artifact Creature — Construct", ManaCost: "{X}{X}",
			Power: 1, Toughness: 1, OracleID: "4b515bb0-f275-4400-8032-3173b799ab40"},
		{Name: "Fire Sages", TypeLine: "Creature — Human Wizard", ManaCost: "{1}{R}",
			Power: 2, Toughness: 2, OracleID: "08d1940a-ddc6-4b6d-b6c9-9d2aa470b906"},
		{Name: "Verdant Automaton", TypeLine: "Artifact Creature — Construct", ManaCost: "{2}",
			Power: 1, Toughness: 2, OracleID: "d3af1c69-42ae-4d29-a9f1-72f862d26303"},
		{Name: "Jungle Delver", TypeLine: "Creature — Merfolk Warrior", ManaCost: "{G}",
			Power: 1, Toughness: 1, OracleID: "2f299e69-d82b-48c9-b7f5-cf07cd9dced2"},
		{Name: "Sledding Otter-Penguin", TypeLine: "Creature — Otter Bird", ManaCost: "{1}{W}",
			Power: 2, Toughness: 1, OracleID: "1b115051-a3c8-4c5f-9ad2-82b5a6897c51"},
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
				lands(b.g, b.seat, "Mountain", "Mountain", 2)
				lands(b.g, b.seat, "Forest", "Forest", 3)
				id := battlefieldCard(b.g, b.seat, card)
				tc.build(t, b, id)
				givePriority(b.g, b.seat)
				wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), card.Name, id, legal.KindActivate, verdict(tc.want))
			})
		}
	}
}
