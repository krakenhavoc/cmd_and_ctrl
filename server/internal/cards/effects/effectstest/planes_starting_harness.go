package effectstest

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// NewStartingPlaneGame is NewPlaneGame's twin for a plane that must be the
// STARTING plane (CR 901.5): a started four-seat Planechase game whose
// planar deck has `plane` on top as the hands are kept, so it is turned
// face up as the game begins and is face up for the first upkeep of the
// game. The cursor is left where keeping the hands leaves it; nothing of
// the plane has been answered.
func NewStartingPlaneGame(t *testing.T, plane PlaneFixture) *game.Game {
	t.Helper()
	cards := []game.Card{planeTemplate(plane.Oracle, plane.Name, plane.TypeLine)}
	for i := range game.MinCommunalPlanarDeck(4) {
		name := fmt.Sprintf("Filler Plane %02d", i+1)
		cards = append(cards, planeTemplate(uuid.NewSHA1(uuid.NameSpaceOID, []byte(name)).String(), name, "Plane — Testworld"))
	}
	slices.SortFunc(cards, func(a, b game.Card) int { return strings.Compare(a.OracleID, b.OracleID) })
	prev := game.PlanarCards
	game.PlanarCards = fakePlanes(cards)
	t.Cleanup(func() { game.PlanarCards = prev })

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
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{Planechase: &on}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	g.WithWriteLock(func() {
		c, err := g.PlanarDeck.Remove(PlaneID(g, plane.Oracle))
		if err != nil {
			t.Fatalf("%s is not in the planar deck at the start: %v", plane.Name, err)
		}
		g.PlanarDeck.PushTop(c)
	})
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	if _, ok := FaceUpPlane(g, plane.Oracle); !ok {
		t.Fatalf("%s is not the starting plane", plane.Name)
	}
	return g
}
