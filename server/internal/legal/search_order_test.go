package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// #8154: a search that can find any card offers MaxExpansionPerSource
// picks, and without an order they are the library's first twelve.
// Options.OrderSearch puts the cards the seat ranks highest first, so the
// last card of a 30-card library is on offer; with no hook the list is
// what it always was.
func TestSearchOffersTheBestCardsFirst(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	clearHand(active)
	active.Library.Cards = nil
	var ids []uuid.UUID
	for i := range 30 {
		c := game.Card{Name: "Card " + string(rune('A'+i)), TypeLine: "Creature — Bear", Power: 2, Toughness: 2}
		c.InstanceID, c.Owner, c.Controller = uuid.New(), active.ID, active.ID
		active.Library.PushTop(c)
		ids = append(ids, c.InstanceID)
	}
	openSearchPrompt(t, g, game.SearchLibrarySpec{
		Player: active.ID, Pred: func(game.Card) bool { return true },
		Dest: game.ZoneGraveyard, Limit: 1, Shuffle: true,
	})
	offered := func(opts legal.Options) map[uuid.UUID]bool {
		_, takes := choiceMoves(legal.EnumerateForWithOptions(g, active.ID, opts))
		out := map[uuid.UUID]bool{}
		for _, m := range takes {
			for _, id := range pickedCardIDs(t, m) {
				out[id] = true
			}
		}
		return out
	}
	plain := offered(legal.Options{})
	if len(plain) >= len(ids) {
		t.Fatalf("the cap should cut a 30-card search, offered %d", len(plain))
	}
	var best uuid.UUID
	for _, id := range ids {
		if !plain[id] {
			best = id
			break
		}
	}
	if best == uuid.Nil {
		t.Fatal("no card was cut")
	}
	order := func(c legal.TargetCandidate) float64 {
		if c.ID == best {
			return 1
		}
		return 0
	}
	got := offered(legal.Options{OrderSearch: order})
	if !got[best] {
		t.Error("the card the seat ranks highest is not on offer")
	}
	if len(got) != len(plain) {
		t.Errorf("the hook changed how many picks are offered: %d, want %d", len(got), len(plain))
	}
}
