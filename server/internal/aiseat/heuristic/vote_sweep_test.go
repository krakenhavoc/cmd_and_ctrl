package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mobVerdict is Mob Verdict as the catalog declares it (#7777).
func mobVerdict(id string, controller int) protocol.CardView {
	return sorcery(id, controller, "Mob Verdict", "{2}{R}{R}", &protocol.PurposeView{Sweep: &protocol.SweepView{
		Matches: "creatures", How: "damage", Amount: 2, OpponentsOnly: true, Partial: true, ByVote: true,
	}})
}

// mobVerdictTable is a four-seat table where the bot holds Mob Verdict
// and a 4/4 for the same four mana, and each opponent controls
// `bodies` (one slice of creatures per opponent, seats 1–3).
func mobVerdictTable(t *testing.T, cfg heuristic.Config, bodies func(seat, from int) []protocol.CardView) (verdict, held float64, cast string) {
	t.Helper()
	mv, body := cardID(1), cardID(2)
	hb := handCreature(body, 0, "{2}{G}{G}")
	hb.Power, hb.Toughness = 4, 4
	bf := manaLands(4, 0, 100)
	for seat := 1; seat <= 3; seat++ {
		bf = append(bf, bodies(seat, 200+20*seat)...)
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(mobVerdict(mv, 0), hb)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(bf...), withTurn(5, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, mv, "Cast Mob Verdict"), castMove(t, 0, body, "Cast Hand Creature")}
	in := input(0, v, moves...)
	pol := heuristic.NewWithConfig(cfg)
	d, _ := pol.Decide(context.Background(), in)
	return rankValue(t, pol, in, "Cast Mob Verdict"), rankValue(t, pol, in, "Cast Hand Creature"), in.Moves[d.Index].Label
}

func bears(n int) func(seat, from int) []protocol.CardView {
	return func(seat, from int) []protocol.CardView {
		out := make([]protocol.CardView, n)
		for i := range out {
			out[i] = creature(cardID(from+i), seat, "Bear", 2, 2)
		}
		return out
	}
}

// #7777: with each opponent's x/2s on the board, the votes kill most of
// them, and Mob Verdict is cast over the 4/4 the bot holds. Without the
// switch it is priced as a Partial sweep and the 4/4 is cast.
func TestMobVerdictIsCastWhenTheVotesKillTheOpponentsCreatures(t *testing.T) {
	without := heuristic.DefaultConfig()
	without.PriceVoteSweeps = false
	on, held, cast := mobVerdictTable(t, heuristic.DefaultConfig(), bears(2))
	off, offHeld, offCast := mobVerdictTable(t, without, bears(2))
	t.Logf("on: verdict %.3f, 4/4 %.3f; off: verdict %.3f, 4/4 %.3f", on, held, off, offHeld)
	if cast != "Cast Mob Verdict" {
		t.Errorf("with PriceVoteSweeps the bot chose %q (verdict %.3f, 4/4 %.3f), want Mob Verdict", cast, on, held)
	}
	if offCast == "Cast Mob Verdict" {
		t.Errorf("without PriceVoteSweeps the bot already cast Mob Verdict (%.3f over %.3f): the test shows nothing", off, offHeld)
	}
	if on <= off {
		t.Errorf("the vote price %.3f is no more than the Partial sweep's %.3f", on, off)
	}
}

// What the votes kill sets the price: x/2s are worth more to strike than
// 3/3s, which die only to a second vote, and those more than an empty
// board, where only the damage to the players is left.
func TestMobVerdictIsPricedByWhatTheVotesKill(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	threes := func(seat, from int) []protocol.CardView {
		return []protocol.CardView{creature(cardID(from), seat, "Bear", 3, 3), creature(cardID(from+1), seat, "Bear", 3, 3)}
	}
	twos, _, _ := mobVerdictTable(t, cfg, bears(2))
	three, _, _ := mobVerdictTable(t, cfg, threes)
	none, _, _ := mobVerdictTable(t, cfg, bears(0))
	if !(twos > three && three > none) {
		t.Errorf("prices x/2s %.3f, 3/3s %.3f, an empty board %.3f: want them falling in that order", twos, three, none)
	}
}
