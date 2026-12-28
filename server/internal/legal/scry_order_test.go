package legal_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// scryAnswer is a scry's or a surveil's answer as the enumerator wrote it.
type scryAnswer struct {
	Top, Away []string
}

// scryAnswers is every scry or surveil answer offered to the seat.
func scryAnswers(t *testing.T, moves []legal.Move) []scryAnswer {
	t.Helper()
	var out []scryAnswer
	for _, m := range moves {
		if m.Kind != legal.KindChoice {
			continue
		}
		var p struct {
			TopOrder  []string `json:"top_order"`
			Bottom    []string `json:"bottom"`
			Graveyard []string `json:"graveyard"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatal(err)
		}
		out = append(out, scryAnswer{Top: p.TopOrder, Away: append(p.Bottom, p.Graveyard...)})
	}
	return out
}

// scryTable puts three cards on top of seat 0's library and opens a scry 3
// (or a surveil 3) over them. ids is top first.
func scryTable(t *testing.T, surveil bool) (*game.Game, uuid.UUID, []uuid.UUID) {
	t.Helper()
	g := newTable(t)
	me := g.Seats[0]
	for _, name := range []string{"C", "B", "A"} {
		c := game.Card{Name: "Card " + name, TypeLine: "Sorcery"}
		c.InstanceID, c.Owner, c.Controller = uuid.New(), me.ID, me.ID
		me.Library.PushTop(c)
	}
	var ids []uuid.UUID
	for i := range 3 {
		ids = append(ids, me.Library.Cards[len(me.Library.Cards)-1-i].InstanceID)
	}
	g.WithWriteLock(func() {
		if surveil {
			g.SurveilKeyedForEffect(me.ID, uuid.Nil, 3, game.KeyedTail{})
		} else {
			g.ScryForEffect(me.ID, uuid.Nil, 3)
		}
	})
	return g, me.ID, ids
}

// #9141: with the seat's ranking, a scry 3 also offers each prefix of the
// ranked cards kept best first, so the best card can be drawn first and
// two of three can go to the bottom. Without the hook the answers are the
// four shapes they always were.
func TestScryOffersTheRankedKeeps(t *testing.T) {
	for _, surveil := range []bool{false, true} {
		g, me, ids := scryTable(t, surveil)
		if len(g.PendingChoices) != 1 {
			t.Fatalf("surveil %v: %d pending choices, want the one", surveil, len(g.PendingChoices))
		}
		if got := g.PendingChoices[0].ScryCards; !slices.Equal(got, ids) {
			t.Fatalf("surveil %v: setup: the prompt shows %v, want %v", surveil, got, ids)
		}
		s := func(id uuid.UUID) string { return id.String() }
		plain := scryAnswers(t, legal.EnumerateFor(g, me))
		if len(plain) != 5 {
			t.Fatalf("surveil %v: %d answers without the hook, want keep all, all away and three of one away", surveil, len(plain))
		}
		// The bottom card is the one the seat wants, the top one it
		// wants least.
		rank := map[uuid.UUID]float64{ids[0]: -1, ids[1]: 0, ids[2]: 1}
		got := scryAnswers(t, legal.EnumerateForWithOptions(g, me, legal.Options{OrderSearch: func(c legal.TargetCandidate) float64 { return rank[c.ID] }}))
		want := []scryAnswer{
			{Top: []string{s(ids[2])}, Away: []string{s(ids[1]), s(ids[0])}},
			{Top: []string{s(ids[2]), s(ids[1])}, Away: []string{s(ids[0])}},
			{Top: []string{s(ids[2]), s(ids[1]), s(ids[0])}, Away: []string{}},
			// Keep all with each card pulled to the front: B, and C
			// (C, A, B, as the ranking's C, B, A is already offered).
			{Top: []string{s(ids[1]), s(ids[0]), s(ids[2])}, Away: []string{}},
			{Top: []string{s(ids[2]), s(ids[0]), s(ids[1])}, Away: []string{}},
		}
		if len(got) != len(plain)+len(want) {
			t.Fatalf("surveil %v: %d answers with the hook, want %d: %v", surveil, len(got), len(plain)+len(want), got)
		}
		for i, w := range want {
			a := got[len(plain)+i]
			if !slices.Equal(a.Top, w.Top) || !slices.Equal(a.Away, w.Away) {
				t.Errorf("surveil %v: ranked answer %d is %v, want %v", surveil, i, a, w)
			}
		}
		// A ranking that prices every card the same adds nothing.
		flat := scryAnswers(t, legal.EnumerateForWithOptions(g, me, legal.Options{OrderSearch: func(legal.TargetCandidate) float64 { return 0 }}))
		if len(flat) != len(plain) {
			t.Errorf("surveil %v: a flat ranking offered %d answers, want the %d plain ones", surveil, len(flat), len(plain))
		}
	}
}

// Every ranked answer is one the engine takes: the kept card is the next
// draw, and the other two are under the library.
func TestScryRankedKeepIsAccepted(t *testing.T) {
	g, me, ids := scryTable(t, false)
	rank := map[uuid.UUID]float64{ids[0]: -1, ids[1]: 0, ids[2]: 1}
	var params []byte
	for _, m := range legal.EnumerateForWithOptions(g, me, legal.Options{OrderSearch: func(c legal.TargetCandidate) float64 { return rank[c.ID] }}) {
		if m.Kind == legal.KindChoice && m.Label == "Scry 3: keep Card C on top, the rest on the bottom" {
			params = m.Params
		}
	}
	if params == nil {
		t.Fatal("no ranked keep of Card C alone")
	}
	var p struct {
		TopOrder []uuid.UUID `json:"top_order"`
		Bottom   []uuid.UUID `json:"bottom"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		t.Fatal(err)
	}
	if err := g.ResolveScry(g.PendingChoices[0].ID, me, p.Bottom, p.TopOrder); err != nil {
		t.Fatalf("the engine refused the ranked answer: %v", err)
	}
	lib := g.Seats[0].Library.Cards
	if top := lib[len(lib)-1].InstanceID; top != ids[2] {
		t.Errorf("the top card is %v, want Card C", top)
	}
	if lib[0].InstanceID == ids[2] || lib[1].InstanceID == ids[2] {
		t.Error("Card C went under the library")
	}
}
