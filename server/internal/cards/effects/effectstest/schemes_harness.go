package effectstest

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// schemes_harness.go is the test table for scheme cards (ADR 0231, GAP7
// seam S7-19, #6479): a started four-seat Commander game whose active
// player is made the archenemy, with the scheme under test on top of the
// scheme deck and filler schemes with no catalog row under it. The test
// then plays the real entry: AdvanceToMain reaches the precombat main
// phase, whose turn-based action sets the top scheme in motion (CR 904.9),
// and the scheme's abilities work from the command zone through the
// engine's own walks.

// SchemeFixture is one scheme card as the card database would build it.
type SchemeFixture struct {
	Oracle, Name string
	Ongoing      bool
}

func schemeTemplate(oracle, name string, ongoing bool) game.Card {
	c := game.NewCard(name, uuid.Nil)
	c.OracleID = oracle
	c.TypeLine = "Scheme"
	if ongoing {
		c.TypeLine = "Ongoing Scheme"
	}
	c.Layout = "scheme"
	return c
}

// NewSchemeGame is a started four-seat game, the hands kept and the cursor
// on the starting player's turn-1 draw step, whose active player is the
// archenemy with `scheme` on top of a scheme deck of eleven. It returns
// the game and the archenemy. Nothing has been set in motion yet.
func NewSchemeGame(t *testing.T, scheme SchemeFixture) (*game.Game, *game.Player) {
	t.Helper()
	return NewSchemeGameDeck(t, scheme)
}

// NewSchemeGameDeck is NewSchemeGame with several schemes on top of the
// scheme deck, the first on top, then the ten fillers.
func NewSchemeGameDeck(t *testing.T, top ...SchemeFixture) (*game.Game, *game.Player) {
	t.Helper()
	g := game.NewGame()
	for i := range 4 {
		deck := make([]game.Card, 20)
		for j := range deck {
			deck[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for i := range g.Seats {
		p := g.Seats[(g.StartingSeat+i)%len(g.Seats)]
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	for i := 0; g.Turn.Step != game.StepDraw; i++ {
		if i >= 8 {
			t.Fatalf("never reached the turn-1 draw step (stuck at %v)", g.Turn.Step)
		}
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	arch := g.Seats[g.Turn.ActiveSeat]
	var cards []game.Card
	for _, fx := range top {
		cards = append(cards, schemeTemplate(fx.Oracle, fx.Name, fx.Ongoing))
	}
	for i := range 10 {
		name := fmt.Sprintf("Filler Scheme %02d", i+1)
		cards = append(cards, schemeTemplate(uuid.NewSHA1(uuid.NameSpaceOID, []byte(name)).String(), name, false))
	}
	g.InstallSchemeDeckForTest(arch.ID, cards)
	return g, arch
}

// SchemeID is the instance ID of the scheme with `oracle`, face up or in
// `arch`'s scheme deck.
func SchemeID(g *game.Game, arch *game.Player, oracle string) uuid.UUID {
	for _, c := range g.SchemesOf(arch.ID) {
		if c.OracleID == oracle {
			return c.InstanceID
		}
	}
	for _, c := range arch.SchemeDeckCards() {
		if c.OracleID == oracle {
			return c.InstanceID
		}
	}
	return uuid.Nil
}

// SchemeFaceUp reports whether the scheme with `oracle` is face up.
func SchemeFaceUp(g *game.Game, arch *game.Player, oracle string) bool {
	for _, c := range g.SchemesOf(arch.ID) {
		if c.OracleID == oracle {
			return true
		}
	}
	return false
}

// ItemsFromScheme counts the waiting and stacked items whose source is the
// scheme `id`.
func ItemsFromScheme(g *game.Game, id uuid.UUID) int {
	return ItemsFromPlane(g, id)
}
