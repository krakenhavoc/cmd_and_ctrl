package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_combat_waits_test.go — #7852: on an opponent's turn, a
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

// The seat's own turn is unchanged: an opponent's harmless spell in the
// seat's own declare attackers still leaves the combat's pump match.
func TestCombatOnYourOwnTurnUnchangedUnderAnOpponentsItem(t *testing.T) {
	b := newKindBoard(t, 0, false)
	b.attack(t, b.bear, b.other.ID)
	pushSpellAW(b.g, b.other, creature("Their Bear", "{1}{G}", 2, 2))
	givePriority(b.g, b.seat)
	moves := legal.EnumerateFor(b.g, b.seat.ID)
	wantVerdict(t, moves, "pump", b.rows[game.AnswerPump], legal.KindActivate, verdict(true))
}
