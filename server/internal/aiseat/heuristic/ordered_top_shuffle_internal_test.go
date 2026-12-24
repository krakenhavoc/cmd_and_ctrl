package heuristic

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ordered_top_shuffle_internal_test.go covers Config.KeepOrderedTop
// (#7410, ordered_top_shuffle.go).

// orderThenShuffle has one policy answer the ordering prompt in `in`, then
// the "may shuffle" confirm that follows it. It returns the card left on
// top and whether the bot shuffled.
func orderThenShuffle(t *testing.T, cfg Config, in aiseat.Input, hint bool) (string, bool) {
	t.Helper()
	pol := NewWithConfig(cfg)
	d, err := pol.Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	order := in.View.PendingChoices[0]
	first := decode[choiceParams](in.Moves[d.Index].Params).TopOrder[0]
	top := ""
	for _, c := range order.Options {
		if c.InstanceID == first {
			top = c.Name
		}
	}

	const id = "00000000-0000-0000-0000-0000000000aa"
	ask := in
	ask.View.PendingChoices = []protocol.PendingChoiceView{{
		ID: id, Kind: choiceConfirm, Chooser: order.Chooser, FromPlayer: order.FromPlayer, Count: 1,
		Source: order.Source, Reason: "shuffle?", AcceptLabel: "Shuffle", DeclineLabel: "Leave it",
		AcceptShufflesOrderedTop: hint,
	}}
	ask.Moves = nil
	for _, yes := range []bool{true, false} {
		params, err := json.Marshal(map[string]any{"choice_id": id, "apply": yes})
		if err != nil {
			t.Fatal(err)
		}
		ask.Moves = append(ask.Moves, legal.Move{Type: legal.TypeResolveChoice, Player: in.Seat, Kind: legal.KindChoice, Params: params})
	}
	d, err = pol.Decide(context.Background(), ask)
	if err != nil {
		t.Fatal(err)
	}
	return top, d.Index == 0
}

func shuffleAlways() Config {
	c := DefaultConfig()
	c.KeepOrderedTop = false
	return c
}

// portentWindow is judged38's judged-5fa5fa11-1449-s2: the bot's Portent at
// heuristic1 sees Flaming Tyrannosaurus, Contest of Claws and a Mountain.
func portentWindow(t *testing.T) aiseat.Input {
	t.Helper()
	f, err := os.Open("../suite/testdata/strength/judged-5fa5fa11-1449-s2.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	var pos struct {
		Input aiseat.Input `json:"input"`
	}
	if err := json.NewDecoder(zr).Decode(&pos); err != nil {
		t.Fatal(err)
	}
	return pos.Input
}

// The window's next decision: the Mountain left on top stays there.
func TestPortentKeepsTheWeakCardItLeftOnTop(t *testing.T) {
	in := portentWindow(t)
	if top, shuffled := orderThenShuffle(t, DefaultConfig(), in, true); top != "Mountain" || shuffled {
		t.Errorf("left %s on top, shuffled %v; want the Mountain kept", top, shuffled)
	}
	if _, shuffled := orderThenShuffle(t, shuffleAlways(), in, true); !shuffled {
		t.Error("switch off kept the order; the test no longer shows the difference")
	}
	if _, shuffled := orderThenShuffle(t, DefaultConfig(), in, false); !shuffled {
		t.Error("a confirm without the hint was read as Portent's")
	}
}

// Three strong cards on an opponent's library: even the weakest is better
// for them than a random draw, so the shuffle is taken.
func TestPortentShufflesAwayThreeStrongCards(t *testing.T) {
	in := portentWindow(t)
	opts := append([]protocol.CardView(nil), in.View.PendingChoices[0].Options...)
	for i := range opts {
		id := opts[i].InstanceID
		opts[i] = in.View.PendingChoices[0].Options[0]
		opts[i].InstanceID = id
	}
	in.View.PendingChoices = append([]protocol.PendingChoiceView(nil), in.View.PendingChoices...)
	in.View.PendingChoices[0].Options = opts
	if top, shuffled := orderThenShuffle(t, DefaultConfig(), in, true); !shuffled {
		t.Errorf("kept %s on top of an opponent's library", top)
	}
}

