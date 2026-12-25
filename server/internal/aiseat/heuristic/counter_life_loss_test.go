package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_life_loss_test.go is #8141's Config.CounterPricesLifeLoss
// (counter_life_loss.go): a counter at an opponent's spell is priced by
// the life that spell declares the bot loses.

// exsanguinateTable is bot107's seed 10702002, turn 13: two seats are
// left. The bot (azorius-counters) is at `life` with Force of Negation and
// Three Steps Ahead in hand and no mana open, so the counter's only cast
// is the pitch. heuristic3 (esper-control, 47 life, nine cards) casts
// Exsanguinate for X = `x`.
func exsanguinateTable(t *testing.T, life, x int) aiseat.Input {
	t.Helper()
	exs := spell(cardID(30), 3, "Exsanguinate", "{X}{B}{B}")
	exs.TypeLine = "Sorcery"
	exs.Purpose = &protocol.PurposeView{LoseLifeEachOpponentX: true}
	force := spell(cardID(2), 0, "Force of Negation", "{1}{U}{U}")
	pitched := spell(cardID(3), 0, "Three Steps Ahead", "{U}")
	item := protocol.StackItemView{ID: exs.InstanceID, Kind: "spell", Controller: exs.Controller, SourceCardID: exs.InstanceID, XValue: x}
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withLife(life), withHand(force, pitched)),
			newSeat(1, withLife(0), withEliminated()), newSeat(2, withLife(0), withEliminated()),
			newSeat(3, withLife(47), withHandCount(9)),
		},
		withBattlefield(creature(cardID(60), 0, "Archmage Emeritus", 2, 2)),
		withStack(exs), withStackItems(item),
		withTurn(13, 3, "precombat_main"),
	)
	pitch := legal.Move{
		Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
		Label: "Force it", Source: uuid.MustParse(force.InstanceID),
		Params: mustJSON(t, map[string]any{
			"instance_id": force.InstanceID, "from_zone": "hand", "alternative_cost": "pitch",
			"alt_cost_ids": []string{pitched.InstanceID}, "targets": []map[string]string{cardTarget(exs.InstanceID)},
		}),
	}
	return input(0, v, passMove(0), pitch)
}

func lifeLossBlind() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CounterPricesLifeLoss = false
	return heuristic.NewWithConfig(c)
}

// Exsanguinate for 14 at 8 life is the game: the counter is cast. With
// the switch off it was a 16-mana sorcery priced under the reserve.
func TestCounterspellAnswersALethalExsanguinate(t *testing.T) {
	in := exsanguinateTable(t, 8, 14)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Force it" {
		t.Fatalf("lethal Exsanguinate: the heuristic chose %q, want the counter", got)
	}
	if got := chose(t, in, decide(t, lifeLossBlind(), in)); got != "Pass priority" {
		t.Errorf("with CounterPricesLifeLoss off it chose %q, want the pass that was the miss", got)
	}
}

// A three-point drain at 40 life is still not worth the counter.
func TestCounterspellLetsASmallExsanguinateGo(t *testing.T) {
	in := exsanguinateTable(t, 40, 3)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("Exsanguinate for 3 at 40 life: the heuristic chose %q, want the pass", got)
	}
}
