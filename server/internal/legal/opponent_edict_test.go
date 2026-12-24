package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// opponent_edict_test.go — #7858. "Each opponent sacrifices" (Dictate of
// Erebos, Grave Pact's "each other player") declared an edict that named
// nobody, so edictReaches read the seat's own trigger as one that could
// take the seat's own creature, and every sacrifice outlet kept its stop
// under it (pass37: 8 stops under Dictate of Erebos alone, seed 3700001
// turn 9). The rows now declare EdictOpponents: the seat's own such
// trigger reaches nothing of the seat's, and an opponent's still does.

var opponentEdicts = []struct {
	card  game.Card
	label string
}{
	{game.Card{Name: "Dictate of Erebos", TypeLine: "Enchantment", ManaCost: "{3}{B}{B}", OracleID: "7c777a41-e40a-4b40-96bf-8ddd5c12924c"}, "Dictate of Erebos — each opponent sacrifices a creature"},
	{game.Card{Name: "Grave Pact", TypeLine: "Enchantment", ManaCost: "{1}{B}{B}{B}", OracleID: "6f4ac4a4-53ec-4bc9-8f5c-d4b801d867b2"}, "Grave Pact — each other player sacrifices a creature"},
}

// edictBoard is an opponent's declare blockers step, the seat's Bear
// blocking the opponent's bigger attacker, with `card`'s trigger alone on
// the stack (pass37's shape: the seat's blockers die and its own Dictate
// triggers), controlled by the seat when `own` and by the active player otherwise, and the seat holding priority.
func edictBoard(t *testing.T, card game.Card, label string, own bool) *kindBoard {
	t.Helper()
	b := newKindBoard(t, 1, false)
	a := battlefieldCard(b.g, b.active, creature("Attacker", "{3}{G}", 4, 4))
	b.attack(t, a, b.seat.ID)
	b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.bear: a}, b.seat)
	by := b.active
	if own {
		by = b.seat
	}
	src := battlefieldCard(b.g, by, card)
	var ref *game.AbilityRef
	for _, row := range game.CatalogTriggers(game.CatalogKey(card)) {
		if row.Key == label {
			ref = game.TriggeredAbilityRef(row)
		}
	}
	if ref == nil {
		t.Fatalf("%s has no triggered row %q", card.Name, label)
	}
	pushAbilityAW(b.g, by, src, game.StackItemTriggered, label, ref)
	givePriority(b.g, b.seat)
	return b
}

func sacOutletVerdict(t *testing.T, b *kindBoard) string {
	t.Helper()
	moves := legal.EnumerateFor(b.g, b.seat.ID)
	got := movesFrom(moves, b.rows[game.AnswerSacOutlet], legal.KindActivate)
	if len(got) == 0 {
		t.Fatalf("the sacrifice outlet offers no activation: %v", labels(moves))
	}
	return verdictString(got[0].AnswersNow)
}

func TestOpponentEdictOfYourOwnDoesNotHoldASacrificeOutlet(t *testing.T) {
	for _, e := range opponentEdicts {
		t.Run(e.card.Name+" of your own", func(t *testing.T) {
			if got := sacOutletVerdict(t, edictBoard(t, e.card, e.label, true)); got != "false" {
				t.Errorf("a sacrifice outlet under your own %s trigger: answers_now %s, want false", e.card.Name, got)
			}
		})
		t.Run(e.card.Name+" of an opponent's", func(t *testing.T) {
			if got := sacOutletVerdict(t, edictBoard(t, e.card, e.label, false)); got != "true" {
				t.Errorf("a sacrifice outlet under an opponent's %s trigger: answers_now %s, want true", e.card.Name, got)
			}
		})
	}
}

// Fleshbag Marauder's "each player sacrifices" still takes from its
// controller, so the seat's own trigger keeps the outlet's stop.
func TestEachPlayerEdictOfYourOwnKeepsASacrificeOutlet(t *testing.T) {
	fleshbag := game.Card{Name: "Fleshbag Marauder", TypeLine: "Creature — Zombie Warrior", ManaCost: "{2}{B}", OracleID: "4b1bf05e-753e-4350-a913-894cf3cecc0c", Power: 3, Toughness: 1}
	b := edictBoard(t, fleshbag, "Fleshbag Marauder — each player sacrifices a creature", true)
	if got := sacOutletVerdict(t, b); got != "true" {
		t.Errorf("a sacrifice outlet under your own Fleshbag Marauder trigger: answers_now %s, want true", got)
	}
}