// ponderWindow is seat "me" on eight lands, asked to order three cards of
// its own library.
func ponderWindow(t *testing.T, cards ...protocol.CardView) aiseat.Input {
	t.Helper()
	seat := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	me := seat.String()
	v := protocol.GameView{State: "active", Seats: []protocol.PlayerView{{
		ID: me, Life: 40, Library: protocol.ZoneView{Kind: "library", Count: 60},
	}}}
	for i := 0; i < 8; i++ {
		v.Battlefield.Cards = append(v.Battlefield.Cards, protocol.CardView{
			InstanceID: uuid.NewString(), Name: "Island", Owner: me, Controller: me, TypeLine: "Basic Land — Island",
		})
	}
	var ids []string
	for i := range cards {
		cards[i].InstanceID, cards[i].Owner, cards[i].Controller, cards[i].KnownByYou = uuid.NewString(), me, me, true
		ids = append(ids, cards[i].InstanceID)
	}
	const id = "00000000-0000-0000-0000-0000000000bb"
	v.PendingChoices = []protocol.PendingChoiceView{{
		ID: id, Kind: "look_at_top", Chooser: me, FromPlayer: me, Count: 3,
		Source: "00000000-0000-0000-0000-0000000000cc", Options: cards,
	}}
	in := aiseat.Input{View: v, Seat: seat}
	for i := range ids {
		order := []string{ids[i]}
		for j := range ids {
			if j != i {
				order = append(order, ids[j])
			}
		}
		params, err := json.Marshal(map[string]any{"choice_id": id, "top_order": order})
		if err != nil {
			t.Fatal(err)
		}
		in.Moves = append(in.Moves, legal.Move{Type: legal.TypeResolveChoice, Player: seat, Kind: legal.KindChoice, Params: params})
	}
	return in
}

func TestPonderKeepsAGoodTopAndShufflesThreePoorCards(t *testing.T) {
	island := protocol.CardView{Name: "Island", TypeLine: "Basic Land — Island"}
	dragon := protocol.CardView{Name: "Dragon", TypeLine: "Creature — Dragon", ManaCost: "{4}{U}{U}", Power: 6, Toughness: 6}

	good := ponderWindow(t, dragon, island, island)
	if top, shuffled := orderThenShuffle(t, DefaultConfig(), good, true); top != "Dragon" || shuffled {
		t.Errorf("left %s on top, shuffled %v; want the Dragon kept", top, shuffled)
	}
	if _, shuffled := orderThenShuffle(t, shuffleAlways(), good, true); !shuffled {
		t.Error("switch off kept the order; the test no longer shows the difference")
	}
	// A flooded bot looks at three more lands.
	if top, shuffled := orderThenShuffle(t, DefaultConfig(), ponderWindow(t, island, island, island), true); !shuffled {
		t.Errorf("kept %s on top over a random card", top)
	}
}

// What the bot's own library holds is hidden: naming its cards in the view
// changes nothing.
func TestOrderedTopReadsNoLibraryCard(t *testing.T) {
	in := portentWindow(t)
	p := New()
	for _, owner := range []string{in.Seat.String(), in.View.PendingChoices[0].Options[0].Owner} {
		with := p.libraryMean(p.newState(in), owner)
		bare := in
		bare.View.Seats = append([]protocol.PlayerView(nil), in.View.Seats...)
		for i := range bare.View.Seats {
			bare.View.Seats[i].Library.Cards = nil
		}
		if without := p.libraryMean(p.newState(bare), owner); with != without {
			t.Errorf("the estimate moved from %v to %v with the libraries emptied", with, without)
		}
	}
}
