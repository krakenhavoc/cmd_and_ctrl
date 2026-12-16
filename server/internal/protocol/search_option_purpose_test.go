package protocol

import (
	"testing"

	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects" // Raffine's Tower
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// search_option_purpose_test.go — #6634: a library search's
// options carry the card's purpose, as a hand card's do, so the searcher
// can tell a land that enters tapped from one that does not.

const raffinesTowerOracle = "6e9ef5ef-6aed-4d3e-a59b-9e3dc8740b1b"

func TestSearchOptionsCarryLandEntry(t *testing.T) {
	g := buildActiveGame(t)
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	searcher, opponent := g.Seats[0], g.Seats[1]
	tower := game.NewCard("Raffine's Tower", searcher.ID)
	tower.TypeLine = "Land — Plains Island Swamp"
	tower.OracleID = raffinesTowerOracle
	tower.Controller = searcher.ID
	searcher.Library.Cards = nil
	searcher.Library.PushTop(tower)
	island := game.NewCard("Island", searcher.ID)
	island.TypeLine = "Basic Land — Island"
	island.Controller = searcher.ID
	searcher.Library.PushTop(island)

	var err error
	g.WithWriteLock(func() {
		g.PendingChoices = nil
		err = g.SearchLibraryForEffect(searcher.ID, nil, game.ZoneBattlefield, 1, false, true)
	})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	mine := FilterViewFor(ViewOfGame(g), searcher.ID.String())
	if len(mine.PendingChoices) != 1 || len(mine.PendingChoices[0].Options) != 2 {
		t.Fatalf("searcher sees %+v, want one choice with two options", mine.PendingChoices)
	}
	for _, opt := range mine.PendingChoices[0].Options {
		if opt.Name == "Raffine's Tower" && (opt.Purpose == nil || opt.Purpose.LandEntry != "tapped") {
			t.Errorf("Raffine's Tower option purpose = %+v, want land_entry tapped", opt.Purpose)
		}
	}
	theirs := FilterViewFor(ViewOfGame(g), opponent.ID.String())
	for _, ch := range theirs.PendingChoices {
		if len(ch.Options) != 0 {
			t.Errorf("the opponent sees the search's options: %+v", ch.Options)
		}
	}
}
