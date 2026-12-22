package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_spend_test.go pins #7140: Config.BlockSpendsCheapest.

func groupBlockMove(t *testing.T, seat int, atk string, blockers ...string) legal.Move {
	t.Helper()
	bs := make([]map[string]string, 0, len(blockers))
	for _, b := range blockers {
		bs = append(bs, map[string]string{"blocker": b, "attacker": atk})
	}
	return legal.Move{
		Type: legal.TypeDeclareBlockers, Player: seatID(seat), Kind: legal.KindBlock,
		Label:  "Block " + atk + " with " + strings.Join(blockers, " and "),
		Params: mustJSON(t, map[string]any{"blocks": bs}),
	}
}

// adelineBoard is blocks1 t05w03 cut down (seed 141503, round 8, seat
// 0): the bot on 17 with Kessig Flamebreather, two more 1/3s and
// Veyran (2/2, its commander); Adeline (7/4) and three 2/2 Human tokens
// attack it. Every single block is offered.
func adelineBoard(t *testing.T) (bd struct {
	moves                []legal.Move
	v                    protocol.GameView
	adeline, kessig, vey string
}) {
	t.Helper()
	ade := creature(cardID(900), 1, "Adeline, Resplendent Cathar", 7, 4, keywords("vigilance"), attacking(0), commander())
	ade.ManaCost = "{1}{W}{W}"
	atks := []protocol.CardView{ade}
	for i := 0; i < 3; i++ {
		h := creature(cardID(901+i), 1, "Human", 2, 2, tapped(), attacking(0))
		h.IsToken = true
		atks = append(atks, h)
	}
	kessig := creature(cardID(1), 0, "Kessig Flamebreather", 1, 3)
	vey := creature(cardID(4), 0, "Veyran, Voice of Duality", 2, 2, commander())
	vey.ManaCost = "{1}{U}{R}"
	mine := []protocol.CardView{kessig, creature(cardID(2), 0, "Prodigy", 1, 3), creature(cardID(3), 0, "Shredder", 1, 3), vey}
	bd.v = newView([]protocol.PlayerView{newSeat(0, withLife(17)), newSeat(1, withHandCount(2)), newSeat(2), newSeat(3)},
		withBattlefield(append(atks, mine...)...), withTurn(20, 1, "declare_blockers"))
	for _, b := range mine {
		for _, a := range atks {
			bd.moves = append(bd.moves, blockMove(t, 0, b.InstanceID, a.InstanceID))
		}
	}
	bd.moves = append(bd.moves, finishBlocksMove(0))
	bd.adeline, bd.kessig, bd.vey = ade.InstanceID, kessig.InstanceID, vey.InstanceID
	return bd
}

func TestVeyranChumpsAdelineSoTheOneThreesHoldTheHumans(t *testing.T) {
	b := adelineBoard(t)
	in := input(0, b.v, b.moves...)
	d := decideWith(t, in, nil)
	got := string(in.Moves[d.Index].Params)
	if !strings.Contains(got, b.vey) || !strings.Contains(got, b.adeline) {
		t.Fatalf("chose %s (%s); want Veyran in front of Adeline", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.BlockSpendsCheapest = false })
	if got := string(in.Moves[off.Index].Params); !strings.Contains(got, b.kessig) || !strings.Contains(got, b.adeline) {
		t.Fatalf("knob off: chose %s (%s); want the old Kessig chump", got, off.Reason)
	}
}

// lordBoard is blocks1 t09w03 cut down (seed 141907, round 15, seat 0):
// The Lord of Pain (5/5 menace) attacks the bot on 30, which has
// Trostani (2/5, its commander), a 3/3 deathtouch Wurm token and a 1/1
// Soldier token; each legal pair is offered.
func TestTheMenacePairTakesTheTokenNotTheCommander(t *testing.T) {
	lord := creature(cardID(900), 1, "The Lord of Pain", 5, 5, keywords("menace"), tapped(), attacking(0))
	lord.ManaCost = "{3}{B}{R}"
	tro := creature(cardID(1), 0, "Trostani, Selesnya's Voice", 2, 5, commander())
	tro.ManaCost = "{G}{G}{W}{W}"
	wurm := creature(cardID(2), 0, "Wurm", 3, 3, keywords("deathtouch"))
	wurm.IsToken = true
	sol := creature(cardID(3), 0, "Soldier", 1, 1)
	sol.IsToken = true
	v := newView([]protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1, withHandCount(2)), newSeat(2), newSeat(3)},
		withBattlefield(lord, tro, wurm, sol), withTurn(20, 1, "declare_blockers"))
	in := input(0, v,
		groupBlockMove(t, 0, lord.InstanceID, tro.InstanceID, wurm.InstanceID),
		groupBlockMove(t, 0, lord.InstanceID, tro.InstanceID, sol.InstanceID),
		groupBlockMove(t, 0, lord.InstanceID, wurm.InstanceID, sol.InstanceID),
		finishBlocksMove(0))
	d := decideWith(t, in, nil)
	if got := string(in.Moves[d.Index].Params); strings.Contains(got, tro.InstanceID) || !strings.Contains(got, wurm.InstanceID) {
		t.Fatalf("chose %s (%s); want the Wurm and the Soldier", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.BlockSpendsCheapest = false })
	if got := string(in.Moves[off.Index].Params); !strings.Contains(got, tro.InstanceID) {
		t.Fatalf("knob off: chose %s (%s); want the old Trostani pair", got, off.Reason)
	}
}
