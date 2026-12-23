package mcpseat

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// seatWithDeck joins, installs the fake's deck and returns the seat.
func seatWithDeck(t *testing.T, f *fakeServer) *testSeat {
	t.Helper()
	f.mu.Lock()
	f.deckCards = []map[string]any{
		{"name": "Test Commander", "count": 1, "scryfall_id": "c", "type_line": "Legendary Creature", "mana_cost": "{3}{W}", "commander": true},
		{"name": "Swords to Plowshares", "count": 1, "scryfall_id": "s", "type_line": "Instant", "mana_cost": "{W}"},
		{"name": "Ondu Inversion // Ondu Skyruins", "count": 1, "scryfall_id": "o", "type_line": "Sorcery // Land", "mana_cost": "{6}{W}{W}"},
		{"name": "Plains", "count": 30, "scryfall_id": "p", "type_line": "Basic Land — Plains"},
	}
	f.mu.Unlock()
	s := newTestSeat(t, nil)
	joinFake(t, f, s)
	if r, _ := s.SetDeck(context.Background(), SetDeckInput{Deck: DeckInput{ID: "mono-white"}}); r.IsError {
		t.Fatalf("set_deck: %s", r.Text)
	}
	return s
}

func show(t *testing.T, f *fakeServer, s *testSeat, v protocol.GameView, moves []legal.Move) {
	t.Helper()
	f.setState(v, moves, false)
	waitFor(t, "the new view", func() bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.view != nil && s.view.State == v.State && len(s.view.Battlefield.Cards) == len(v.Battlefield.Cards)
	})
}

func TestDeckListsTheSeatsDeckThenWhatIsUnseen(t *testing.T) {
	f := newFakeServer(t)
	s := seatWithDeck(t, f)
	r, _ := s.Deck(context.Background(), DeckToolInput{})
	for _, want := range []string{"commander: Test Commander {3}{W}", "Instant (1): Swords to Plowshares {W}", "Sorcery (1): Ondu Inversion // Ondu Skyruins", "Land (30): Plains x30"} {
		if !strings.Contains(r.Text, want) {
			t.Errorf("missing %q in\n%s", want, r.Text)
		}
	}

	v := activeView(f)
	me := f.playerID.String()
	v.Seats[0].Hand.Cards = []protocol.CardView{{InstanceID: "1", Name: "Plains", Owner: me}, {InstanceID: "2", Name: "Swords to Plowshares", Owner: me}}
	v.Battlefield.Cards = []protocol.CardView{
		{InstanceID: "3", Name: "Ondu Skyruins", Owner: me, Controller: me},
		{InstanceID: "4", Name: "Plains", Owner: f.oppID.String(), Controller: f.oppID.String()},
		{InstanceID: "5", Name: "Copied Thing", Owner: me, Controller: me},
		{InstanceID: "6", Name: "Soldier", Owner: me, Controller: me, IsToken: true},
	}
	// A search shows library cards: they are still unseen in the list.
	v.PendingChoices = []protocol.PendingChoiceView{{ID: "q", Kind: "search_library", Chooser: me, Options: []protocol.CardView{{InstanceID: "9", Name: "Plains", Owner: me}}}}
	show(t, f, s, v, nil)
	r, _ = s.Deck(context.Background(), DeckToolInput{})
	if !strings.Contains(r.Text, "Land (29): Plains x29") || strings.Contains(r.Text, "Swords") || strings.Contains(r.Text, "Ondu") {
		t.Errorf("the unseen list is wrong:\n%s", r.Text)
	}
	if !strings.Contains(r.Text, "1 of your cards in view did not match") {
		t.Errorf("the unmatched copy is not said:\n%s", r.Text)
	}
}

func TestARestartedBinaryStillKnowsItsDeck(t *testing.T) {
	f := newFakeServer(t)
	s := seatWithDeck(t, f)
	s.Close()
	again := newTestSeat(t, func(c *Config) { c.StateDir = s.cfg.StateDir })
	if r, _ := again.Join(context.Background(), JoinInput{InviteURL: f.inviteURL()}); r.IsError {
		t.Fatal(r.Text)
	}
	if r, _ := again.Deck(context.Background(), DeckToolInput{}); r.IsError || !strings.Contains(r.Text, "Plains x30") {
		t.Errorf("the deck was forgotten:\n%s", r.Text)
	}
}

func TestDeckSaysWhenTheListIsUnknown(t *testing.T) {
	f := newFakeServer(t)
	s := newTestSeat(t, nil)
	joinFake(t, f, s)
	if r, _ := s.Deck(context.Background(), DeckToolInput{}); !r.IsError || !strings.Contains(r.Text, "does not know its deck list") {
		t.Errorf("got %q", r.Text)
	}
}

