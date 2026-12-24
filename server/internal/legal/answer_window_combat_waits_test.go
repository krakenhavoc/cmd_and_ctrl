package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_combat_waits_test.go — #7852 (and #7924 on your own
// turn): on an opponent's turn, a
// combat that involves you matches nothing while an opponent's item that
// threatens nothing of yours is on the stack. The same step's empty-stack
// window always follows it (CR 117.3b, 117.4, 500.2), and the combat
// matches there as before.

// combatKindsAttacked is what an attack at the seat matches in declare
// attackers with nothing on the stack (#7111: the saving kinds but pump
// wait for blocks).
const combatKindsAttacked = game.AnswerPump | game.AnswerCombatGrant | game.AnswerAnimate | game.AnswerMakesBlocker

// spellKinds is what any opponent's spell on the stack matches by itself.
const spellKinds = game.AnswerRestrict | game.AnswerGraveyard

func attackedBoard(t *testing.T) (*kindBoard, uuid.UUID) {
	t.Helper()
	b := newKindBoard(t, 1, false)
	a := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
	b.attack(t, a, b.seat.ID)
	return b, a
}

func TestCombatWaitsUnderAnOpponentsHarmlessItem(t *testing.T) {
	b, _ := attackedBoard(t)
	pushSpellAW(b.g, b.active, creature("Their Second Bear", "{1}{G}", 2, 2))
	givePriority(b.g, b.seat)
	b.check(t, spellKinds)
}

func TestCombatMatchesAgainOnceTheStackIsEmpty(t *testing.T) {
	b, _ := attackedBoard(t)
	givePriority(b.g, b.seat)
	b.check(t, combatKindsAttacked)
}

// An opponent's item that threatens the seat keeps the combat's matches:
// the save is lost once it resolves.
func TestCombatStillMatchesUnderAThreat(t *testing.T) {
	b, a := attackedBoard(t)
	b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.bear: a}, b.seat)
	pushSpellAW(b.g, b.active, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder},
		game.TargetRef{Kind: game.TargetCard, ID: b.bear})
	givePriority(b.g, b.seat)
	moves := legal.EnumerateFor(b.g, b.seat.ID)
	// combat_grant is matched only by the fight the bear blocks in.
	wantVerdict(t, moves, "combat_grant", b.rows[game.AnswerCombatGrant], legal.KindActivate, verdict(true))
	wantVerdict(t, moves, "sac_outlet", b.rows[game.AnswerSacOutlet], legal.KindActivate, verdict(true))
}

// #7924: on the seat's own turn the combat waits too. An opponent's
// harmless item in the seat's own declare attackers step leaves the
// combat's pump unmatched, and the empty stack, where the seat gets
// priority first once the item resolves (CR 117.3b), matches it again.
func TestCombatOnYourOwnTurnWaitsUnderAnOpponentsHarmlessItem(t *testing.T) {
	b := newKindBoard(t, 0, false)
	b.attack(t, b.bear, b.other.ID)
	pushSpellAW(b.g, b.other, creature("Their Bear", "{1}{G}", 2, 2))
	givePriority(b.g, b.seat)
	moves := legal.EnumerateFor(b.g, b.seat.ID)
	wantVerdict(t, moves, "pump", b.rows[game.AnswerPump], legal.KindActivate, verdict(false))
}

func TestCombatOnYourOwnTurnMatchesAgainOnceTheStackIsEmpty(t *testing.T) {
	b := newKindBoard(t, 0, false)
	b.attack(t, b.bear, b.other.ID)
	givePriority(b.g, b.seat)
	moves := legal.EnumerateFor(b.g, b.seat.ID)
	wantVerdict(t, moves, "pump", b.rows[game.AnswerPump], legal.KindActivate, verdict(true))
}

// An opponent's Murder at the seat's own attacker still holds its saves.
func TestCombatOnYourOwnTurnStillMatchesUnderAThreat(t *testing.T) {
	b := newKindBoard(t, 0, false)
	b.attack(t, b.bear, b.other.ID)
	pushSpellAW(b.g, b.other, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder},
		game.TargetRef{Kind: game.TargetCard, ID: b.bear})
	givePriority(b.g, b.seat)
	moves := legal.EnumerateFor(b.g, b.seat.ID)
	wantVerdict(t, moves, "sac_outlet", b.rows[game.AnswerSacOutlet], legal.KindActivate, verdict(true))
}
