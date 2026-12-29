package heuristic_test

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// x_bound_cast_test.go — #9783: a cast whose targets the X bounds by mana
// value is offered and priced at the X its targets need.

// promiseTable is seed 283201's turn 8 (bot283, otc table): Finale of
// Promise in hand with ten lands, Cultivate (mana value 3) and Cataclysmic
// Prospecting (2) in the graveyard, and a five-mana creature in hand.
func promiseTable() (protocol.GameView, protocol.CardView, protocol.CardView, protocol.CardView) {
	cultivate := sorcery(cardID(81), 0, "Cultivate", "{2}{G}", nil)
	prospecting := sorcery(cardID(82), 0, "Cataclysmic Prospecting", "{X}{R}", nil)
	finale := sorcery(cardID(80), 0, "Finale of Promise", "{X}{R}{R}", &protocol.PurposeView{EmptyWhen: "without_targets", MoreAtX: 10})
	finale.TargetMode = "card_in_graveyard"
	finale.Clauses = []protocol.LegalTargetsView{
		{Min: 0, Max: 1, ManaValueAtMostX: true},
		{Min: 0, Max: 1, ManaValueAtMostX: true, Cards: []string{cultivate.InstanceID, prospecting.InstanceID},
			ManaValues: map[string]int{cultivate.InstanceID: 3, prospecting.InstanceID: 2}},
	}
	slinger := creature(cardID(83), 0, "Crackling Spellslinger", 3, 4, withCost("{3}{R}{R}"))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(finale, slinger), withGraveyard(cultivate, prospecting)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(lands(12)...), withTurn(8, 0, "precombat_main"))
	return v, finale, cultivate, slinger
}

func finaleAt(t *testing.T, finale, target protocol.CardView, x int) legal.Move {
	t.Helper()
	m := castMove(t, 0, finale.InstanceID, "Cast Finale of Promise", cardTarget(target.InstanceID))
	m.Params = mustJSON(t, map[string]any{"instance_id": finale.InstanceID, "from_zone": "hand", "x_value": x,
		"targets": []map[string]any{{"kind": "card", "id": target.InstanceID, "slot": 1}}})
	return m
}

func TestFinaleOfPromiseIsPricedAtItsTargetsX(t *testing.T) {
	v, finale, cultivate, _ := promiseTable()
	off := withConfig(func(c *heuristic.Config) { c.PriceBoundX = false })
	moves := []legal.Move{passMove(0), finaleAt(t, finale, cultivate, 7), finaleAt(t, finale, cultivate, 3), finaleAt(t, finale, cultivate, 10)}
	at7, at3, at10 := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, heuristic.New(), v, 2, moves...), valueOf(t, heuristic.New(), v, 3, moves...)
	if !(at3 > at7) {
		t.Errorf("Cultivate at X=3 %.2f, at X=7 %.2f: want X=3 above", at3, at7)
	}
	if !(at10 > at3) {
		t.Errorf("X=10 copies (MoreAtX) %.2f, want above X=3's %.2f", at10, at3)
	}
	if o7, o3 := valueOf(t, off, v, 1, moves...), valueOf(t, off, v, 2, moves...); !(o7 > o3) {
		t.Errorf("switch off: X=7 %.2f, X=3 %.2f, want the proxy's bigger X above", o7, o3)
	}
}

// The bot names the mana values its bound clauses can take, and MoreAtX.
func TestFinaleOfPromiseNamesItsTargetsX(t *testing.T) {
	v, finale, _, _ := promiseTable()
	offer := heuristic.New().XOffer(input(0, v, passMove(0)))
	got := offer(uuid.MustParse(finale.InstanceID), 0, 12)
	if want := []int{2, 3, 10}; !slices.Equal(got, want) {
		t.Errorf("X offered %v, want %v", got, want)
	}
	off := withConfig(func(c *heuristic.Config) { c.PriceBoundX = false }).XOffer(input(0, v, passMove(0)))
	if off != nil {
		if got := off(uuid.MustParse(finale.InstanceID), 0, 12); len(got) > 0 {
			t.Errorf("switch off: X offered %v, want none", got)
		}
	}
}
