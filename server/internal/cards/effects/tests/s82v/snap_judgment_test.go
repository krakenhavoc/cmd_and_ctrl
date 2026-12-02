package testss82v

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// snap_judgment_test.go — #5465: "The player who wins this game also wins
// the match." (game/match_decider.go).

const oracleSnapJudgment = "941d06da-96e7-4926-b042-aa7b697326fb"

// snapJudgmentMatchTable is a started best-of-three Standard table of two
// sixty-card decks, both hands kept.
func snapJudgmentMatchTable(t *testing.T) *game.Game {
	t.Helper()
	g := game.NewGame()
	format, bestOf := game.FormatStandard, 3
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{Format: &format, BestOf: &bestOf}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	for _, name := range []string{"A", "B"} {
		deck := make([]game.Card, 60)
		for j := range deck {
			deck[j] = game.NewCard(name+" filler", uuid.Nil)
		}
		if _, err := g.AddPlayer(name, deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(3, 4))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	if g.Match == nil || g.Match.BestOf != 3 {
		t.Fatalf("match = %+v, want a best-of-three", g.Match)
	}
	return g
}

// TestSnapJudgmentWinnerOfThisGameWinsTheMatch — resolved in game 1, the
// game's winner wins the best-of-three at 1-0.
func TestSnapJudgmentWinnerOfThisGameWinsTheMatch(t *testing.T) {
	g := snapJudgmentMatchTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	other := g.Seats[1-g.Turn.ActiveSeat]
	effectstest.CastCatalogSpell(t, g, "Snap Judgment", "Instant", oracleSnapJudgment, nil)
	if g.WinnerTakesMatch() {
		t.Fatal("the game was marked before the spell resolved")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.WinnerTakesMatch() {
		t.Fatal("Snap Judgment resolved and did not mark the game")
	}
	if err := g.Concede(other.ID); err != nil {
		t.Fatalf("Concede: %v", err)
	}
	if g.State != game.StateEnded || !g.Match.Over || g.Match.Winner != active.ID || len(g.Match.Games) != 1 {
		t.Fatalf("state %q, match %+v; want the caster to have won the match with one game", g.State, g.Match)
	}
}

// TestSnapJudgmentNeverResolvedDecidesNothing — a game that ends while
// the spell is still on the stack is an ordinary game of the match.
func TestSnapJudgmentNeverResolvedDecidesNothing(t *testing.T) {
	g := snapJudgmentMatchTable(t)
	other := g.Seats[1-g.Turn.ActiveSeat]
	effectstest.CastCatalogSpell(t, g, "Snap Judgment", "Instant", oracleSnapJudgment, nil)
	if err := g.Concede(other.ID); err != nil {
		t.Fatalf("Concede: %v", err)
	}
	if g.Match.Over {
		t.Fatal("a game that ended with Snap Judgment on the stack decided the match")
	}
	if !g.SideboardingOpen() {
		t.Fatal("the match did not go on to its second game")
	}
}

// TestSnapJudgmentAtACommanderTableResolvesHarmlessly — no match to mark;
// the spell resolves and goes to the graveyard.
func TestSnapJudgmentAtACommanderTableResolvesHarmlessly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.CastCatalogSpell(t, g, "Snap Judgment", "Instant", oracleSnapJudgment, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if g.WinnerTakesMatch() || g.State != game.StateActive {
		t.Fatal("a Commander table was changed by Snap Judgment")
	}
	if !me.Graveyard.Contains(id) {
		t.Fatal("Snap Judgment is not in its owner's graveyard")
	}
}
