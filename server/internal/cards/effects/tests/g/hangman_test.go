package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// hangman_test.go — S82 GAP10 (#6479): Hangman notes a secret word as it
// enters; any player pays {1} to make a player who doesn't control it guess
// a letter or the word; a wrong guess grows it, and guessing the word or
// all its letters sacrifices it.

const g10Hangman = "8e8479e2-c073-46bd-ad58-f19f7cfa1f49"

func TestHangmanIsFull(t *testing.T) {
	spec, ok := effects.Lookup(g10Hangman)
	if !ok || spec.Name != "Hangman" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("%+v", spec)
	}
}

// g10HangmanEnters casts Hangman for the active player and notes `word`.
func g10HangmanEnters(t *testing.T, word string) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	id := effectstest.CastCatalogSpell(t, g, "Hangman", "Creature — Human Villain", g10Hangman, nil)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.PendingOfKind(g, game.PendingChoiceWord)
	if c == nil || c.Chooser != me.ID {
		t.Fatalf("no word prompt for Hangman's controller: %+v", c)
	}
	for _, bad := range []string{"short", "toolongword", "two words"} {
		if err := g.ResolveWordChoice(c.ID, me.ID, bad); err == nil {
			t.Fatalf("Hangman noted %q", bad)
		}
	}
	effectstest.AnswerWord(t, g, me.ID, word)
	if !g.Battlefield.Contains(id) {
		t.Fatal("Hangman is not on the battlefield")
	}
	return g, me, opp, id
}

// g10HangmanGuess has `who` pay {1} for Hangman's ability aimed at
// `target`, and answers its prompt with `guess` as the target.
func g10HangmanGuess(t *testing.T, g *game.Game, who, target *game.Player, hangman uuid.UUID, guess string) {
	t.Helper()
	g.WithWriteLock(func() { g.Turn.PriorityHolder = who.Seat })
	effectstest.FillPool(who, 1)
	if err := g.ActivateCatalogAbility(who.ID, hangman, 0, game.ActivateAbilityParams{
		Strict: true, Targets: effectstest.PlayerRefs(target.ID),
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerWord(t, g, target.ID, guess)
	effectstest.PassPriorityAroundTable(t, g)
}

func TestHangmanKeepsTheWordSecret(t *testing.T) {
	g, me, _, id := g10HangmanEnters(t, "Puzzle")
	word, by := g.SecretChoiceOf(id)
	if word != "Puzzle" || by != me.ID {
		t.Fatalf("secret word %q by %v", word, by)
	}
	if notes := g.NotesForEffect(id); len(notes) != 0 {
		t.Errorf("the word was noted for the table: %v", notes)
	}
	for _, ev := range effectstest.EventsOfKind(g, game.EventWordChosen) {
		if ev.Label == "Puzzle" {
			t.Error("an event names the secret word")
		}
	}
}

func TestHangmanTargetsOnlyAPlayerWhoDoesntControlIt(t *testing.T) {
	g, me, opp, id := g10HangmanEnters(t, "Puzzle")
	g.WithWriteLock(func() { g.Turn.PriorityHolder = opp.Seat })
	effectstest.FillPool(opp, 1)
	if err := g.ActivateCatalogAbility(opp.ID, id, 0, game.ActivateAbilityParams{
		Strict: true, Targets: effectstest.PlayerRefs(me.ID),
	}); err == nil {
		t.Fatal("Hangman's controller was targeted")
	}
	// An opponent may activate it, aimed at themselves.
	if err := g.ActivateCatalogAbility(opp.ID, id, 0, game.ActivateAbilityParams{
		Strict: true, Targets: effectstest.PlayerRefs(opp.ID),
	}); err != nil {
		t.Fatalf("an opponent's activation: %v", err)
	}
}

func TestHangmanGrowsOnWrongLettersAndDiesToTheLastOne(t *testing.T) {
	g, me, opp, id := g10HangmanEnters(t, "Puzzle")
	g10HangmanGuess(t, g, opp, opp, id, "q")
	if n := effectstest.CounterOn(g, id, game.CounterPlusOne); n != 1 {
		t.Fatalf("after a wrong letter: %d counters, want 1", n)
	}
	g10HangmanGuess(t, g, me, opp, id, "Z")
	if n := effectstest.CounterOn(g, id, game.CounterPlusOne); n != 1 {
		t.Fatalf("after a right letter: %d counters, want 1", n)
	}
	// A guessed letter can't be guessed again.
	g.WithWriteLock(func() { g.Turn.PriorityHolder = opp.Seat })
	effectstest.FillPool(opp, 1)
	if err := g.ActivateCatalogAbility(opp.ID, id, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.PlayerRefs(opp.ID)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.PendingOfKind(g, game.PendingChoiceWord)
	if c == nil {
		t.Fatal("no guess prompt")
	}
	if err := g.ResolveWordChoice(c.ID, opp.ID, "z"); err == nil {
		t.Fatal("a guessed letter was guessed again")
	}
	effectstest.AnswerWord(t, g, opp.ID, "p")
	effectstest.PassPriorityAroundTable(t, g)
	for _, l := range []string{"u", "l"} {
		g10HangmanGuess(t, g, opp, opp, id, l)
		if !g.Battlefield.Contains(id) {
			t.Fatalf("Hangman died with letters left after %q", l)
		}
	}
	g10HangmanGuess(t, g, opp, opp, id, "E")
	if g.Battlefield.Contains(id) {
		t.Fatal("Hangman survived its last letter being guessed")
	}
}

func TestHangmanDiesToTheWordAndGrowsOnAWrongOne(t *testing.T) {
	g, _, opp, id := g10HangmanEnters(t, "Puzzle")
	g10HangmanGuess(t, g, opp, opp, id, "pizzas")
	if n := effectstest.CounterOn(g, id, game.CounterPlusOne); n != 1 || !g.Battlefield.Contains(id) {
		t.Fatalf("after a wrong word: %d counters, on battlefield %v", n, g.Battlefield.Contains(id))
	}
	g10HangmanGuess(t, g, opp, opp, id, "PUZZLE")
	if g.Battlefield.Contains(id) {
		t.Fatal("Hangman survived its word being guessed")
	}
}
