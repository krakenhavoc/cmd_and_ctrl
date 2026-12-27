package deckcoverage

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deck"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #8353: the four Un cards with half or infinite mana are named by the
// deck check with what they can't do, and a deck request never asks for
// them.
func TestOutOfScopeCardsSayWhatTheyCantDoAndAreNotRequested(t *testing.T) {
	idx, tc := TestingIndex(t)
	legal := map[string]string{"commander": "not_legal"}
	for _, c := range []cards.Card{
		{Name: "Little Girl", OracleID: uuid.MustParse("b0d1c34c-30f1-4c07-9527-38b49231eb9f"), ManaCost: "{HW}", TypeLine: "Creature — Human Child"},
		{Name: "Mons's Goblin Waiters", OracleID: uuid.MustParse("20578bbb-7dc9-4ea1-a974-fa149b0e6438"), ManaCost: "{R}", TypeLine: "Creature — Goblin Waiter", OracleText: "Sacrifice a creature or land: Add {HR}."},
		{Name: "Mox Lotus", OracleID: uuid.MustParse("6b3d54a0-278a-4785-a508-8ed928425356"), ManaCost: "{15}", TypeLine: "Artifact", OracleText: "{T}: Add {∞}.\n{100}: Add one mana of any color."},
		{Name: "Urza's Fun House", OracleID: uuid.MustParse("6538fb05-7cc6-4bb9-9b57-11f4f07b5e59"), TypeLine: "Land — Urza's", OracleText: "{T}: Add {C}."},
	} {
		c.ID, c.Legalities = uuid.New(), legal
		idx.Put(c)
	}
	entries := []deck.Entry{
		{Name: tc.Commander, Count: 1, IsCommander: true},
		{Name: "Little Girl", Count: 1},
		{Name: "Mons's Goblin Waiters", Count: 1},
		{Name: "Mox Lotus", Count: 1},
		{Name: "Urza's Fun House", Count: 1},
	}
	r, err := Build(idx, Deck{Entries: entries})
	if err != nil {
		t.Fatal(err)
	}
	manual := r.CardsIn(Manual)
	if len(manual) != 4 {
		t.Fatalf("manual cards = %+v, want the four", manual)
	}
	for _, c := range manual {
		oos, ok := game.OutOfScope(c.OracleID)
		if !ok || !c.OutOfScope || len(c.Caveats) != 1 || c.Caveats[0] != oos.Note || !strings.HasPrefix(oos.Note, "This card can't ") {
			t.Errorf("%s = %+v", c.Name, c)
		}
	}
	if r.Needed() {
		t.Error("a deck whose only gaps are out of scope has nothing to request")
	}

	r, err = Build(idx, Deck{Entries: append(entries, deck.Entry{Name: tc.Manual, Count: 1})})
	if err != nil {
		t.Fatal(err)
	}
	if got := r.Requestable(Manual); len(got) != 1 || got[0].Name != tc.Manual {
		t.Errorf("requestable = %+v, want only %s", got, tc.Manual)
	}
	if !r.Needed() {
		t.Error("the other manual card is still worth a request")
	}
}
