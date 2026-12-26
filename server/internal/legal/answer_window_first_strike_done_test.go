package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_first_strike_done_test.go is #8347: in the first-strike
// damage step, only a creature without first strike, or with double
// strike, deals combat damage again (CR 510.4). A creature of the seat's
// that nothing still to deal regular damage is fighting is in no more
// danger from the combat, so the saving kinds don't match it, and a fog
// doesn't match an unblocked attacker whose damage is already dealt.

// fsCreature is a 1/1 with `keyword`, for the first-strike step to exist.
func fsCreature(name, keyword string, power, toughness int) game.Card {
	c := creature(name, "{W}", power, toughness)
	c.Keywords = []string{keyword}
	return c
}

func TestAnswersNowFirstStrikeDone(t *testing.T) {
	const saving = game.AnswerProtect | game.AnswerSurvive | game.AnswerSacOutlet | game.AnswerPrevent
	for _, tc := range []struct {
		name  string
		build func(t *testing.T) *kindBoard
		want  game.Answers
	}{
		{"your first striker killed its blocker", func(t *testing.T) *kindBoard {
			b := newKindBoard(t, 0, false)
			a := battlefieldCard(b.g, b.seat, fsCreature("Your First Striker", "first strike", 3, 3))
			b.attack(t, a, b.other.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: a}, b.other)
			advanceTo(t, b.g, game.StepFirstStrikeDamage)
			givePriority(b.g, b.seat)
			return b
		}, 0},
		{"your double striker killed its blocker", func(t *testing.T) *kindBoard {
			b := newKindBoard(t, 0, false)
			a := battlefieldCard(b.g, b.seat, fsCreature("Your Double Striker", "double strike", 3, 3))
			b.attack(t, a, b.other.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: a}, b.other)
			advanceTo(t, b.g, game.StepFirstStrikeDamage)
			givePriority(b.g, b.seat)
			return b
		}, game.AnswerPump | game.AnswerCombatGrant},
		{"your first striker, blocked by a creature that survived it", func(t *testing.T) *kindBoard {
			b := newKindBoard(t, 0, false)
			a := battlefieldCard(b.g, b.seat, fsCreature("Your First Striker", "first strike", 1, 2))
			b.attack(t, a, b.other.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: a}, b.other)
			advanceTo(t, b.g, game.StepFirstStrikeDamage)
			givePriority(b.g, b.seat)
			return b
		}, saving | game.AnswerPump | game.AnswerCombatGrant},
		{"an opponent's first striker, unblocked at you", func(t *testing.T) *kindBoard {
			b := newKindBoard(t, 1, true)
			a := battlefieldCard(b.g, b.active, fsCreature("First Striker", "first strike", 1, 1))
			b.attack(t, a, b.seat.ID)
			b.toBlockers(t, nil, b.seat)
			advanceTo(t, b.g, game.StepFirstStrikeDamage)
			givePriority(b.g, b.seat)
			return b
		}, 0},
		{"an opponent's first striker and a regular attacker, unblocked at you", func(t *testing.T) *kindBoard {
			b := newKindBoard(t, 1, true)
			a := battlefieldCard(b.g, b.active, fsCreature("First Striker", "first strike", 1, 1))
			r := battlefieldCard(b.g, b.active, creature("Regular Attacker", "{1}{G}", 2, 2))
			advanceTo(t, b.g, game.StepDeclareAttackers)
			for _, id := range []uuid.UUID{a, r} {
				if err := b.g.DeclareAttacker(id, b.seat.ID); err != nil {
					t.Fatalf("DeclareAttacker: %v", err)
				}
			}
			b.toBlockers(t, nil, b.seat)
			advanceTo(t, b.g, game.StepFirstStrikeDamage)
			givePriority(b.g, b.seat)
			return b
		}, game.AnswerProtect | game.AnswerPrevent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := tc.build(t)
			if b.g.Turn.Step != game.StepFirstStrikeDamage {
				t.Fatalf("step %s, want the first-strike damage step", b.g.Turn.Step)
			}
			b.check(t, tc.want)
		})
	}
}

// Owner answer 4 (ADR 0142, #7300) is unchanged: a "Sacrifice this
// creature" row on the seat's blocked attacker still matches in the
// first-strike damage step, its blocker dead or not.
func TestAnswersNowFirstStrikeDoneKeepsOwnerAnswer4(t *testing.T) {
	rc := game.Card{Name: "Ranger-Captain of Eos", TypeLine: "Creature — Human Soldier Ranger", OracleID: oracleRangerCaptainAW,
		ManaCost: "{1}{W}{W}", Power: 3, Toughness: 3, Keywords: []string{"first strike"}}
	b := newKindBoard(t, 0, false)
	captain := battlefieldCard(b.g, b.seat, rc)
	b.attack(t, captain, b.other.ID)
	b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: captain}, b.other)
	advanceTo(t, b.g, game.StepFirstStrikeDamage)
	givePriority(b.g, b.seat)
	wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Ranger-Captain", captain, legal.KindActivate, verdict(true))
}
