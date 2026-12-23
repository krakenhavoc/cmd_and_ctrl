package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_self_sacrifice_attacker_test.go — #7300 (the owner's
// decision of 2026-12-22). A "Sacrifice this creature: …" row on the
// seat's own attacker (ADR 0142 owner answer 4) matches only once that
// attacker is blocked, as sac_outlet, survive, protect and prevent do
// since #7111 and #7261. A blocker, and a creature an opponent's item
// targets, still match.

func TestAnswersNowSelfSacrificeWaitsForABlock(t *testing.T) {
	// Ranger-Captain of Eos declares restrict, which no combat matches,
	// so only owner answer 4 can.
	rc := game.Card{Name: "Ranger-Captain of Eos", TypeLine: "Creature — Human Soldier Ranger", OracleID: oracleRangerCaptainAW, ManaCost: "{1}{W}{W}", Power: 3, Toughness: 3}
	for _, c := range []struct {
		name  string
		board func(t *testing.T, b *kindBoard, captain uuid.UUID)
		want  bool
	}{
		{"declare attackers, nothing on the stack", func(t *testing.T, b *kindBoard, captain uuid.UUID) {
			b.attack(t, captain, b.other.ID)
		}, false},
		{"declare attackers, your own trigger on the stack", func(t *testing.T, b *kindBoard, captain uuid.UUID) {
			b.attack(t, captain, b.other.ID)
			pushAbilityAW(b.g, b.seat, b.bear, game.StackItemTriggered, "Seat Bear — scry 1", nil)
			givePriority(b.g, b.seat)
		}, false},
		{"declare attackers, an opponent's ability on it", func(t *testing.T, b *kindBoard, captain uuid.UUID) {
			b.attack(t, captain, b.other.ID)
			pushAbilityAW(b.g, b.other, b.otherBear, game.StackItemTriggered, "Other Bear — damage", nil,
				game.TargetRef{Kind: game.TargetCard, ID: captain})
			givePriority(b.g, b.seat)
		}, true},
		{"declare blockers, unblocked", func(t *testing.T, b *kindBoard, captain uuid.UUID) {
			b.attack(t, captain, b.other.ID)
			b.toBlockers(t, nil, b.other)
			givePriority(b.g, b.seat)
		}, false},
		{"declare blockers, blocked", func(t *testing.T, b *kindBoard, captain uuid.UUID) {
			b.attack(t, captain, b.other.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: captain}, b.other)
			givePriority(b.g, b.seat)
		}, true},
		{"declare blockers, only your other attacker is blocked", func(t *testing.T, b *kindBoard, captain uuid.UUID) {
			b.attack(t, captain, b.other.ID)
			if err := b.g.DeclareAttacker(b.bear, b.other.ID); err != nil {
				t.Fatalf("DeclareAttacker: %v", err)
			}
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: b.bear}, b.other)
			givePriority(b.g, b.seat)
		}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := newKindBoard(t, 0, false)
			captain := battlefieldCard(b.g, b.seat, rc)
			c.board(t, b, captain)
			wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Ranger-Captain", captain, legal.KindActivate, verdict(c.want))
		})
	}
}
