package testss82m

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// s82_seam_redistribute_life_test.go — Reverse the Sands (#5537):
// "Redistribute any number of players' life totals." through the real
// cast, the redistribute_life prompt and the legal-move enumerator.

const seamReverseTheSands = "b353f0ab-266c-4448-b93b-fafb68b03765"

func TestSeamReverseTheSandsIsRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, seamReverseTheSands, "Reverse the Sands")
}

// seamSandsCast sets the four life totals, casts Reverse the Sands for seat
// 0 and resolves it, and returns the redistribution prompt.
func seamSandsCast(t *testing.T, lives [4]int) (*game.Game, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() {
		for i, p := range g.Seats {
			p.Life = lives[i]
		}
	})
	effectstest.FloatMana(t, g, me, "{W}{W}{C}{C}{C}{C}{C}{C}")
	effectstest.CastFromHandForTest(t, g, me, "Reverse the Sands", "Sorcery", "{6}{W}{W}", seamReverseTheSands, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceRedistributeLife, me.ID)
	if c == nil {
		t.Fatal("no redistribute_life prompt for the caster")
	}
	if len(c.ChoosePlayers) != 4 {
		t.Fatalf("prompt offers %d players, want all 4", len(c.ChoosePlayers))
	}
	return g, c
}

func seamSandsIDs(g *game.Game, seats ...int) []uuid.UUID {
	out := make([]uuid.UUID, len(seats))
	for i, s := range seats {
		out[i] = g.Seats[s].ID
	}
	return out
}

func seamSandsLives(g *game.Game) [4]int {
	var out [4]int
	g.ReadSnapshot(func() {
		for i, p := range g.Seats {
			out[i] = p.Life
		}
	})
	return out
}

func TestSeamReverseTheSandsHandsTheTotalsOut(t *testing.T) {
	g, c := seamSandsCast(t, [4]int{5, 40, 20, 10})
	if len(c.ChooseSuggested) != 4 || c.ChooseSuggested[0] != g.Seats[1].ID || c.ChooseSuggested[1] != g.Seats[0].ID {
		t.Errorf("suggestion %v, want the caster to take seat 1's 40", c.ChooseSuggested)
	}
	// Seat 0 takes seat 2's 20, seat 2 takes seat 3's 10, seat 3 takes
	// seat 0's 5, and seat 1 keeps its own: three players chosen.
	if err := g.ResolveRedistributeLife(c.ID, g.Seats[0].ID, seamSandsIDs(g, 2, 1, 3, 0)); err != nil {
		t.Fatalf("redistribute: %v", err)
	}
	if got, want := seamSandsLives(g), [4]int{20, 40, 10, 5}; got != want {
		t.Errorf("life totals %v, want %v", got, want)
	}
}

func TestSeamReverseTheSandsRefusesAnAnswerThatIsNotAPermutation(t *testing.T) {
	g, c := seamSandsCast(t, [4]int{5, 40, 20, 10})
	me := g.Seats[0].ID
	for name, from := range map[string][]uuid.UUID{
		"a total handed out twice": seamSandsIDs(g, 1, 1, 2, 3),
		"a player left out":        seamSandsIDs(g, 1, 0, 2),
		"a stranger":               append(seamSandsIDs(g, 1, 0, 2), uuid.New()),
	} {
		if err := g.ResolveRedistributeLife(c.ID, me, from); !errors.Is(err, game.ErrInvalidParam) {
			t.Errorf("%s = %v, want ErrInvalidParam", name, err)
		}
	}
	if err := g.ResolveRedistributeLife(c.ID, g.Seats[1].ID, seamSandsIDs(g, 1, 0, 2, 3)); !errors.Is(err, game.ErrNotTheChooser) {
		t.Errorf("another seat's answer = %v, want ErrNotTheChooser", err)
	}
	if effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceRedistributeLife, me) == nil {
		t.Fatal("a refused answer consumed the prompt")
	}
	if got, want := seamSandsLives(g), [4]int{5, 40, 20, 10}; got != want {
		t.Errorf("life totals %v after refusals, want unchanged %v", got, want)
	}
}

// CR 119.7: a player who can't gain life can't receive a higher total.
func TestSeamReverseTheSandsRespectsCantGainLife(t *testing.T) {
	g, c := seamSandsCast(t, [4]int{5, 40, 20, 10})
	me := g.Seats[0].ID
	g.WithWriteLock(func() {
		g.PlayerCantGainLifeForEffect(uuid.New(), me, g.UntilEndOfTurnDuration(), "test — can't gain life")
	})
	if err := g.ResolveRedistributeLife(c.ID, me, seamSandsIDs(g, 1, 0, 2, 3)); !errors.Is(err, game.ErrInvalidParam) {
		t.Errorf("giving a can't-gain-life player 40 = %v, want ErrInvalidParam", err)
	}
	// Lowering seat 1 to 20 and raising seat 2 to 40 is still allowed.
	if err := g.ResolveRedistributeLife(c.ID, me, seamSandsIDs(g, 0, 2, 1, 3)); err != nil {
		t.Fatalf("redistribute: %v", err)
	}
	if got, want := seamSandsLives(g), [4]int{5, 20, 40, 10}; got != want {
		t.Errorf("life totals %v, want %v", got, want)
	}
}

// The enumerator offers the identity first and the engine's suggestion
// among the rest, every one of them accepted by the resolver.
func TestSeamReverseTheSandsEnumeratedAnswersAreAccepted(t *testing.T) {
	g, c := seamSandsCast(t, [4]int{5, 40, 20, 10})
	me := g.Seats[0].ID
	var answers [][]string
	for _, m := range legal.EnumerateFor(g, me) {
		if m.Type != legal.TypeResolveChoice {
			continue
		}
		var p struct {
			ChoiceID string   `json:"choice_id"`
			LifeFrom []string `json:"life_from"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatalf("move params: %v", err)
		}
		if p.ChoiceID == c.ID.String() {
			answers = append(answers, p.LifeFrom)
		}
	}
	if len(answers) != 4 {
		t.Fatalf("%d answers offered, want the identity and three trades: %v", len(answers), answers)
	}
	for i, id := range seamSandsIDs(g, 0, 1, 2, 3) {
		if answers[0][i] != id.String() {
			t.Fatalf("first answer %v is not the identity", answers[0])
		}
	}
	suggested := answers[1]
	from := make([]uuid.UUID, len(suggested))
	for i, s := range suggested {
		from[i] = uuid.MustParse(s)
	}
	if err := g.ResolveRedistributeLife(c.ID, me, from); err != nil {
		t.Fatalf("the enumerated suggestion was refused: %v", err)
	}
	if got, want := seamSandsLives(g), [4]int{40, 5, 20, 10}; got != want {
		t.Errorf("life totals %v, want %v", got, want)
	}
}
