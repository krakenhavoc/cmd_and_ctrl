package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_combat_lethal_test.go is #8356: in declare blockers and
// the first-strike damage step, a creature of the seat's that is
// blocking or blocked is in danger only while the creatures it fights
// could deal it lethal combat damage. A save, a sacrifice outlet or a
// fog held for a creature that can't die in the combat answers nothing
// there. A pump and a combat grant still match: power changes what the
// seat's creature kills.

func TestAnswersNowCombatLethal(t *testing.T) {
	const saving = game.AnswerProtect | game.AnswerSurvive | game.AnswerSacOutlet | game.AnswerPrevent
	const fight = game.AnswerPump | game.AnswerCombatGrant
	// yourBlock has the seat's `mine` block an opponent's `theirs` on the
	// opponent's turn, in declare blockers.
	yourBlock := func(mine, theirs game.Card) func(t *testing.T) *kindBoard {
		return func(t *testing.T) *kindBoard {
			b := newKindBoard(t, 1, true)
			blocker := battlefieldCard(b.g, b.seat, mine)
			a := battlefieldCard(b.g, b.active, theirs)
			b.attack(t, a, b.seat.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{blocker: a}, b.seat)
			givePriority(b.g, b.seat)
			return b
		}
	}
	// yourAttack has the seat's `mine` attack and be blocked by `theirs`.
	yourAttack := func(mine, theirs game.Card) func(t *testing.T) *kindBoard {
		return func(t *testing.T) *kindBoard {
			b := newKindBoard(t, 0, true)
			a := battlefieldCard(b.g, b.seat, mine)
			blocker := battlefieldCard(b.g, b.other, theirs)
			b.attack(t, a, b.other.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{blocker: a}, b.other)
			givePriority(b.g, b.seat)
			return b
		}
	}
	with := func(c game.Card, kw ...string) game.Card {
		c.Keywords = kw
		return c
	}
	for _, tc := range []struct {
		name  string
		build func(t *testing.T) *kindBoard
		want  game.Answers
	}{
		{"your 5/5 blocks a 2/2", yourBlock(creature("Big Blocker", "{4}{G}", 5, 5), creature("Small Attacker", "{1}{G}", 2, 2)), fight},
		{"your 2/2 blocks a 2/2", yourBlock(creature("Even Blocker", "{1}{G}", 2, 2), creature("Even Attacker", "{1}{G}", 2, 2)), saving | fight},
		{"your 5/5 blocks a 1/1 deathtoucher", yourBlock(creature("Big Blocker", "{4}{G}", 5, 5), with(creature("Deathtoucher", "{B}", 1, 1), "deathtouch")), saving | fight},
		{"your 3/3 blocks a 2/2 double striker", yourBlock(creature("Blocker", "{2}{G}", 3, 3), with(creature("Double Striker", "{1}{W}", 2, 2), "double strike")), saving | fight},
		{"your 5/5 attacker blocked by a 2/2", yourAttack(creature("Big Attacker", "{4}{G}", 5, 5), creature("Small Blocker", "{1}{G}", 2, 2)), fight},
		{"your 2/2 attacker blocked by a 3/3", yourAttack(creature("Small Attacker", "{1}{G}", 2, 2), creature("Big Blocker", "{2}{G}", 3, 3)), saving | fight},
		{"your 5/5 attacker blocked by a 0/4 wall", yourAttack(creature("Big Attacker", "{4}{G}", 5, 5), creature("Wall", "{1}{W}", 0, 4)), fight},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := tc.build(t)
			b.check(t, tc.want)
		})
	}
}

// Two blockers add up: each 2/2 alone can't kill your 3/3, both can.
func TestAnswersNowCombatLethalTwoBlockers(t *testing.T) {
	b := newKindBoard(t, 0, true)
	a := battlefieldCard(b.g, b.seat, creature("Attacker", "{2}{G}", 3, 3))
	x := battlefieldCard(b.g, b.other, creature("Blocker A", "{1}{G}", 2, 2))
	y := battlefieldCard(b.g, b.other, creature("Blocker B", "{1}{G}", 2, 2))
	b.attack(t, a, b.other.ID)
	b.toBlockers(t, map[uuid.UUID]uuid.UUID{x: a, y: a}, b.other)
	givePriority(b.g, b.seat)
	b.check(t, game.AnswerProtect|game.AnswerSurvive|game.AnswerSacOutlet|game.AnswerPrevent|game.AnswerPump|game.AnswerCombatGrant)
}

// Owner answer 4 (ADR 0142, #7300) is unchanged: a "Sacrifice this
// creature" row on a blocked attacker matches though its blocker can't
// kill it.
func TestAnswersNowCombatLethalKeepsOwnerAnswer4(t *testing.T) {
	rc := game.Card{Name: "Ranger-Captain of Eos", TypeLine: "Creature — Human Soldier Ranger", OracleID: oracleRangerCaptainAW,
		ManaCost: "{1}{W}{W}", Power: 3, Toughness: 3}
	b := newKindBoard(t, 0, false)
	captain := battlefieldCard(b.g, b.seat, rc)
	b.attack(t, captain, b.other.ID)
	b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: captain}, b.other)
	givePriority(b.g, b.seat)
	wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Ranger-Captain", captain, legal.KindActivate, verdict(true))
}

// An indestructible creature of the seat's already carrying lethal damage
// from a first striker, blocking it, is in no danger once the first
// striker is done: nothing deals it damage again (#8347, #8356).
func TestAnswersNowCombatLethalMarkedDamageNeedsMoreDamage(t *testing.T) {
	b := newKindBoard(t, 1, true)
	mine := creature("Indestructible Blocker", "{2}{W}", 2, 2)
	mine.Keywords = []string{"indestructible"}
	blocker := battlefieldCard(b.g, b.seat, mine)
	a := battlefieldCard(b.g, b.active, fsCreature("First Striker", "first strike", 3, 3))
	b.attack(t, a, b.seat.ID)
	b.toBlockers(t, map[uuid.UUID]uuid.UUID{blocker: a}, b.seat)
	advanceTo(t, b.g, game.StepFirstStrikeDamage)
	givePriority(b.g, b.seat)
	b.check(t, game.AnswerPump|game.AnswerCombatGrant)
}
