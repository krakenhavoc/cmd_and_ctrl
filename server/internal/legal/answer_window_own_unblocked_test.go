package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_own_unblocked_test.go — #7261. In the declare blockers
// and first-strike damage steps, `prevent` matches a creature you
// control only while it is blocking or blocked. An unblocked attacker
// assigns its combat damage to the player, planeswalker or battle it
// attacks and is dealt none (CR 510.1b), so a Fog held up on your own
// attack has nothing of yours to save once nobody blocks. A creature
// attacking you or yours unblocked still matches.

// fogOnBoard gives the seat a Forest and a Fog in hand, and returns the
// Fog and the seat's moves in the window the board is in.
func fogOnBoard(t *testing.T, b *kindBoard) (uuid.UUID, []legal.Move) {
	t.Helper()
	battlefieldCard(b.g, b.seat, basic("Forest", "Forest"))
	fog := handCard(b.seat, game.Card{Name: "Fog", TypeLine: "Instant", ManaCost: "{G}", OracleID: oracleFogVO})
	return fog, legal.EnumerateFor(b.g, b.seat.ID)
}

func TestAnswersNowPreventSkipsYourUnblockedAttacker(t *testing.T) {
	firstStriker := func(b *kindBoard) uuid.UUID {
		return battlefieldCard(b.g, b.seat, game.Card{
			Name: "Seat First Striker", TypeLine: "Creature — Knight", ManaCost: "{W}",
			Power: 1, Toughness: 1, Keywords: []string{"first strike"},
		})
	}
	attacker := func(b *kindBoard) uuid.UUID {
		return battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
	}
	for _, c := range []struct {
		name  string
		board func(t *testing.T) *kindBoard
		want  bool
	}{
		{"declare blockers: your attacker, blocked", func(t *testing.T) *kindBoard {
			b := newKindBoard(t, 0, false)
			b.attack(t, b.bear, b.other.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: b.bear}, b.other)
			return b
		}, true},
		{"declare blockers: your attacker, unblocked", func(t *testing.T) *kindBoard {
			b := newKindBoard(t, 0, false)
			b.attack(t, b.bear, b.other.ID)
			b.toBlockers(t, nil, b.other)
			return b
		}, false},
		{"declare blockers: one attacker blocked, one not", func(t *testing.T) *kindBoard {
			b := newKindBoard(t, 0, false)
			second := battlefieldCard(b.g, b.seat, creature("Second Bear", "{1}{G}", 2, 2))
			b.attack(t, b.bear, b.other.ID)
			if err := b.g.DeclareAttacker(second, b.other.ID); err != nil {
				t.Fatalf("DeclareAttacker: %v", err)
			}
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: second}, b.other)
			return b
		}, true},
		{"declare blockers: your blocker", func(t *testing.T) *kindBoard {
			b := newKindBoard(t, 1, false)
			a := attacker(b)
			b.attack(t, a, b.seat.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.bear: a}, b.seat)
			givePriority(b.g, b.seat)
			return b
		}, true},
		{"declare blockers: an unblocked attacker at you", func(t *testing.T) *kindBoard {
			b := newKindBoard(t, 1, false)
			b.attack(t, attacker(b), b.seat.ID)
			b.toBlockers(t, nil, b.seat)
			givePriority(b.g, b.seat)
			return b
		}, true},
		{"first-strike damage: your first striker, unblocked", func(t *testing.T) *kindBoard {
			b := newKindBoard(t, 0, false)
			fs := firstStriker(b)
			b.attack(t, fs, b.other.ID)
			b.toBlockers(t, nil, b.other)
			advanceTo(t, b.g, game.StepFirstStrikeDamage)
			givePriority(b.g, b.seat)
			return b
		}, false},
		{"first-strike damage: your first striker, blocked", func(t *testing.T) *kindBoard {
			b := newKindBoard(t, 0, false)
			fs := firstStriker(b)
			b.attack(t, fs, b.other.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: fs}, b.other)
			advanceTo(t, b.g, game.StepFirstStrikeDamage)
			givePriority(b.g, b.seat)
			return b
		}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := c.board(t)
			fog, moves := fogOnBoard(t, b)
			wantVerdict(t, moves, "Fog", fog, legal.KindCast, verdict(c.want))
			// The prevent relic follows Fog; pump and combat_grant on
			// your unblocked attacker still match (more damage is a play).
			wantVerdict(t, moves, "prevent row", b.rows[game.AnswerPrevent], legal.KindActivate, verdict(c.want))
		})
	}
}
