package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// discard_dead_sacrifice_test.go pins Config.DiscardSeesDeadSacrifices
// (#8232, discard_dead_sacrifice.go).

const castThrillPitchingDispute = "Cast Thrill of Possibility discarding Deadly Dispute"

// disputeWindow is judged-9ebccc00-2282-s1 cut down: seven lands, Izoni
// the bot's only creature, and in hand Thrill of Possibility beside a
// Deadly Dispute whose sacrifice may take `fodder`.
func disputeWindow(t *testing.T, extra ...protocol.CardView) aiseat.Input {
	t.Helper()
	thrill := spell(cardID(1), 0, "Thrill of Possibility", "{1}{R}")
	thrill.Purpose = &protocol.PurposeView{Draws: 2}
	dispute := spell(cardID(2), 0, "Deadly Dispute", "{1}{B}")
	dispute.Purpose = &protocol.PurposeView{Draws: 2, Tokens: 1, Answers: &[]string{"sac_outlet"}}
	izoni := creature(cardID(10), 0, "Izoni, Thousand-Eyed", 2, 3)
	izoni.TypeLine = "Legendary Creature — Elf Shaman"
	izoni.ManaCost = "{2}{B}{B}{G}{G}"
	board := append([]protocol.CardView{izoni}, manaLands(7, 0, 100)...)
	opts := []string{izoni.InstanceID}
	for _, c := range extra {
		board = append(board, c)
		opts = append(opts, c.InstanceID)
	}
	dispute.AdditionalCost = &protocol.AdditionalCostView{SacrificeOptions: &protocol.LegalTargetsView{Cards: opts, Min: 1, Max: 1}}
	me := newSeat(0, withHand(thrill, dispute))
	me.Life = 24
	v := newView([]protocol.PlayerView{me, newSeat(1)}, withBattlefield(board...), withTurn(13, 1, "end"))
	m := legal.Move{Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast, Label: castThrillPitchingDispute,
		Source: uuid.MustParse(cardID(1)),
		Params: mustJSON(t, map[string]any{"instance_id": cardID(1), "from_zone": "hand", "discard_ids": []string{cardID(2)}})}
	return input(0, v, passMove(0), m)
}

func noDeadSacrifices() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.DiscardSeesDeadSacrifices = false })
}

// A Deadly Dispute that could only sacrifice Izoni is a cheap pitch, so
// Thrill is cast.
func TestLootPitchesACardItsOwnSacrificeKeepsFromCasting(t *testing.T) {
	in := disputeWindow(t)
	if got := chose(t, in, decide(t, noDeadSacrifices(), in)); got != "Pass priority" {
		t.Fatalf("without the switch the heuristic chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != castThrillPitchingDispute {
		t.Errorf("the heuristic chose %q, want Thrill pitching Deadly Dispute", got)
	}
}

// With a Treasure to sacrifice, Deadly Dispute is live and keeps its
// whole price as a discard.
func TestLootKeepsTheFullPriceOfALiveSacrificeSpell(t *testing.T) {
	in := disputeWindow(t, treasure(cardID(20), 0))
	if on, off := rankValue(t, heuristic.New(), in, castThrillPitchingDispute), rankValue(t, noDeadSacrifices(), in, castThrillPitchingDispute); !nearly(on, off) {
		t.Errorf("with a Treasure to sacrifice Thrill is %.2f, want %.2f as before", on, off)
	}
	tok := token(cardID(21), 1, 1)
	in = disputeWindow(t, tok)
	if on, off := rankValue(t, heuristic.New(), in, castThrillPitchingDispute), rankValue(t, noDeadSacrifices(), in, castThrillPitchingDispute); !nearly(on, off) {
		t.Errorf("with a 1/1 token to sacrifice Thrill is %.2f, want %.2f as before", on, off)
	}
	if heuristic.BaselineConfig().DiscardSeesDeadSacrifices {
		t.Error("BaselineConfig must discard as before")
	}
}
