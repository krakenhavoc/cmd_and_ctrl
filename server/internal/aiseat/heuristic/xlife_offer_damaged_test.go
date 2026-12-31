package heuristic_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// xlife_offer_damaged_test.go is data197's Toxic Deluge (seed 19710502,
// round 9, seq 1786): after combat the opponents' 7/8s carried damage,
// so XOffer named their toughness less that damage (5 and 7), while the
// sweep's price reads a -X/-X kill against the toughness itself (8). No
// offered X under the cap looked like it took them, and the bot paid 20
// of its 33 life where 8 removed the same board.

func delugeCastUpTo(t *testing.T, id string, x, hi int) legal.Move {
	lo := 1
	return legal.Move{
		Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
		Label: "Cast Toxic Deluge for X", Source: uuid.MustParse(id),
		Params: mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "x_value": x}),
		Value:  &legal.MoveValue{Kind: legal.ValueX, Min: &lo, Max: &hi},
	}
}

func TestTheDelugeOffersTheToughnessItsPriceReadsOnADamagedCreature(t *testing.T) {
	deluge := toxicDeluge(cardID(1))
	hurt := func(c protocol.CardView, d int) protocol.CardView { c.DamageMarked = d; return c }
	board := append(lands(3),
		hurt(creature(cardID(40), 1, "Anomaly", 7, 8), 3),
		hurt(creature(cardID(41), 1, "Protector", 6, 8), 1),
		creature(cardID(42), 2, "Spawn", 7, 7),
		creature(cardID(43), 2, "Demon", 5, 5),
		creature(cardID(44), 1, "Scion", 1, 1))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(33), withHand(deluge)), newSeat(1, withLife(6)), newSeat(2, withLife(13)), newSeat(3)},
		withTurn(9, 0, "postcombat_main"), withBattlefield(board...))

	got := heuristic.New().XOffer(input(0, v))(uuid.MustParse(cardID(1)), 1, 20)
	has := map[int]bool{}
	for _, x := range got {
		has[x] = true
	}
	if !has[8] {
		t.Fatalf("XOffer named %v, want 8 among them: the toughness the sweep's price reads on the damaged 7/8s", got)
	}

	moves := []legal.Move{passMove(0), delugeCastUpTo(t, cardID(1), 20, 20)}
	for _, x := range got {
		moves = append(moves, delugeCastUpTo(t, cardID(1), x, 20))
	}
	d, err := heuristic.New().Decide(context.Background(), input(0, v, moves...))
	if err != nil {
		t.Fatal(err)
	}
	var x int
	if d.Index > 0 {
		x = mustX(t, moves[d.Index])
	}
	if x == 0 || x > 8 {
		t.Errorf("cast the Deluge at X=%d (%s), want X at most 8", x, d.Reason)
	}
}

func mustX(t *testing.T, m legal.Move) int {
	t.Helper()
	var p struct {
		X int `json:"x_value"`
	}
	if err := json.Unmarshal(m.Params, &p); err != nil {
		t.Fatal(err)
	}
	return p.X
}
