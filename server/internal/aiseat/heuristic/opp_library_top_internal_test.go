package heuristic

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestPortentLeavesTheOpponentsWeakestCardOnTop is judged38's
// judged-5fa5fa11-1449-s2: the bot's Portent at heuristic1 sees Flaming
// Tyrannosaurus, Contest of Claws and a Mountain (heuristic1 has six
// lands). With Config.OpponentTopWorst the Mountain goes on top; off,
// every order ties and "leave the order alone" keeps the Tyrannosaurus
// there.
func TestPortentLeavesTheOpponentsWeakestCardOnTop(t *testing.T) {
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
	in := pos.Input
	d, err := NewWithConfig(DefaultConfig()).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if got := in.Moves[d.Index].Label; !strings.HasSuffix(got, "put Mountain first") {
		t.Fatalf("picked %q, want the Mountain on top", got)
	}
	off := DefaultConfig()
	off.OpponentTopWorst = false
	d, err = NewWithConfig(off).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if got := in.Moves[d.Index].Label; !strings.Contains(got, "leave the order alone") {
		t.Fatalf("switch off picked %q, want the old first answer", got)
	}
}

// TestOpponentTopCostReadsTheOwnersLands pins the land half: a land is a
// real draw to an opponent short of LandsWanted lands, and the bot's own
// card is never charged.
func TestOpponentTopCostReadsTheOwnersLands(t *testing.T) {
	st := &state{me: "me", w: DefaultConfig().Weights}
	st.view = &protocol.GameView{}
	land := &protocol.CardView{Name: "Mountain", Owner: "opp", TypeLine: "Basic Land — Mountain"}
	cfg := DefaultConfig()
	short := st.opponentTopCost(cfg, land)
	for i := 0; i < cfg.LandsWanted; i++ {
		st.view.Battlefield.Cards = append(st.view.Battlefield.Cards, protocol.CardView{Name: "Mountain", Controller: "opp", TypeLine: "Basic Land — Mountain"})
	}
	if long := st.opponentTopCost(cfg, land); long >= short {
		t.Errorf("land to a seat with %d lands costs %v, short of them %v: want less", cfg.LandsWanted, long, short)
	}
	mine := &protocol.CardView{Name: "Mountain", Owner: "me", TypeLine: "Basic Land — Mountain"}
	if c := st.opponentTopCost(cfg, mine); c != 0 {
		t.Errorf("own card charged %v, want 0", c)
	}
}