func TestCardTakesSeveralAZoneAndADeckName(t *testing.T) {
	f := newFakeServer(t)
	s := seatWithDeck(t, f)
	ctx := context.Background()
	v := activeView(f)
	v.Seats[0].Hand.Cards = []protocol.CardView{
		{InstanceID: "1", Name: "Grizzly Bears", ScryfallID: "g"}, {InstanceID: "2", Name: "Grizzly Bears", ScryfallID: "g"},
		{InstanceID: "3", Name: "Plains", TypeLine: "Basic Land — Plains", ScryfallID: "p"}, {InstanceID: "4", Name: "Ogre", ScryfallID: "o"},
	}
	v.Battlefield.Cards = []protocol.CardView{{InstanceID: "t", Name: "Egg", IsToken: true, TypeLine: "Token Creature", Toughness: 1, TokenText: "When this creature dies, draw a card.", Controller: f.playerID.String()}}
	show(t, f, s, v, nil)

	r, _ := s.Card(ctx, CardInput{Zone: "hand"})
	if strings.Count(r.Text, "Grizzly Bears (hand)") != 1 || !strings.Contains(r.Text, "Ogre (hand)") || strings.Contains(r.Text, "Plains") {
		t.Errorf("zone hand:\n%s", r.Text)
	}
	r, _ = s.Card(ctx, CardInput{Refs: []string{"egg", "swords to plowshares", "Nothing Such"}})
	for _, want := range []string{"text: When this creature dies, draw a card.", "Swords to Plowshares (in your deck list)", `no card "Nothing Such" is visible`} {
		if !strings.Contains(r.Text, want) {
			t.Errorf("missing %q in\n%s", want, r.Text)
		}
	}
	for _, bad := range []CardInput{{}, {Ref: "Egg", Zone: "hand"}, {Zone: "library"}, {Refs: make([]string, maxCardRefs+1)}} {
		if r, _ := s.Card(ctx, bad); !r.IsError {
			t.Errorf("%+v was accepted: %s", bad, r.Text)
		}
	}
}

func TestACardZonePastTheCapNamesTheRest(t *testing.T) {
	v := &protocol.GameView{}
	for i := 0; i < maxCardRefs+3; i++ {
		v.Battlefield.Cards = append(v.Battlefield.Cards, protocol.CardView{InstanceID: uuid.NewString(), Name: fmt.Sprintf("Token %d", i)})
	}
	s := newTestSeat(t, nil)
	s.mu.Lock()
	s.sess, s.view = &savedSession{}, v
	s.mu.Unlock()
	r, _ := s.Card(context.Background(), CardInput{Zone: "battlefield"})
	if !strings.Contains(r.Text, "not shown, ask for them with refs: Token 20, Token 21, Token 22") {
		t.Errorf("the cut is silent:\n%s", r.Text)
	}
}

func TestActWithWaitReturnsTheNextDecision(t *testing.T) {
	f := newFakeServer(t)
	s := newTestSeat(t, nil)
	joinFake(t, f, s)
	ctx := context.Background()
	v := activeView(f)
	f.setState(v, twoChoices(f), false)
	token, _ := decisionWindow(t, s)
	f.mu.Lock()
	f.onAction = func(protocol.ActionPayload) string { f.setState(v, twoChoices(f), false); return "ack" }
	f.mu.Unlock()
	r, _ := s.Act(ctx, ActInput{Window: token, Move: 0, WaitS: 5})
	if !strings.HasPrefix(r.Text, "status: accepted\nseq: ") || !strings.Contains(r.Text, "\n\nNEXT\nstatus: decision\nwindow: ") {
		t.Fatalf("act with wait_s:\n%s", r.Text)
	}
	next := field2(r.Text, "window: ")
	if next == token || next == "" {
		t.Errorf("the next window is %q, was %q", next, token)
	}

	// A refusal comes back at once, with nothing after it.
	f.mu.Lock()
	f.onAction = func(protocol.ActionPayload) string { return "error" }
	f.mu.Unlock()
	r, _ = s.Act(ctx, ActInput{Window: next, Move: 0, WaitS: 5})
	if !strings.HasPrefix(r.Text, "status: rejected") || strings.Contains(r.Text, "NEXT") {
		t.Errorf("a refused act waited:\n%s", r.Text)
	}
	// Bad waiting arguments send nothing.
	n := f.actionCount()
	for _, in := range []ActInput{{Window: next, PassUntil: "smart"}, {Window: next, WaitS: 5, PassUntil: "forever"}} {
		if r, _ := s.Act(ctx, in); !r.IsError {
			t.Errorf("%+v was accepted: %s", in, r.Text)
		}
	}
	if f.actionCount() != n {
		t.Error("an act with bad waiting arguments was sent")
	}
}

func field2(text, key string) string {
	for _, l := range strings.Split(text, "\n") {
		if v, ok := strings.CutPrefix(l, key); ok {
			return v
		}
	}
	return ""
}

// The last cut a board can take is from the end, and it must not reach
// what the seat is deciding about.
func TestAnOverfullBoardKeepsItsStackAndChoices(t *testing.T) {
	me := uuid.NewString()
	v := bigBoard(me)
	v.StackItems = []protocol.StackItemView{{ID: "i", Kind: "spell", Controller: v.Seats[1].ID, Label: "Damnation"}}
	v.PendingChoices = []protocol.PendingChoiceView{{ID: "q", Kind: "confirm", Chooser: me}}
	board := compactBoard(v, me, nil, sinceLog{}, nil)
	if len(board) > budgetCompact {
		t.Fatalf("%d bytes", len(board))
	}
	for _, want := range []string{"Damnation", "YOU OWE A CHOICE: confirm [id q]"} {
		if !strings.Contains(board, want) {
			t.Errorf("the budget cut %q:\n%s", want, board)
		}
	}
}
