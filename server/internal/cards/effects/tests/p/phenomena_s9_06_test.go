package testsp

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// phenomena_s9_06_test.go — Your Turn at the Merch Booth (S82 GAP9 h013,
// seam S9-06, #6479): each player gets @@@ and, starting with the planar
// controller, spends it.

var phMerchTurn = effectstest.PlaneFixture{Oracle: "17678455-850e-4f37-8144-bc311446718f", Name: "Your Turn at the Merch Booth", TypeLine: "Phenomenon"}

func TestS906YourTurnAtTheMerchBoothIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, phMerchTurn)
}

func s906At(g *game.Game, p uuid.UUID) int {
	n := 0
	g.ReadSnapshot(func() { n = g.PlayerByIDForEffect(p).Counters[effects.CounterAt] })
	return n
}

// s906Spend answers the open @ question of `who` with the option whose label
// starts with `prefix`, failing when it is not offered.
func s906Spend(t *testing.T, g *game.Game, who uuid.UUID, prefix string) {
	t.Helper()
	c := effectstest.LatestOptionPickFor(g, who)
	if c == nil {
		t.Fatalf("no @ question for %s; pending %+v", who, g.PendingChoices)
	}
	for i, o := range c.PickOptions {
		if len(o.Label) >= len(prefix) && o.Label[:len(prefix)] == prefix {
			effectstest.AnswerOptionPick(t, g, who, i)
			return
		}
	}
	t.Fatalf("%q is not offered: %+v", prefix, c.PickOptions)
}

func s906Offered(g *game.Game, who uuid.UUID) []string {
	c := effectstest.LatestOptionPickFor(g, who)
	if c == nil {
		return nil
	}
	var out []string
	for _, o := range c.PickOptions {
		out = append(out, o.Label)
	}
	return out
}

func s906Toys(g *game.Game, p uuid.UUID) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == p && c.IsToken() && c.Name == "Fblthp Toy" && c.HasSubtype("Fblthp") && c.HasSubtype("Toy") &&
			c.IsArtifact() && c.IsCreature() && c.Power == 1 && c.Toughness == 1 && len(c.Colors) == 0 {
			n++
		}
	}
	return n
}

// Every player gets three @; the planar controller is asked first and keeps
// being asked until they stop or run out; then the next player in turn
// order. @@ draws a card, @ makes a 1/1 colourless Fblthp Toy, and only what
// a player can afford is offered.
func TestS906YourTurnAtTheMerchBoothEachPlayerSpendsTheirAt(t *testing.T) {
	g, _ := encounterPhenomenon(t, phMerchTurn)
	order := effects.PlayersInTurnOrderFrom(g, g.Seats[g.Turn.ActiveSeat].ID)
	hands := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		hands[p.ID] = p.Hand.Size()
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range order {
		if got := s906At(g, p); got != 3 {
			t.Fatalf("player has %d @, want 3", got)
		}
	}
	first, second, third, fourth := order[0], order[1], order[2], order[3]
	if effectstest.LatestOptionPickFor(g, second) != nil {
		t.Fatal("the second player was asked before the first")
	}
	// The first player: @@ draws, then @ makes a Toy (no @@ left to offer).
	s906Spend(t, g, first, "@@")
	if got := s906Offered(g, first); len(got) != 2 {
		t.Fatalf("with one @ left the first player is offered %v, want the token and stop", got)
	}
	s906Spend(t, g, first, "@ —")
	// The second player: three Toys.
	for range 3 {
		s906Spend(t, g, second, "@ —")
	}
	// The third player stops at once; the fourth spends one then stops.
	s906Spend(t, g, third, "Stop")
	s906Spend(t, g, fourth, "@ —")
	s906Spend(t, g, fourth, "Stop")
	if len(g.PendingChoices) != 0 {
		t.Fatalf("questions left open: %+v", g.PendingChoices)
	}
	// The planar controller planeswalks away once the questions are over.
	g.RunStateChecksForTest()
	requirePlaneswalkedAway(t, g, phMerchTurn)
	want := map[uuid.UUID][3]int{ // @ left, cards drawn, Toys
		first: {0, 1, 1}, second: {0, 0, 3}, third: {3, 0, 0}, fourth: {2, 0, 1},
	}
	for p, w := range want {
		pl := g.PlayerByIDForEffect(p)
		if got := s906At(g, p); got != w[0] {
			t.Errorf("%s has %d @, want %d", pl.Name, got, w[0])
		}
		if got := pl.Hand.Size() - hands[p]; got != w[1] {
			t.Errorf("%s drew %d, want %d", pl.Name, got, w[1])
		}
		if got := s906Toys(g, p); got != w[2] {
			t.Errorf("%s has %d Fblthp Toys, want %d", pl.Name, got, w[2])
		}
	}
}

// A table waiting on an @ question is a restore point, and the restored
// question carries on where it was.
func TestS906YourTurnAtTheMerchBoothQuestionIsARestorePoint(t *testing.T) {
	g, _ := encounterPhenomenon(t, phMerchTurn)
	order := effects.PlayersInTurnOrderFrom(g, g.Seats[g.Turn.ActiveSeat].ID)
	effectstest.PassPriorityAroundTable(t, g)
	s906Spend(t, g, order[0], "Stop")
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var snap game.GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	r, err := snap.RestoreStrict()
	if err != nil {
		t.Fatalf("not a restore point: %v", err)
	}
	s906Spend(t, r, order[1], "@@")
	s906Spend(t, r, order[1], "Stop")
	if effectstest.LatestOptionPickFor(r, order[2]) == nil {
		t.Fatal("the restored table did not go on to the third player")
	}
	if got := s906At(r, order[1]); got != 1 {
		t.Fatalf("the second player has %d @ after the restore, want 1", got)
	}
}
