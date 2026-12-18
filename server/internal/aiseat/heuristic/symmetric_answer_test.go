package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// symmetric_answer_test.go covers Config.AnswerSymmetricDamage (#6793): a
// Descent into Avernus already on the table whose climbing damage kills
// the bot first is worth answering.

// descentOnTable is a Descent controlled by `controller` with `counters`
// descent counters on it.
func descentOnTable(controller, counters int) protocol.CardView {
	c := descentCard()
	c.Owner, c.Controller = seatID(controller).String(), seatID(controller).String()
	c.Counters = map[string]int{"descent": counters}
	return c
}

// descentAnswerWindow is the bot's main phase with a Disenchant that can
// take an opponent's Descent (4 counters: its next upkeep deals 6) or
// seat 2's Wurmcoil Engine. It returns the pick with the knob on and off.
func descentAnswerWindow(t *testing.T, me int, opps []int) (on, off string) {
	t.Helper()
	dis := spell(cardID(1), 0, "Disenchant", "{1}{W}")
	descent := descentOnTable(1, 4)
	wurm := creature(cardID(31), 2, "Wurmcoil Engine", 6, 6)
	wurm.TypeLine = "Artifact Creature — Phyrexian Wurm"
	wurm.ManaCost = "{6}"
	seats := []protocol.PlayerView{newSeat(0, withLife(me), withHand(dis))}
	for i, l := range opps {
		seats = append(seats, newSeat(i+1, withLife(l)))
	}
	bf := append(lands(2), descent, wurm)
	v := newView(seats, withTurn(8, 0, "precombat_main"), withBattlefield(bf...))
	in := input(0, v, passMove(0),
		castMove(t, 0, dis.InstanceID, "Cast Disenchant targeting Descent into Avernus", cardTarget(descent.InstanceID)),
		castMove(t, 0, dis.InstanceID, "Cast Disenchant targeting Wurmcoil Engine", cardTarget(wurm.InstanceID)))
	cfg := heuristic.DefaultConfig()
	cfg.AnswerSymmetricDamage = false
	return chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

// At 10 against 30, 30 and 30 the next two upkeeps (6, then 8) kill the
// bot and no one else: the Descent is the target.
func TestADescentThatKillsTheBotFirstIsAnswered(t *testing.T) {
	on, off := descentAnswerWindow(t, 10, []int{30, 30, 30})
	if on != "Cast Disenchant targeting Descent into Avernus" {
		t.Errorf("at 10 against 30s: chose %q, want the Descent", on)
	}
	if off == on {
		t.Errorf("knob off also chose %q; the test no longer shows the difference", off)
	}
}

// At 40 against 12, 10 and 9 the Descent kills the table first: it is
// priced as before and the Wurmcoil is the better target.
func TestADescentTheBotOutlastsIsLeft(t *testing.T) {
	if on, _ := descentAnswerWindow(t, 40, []int{12, 10, 9}); on == "Cast Disenchant targeting Descent into Avernus" {
		t.Errorf("at 40 against 12, 10 and 9: chose %q, want the Descent left", on)
	}
}

// The bot's own Descent, at 5 life with 4 counters: an enchantment sweep
// that takes it is cast (the knob off counts it as the bot's own loss).
func TestASweepTakesTheBotsOwnDescentBeforeItKillsIt(t *testing.T) {
	sweep := sorcery(cardID(1), 0, "Enchantment Sweep", "{1}{W}", nil)
	sweep.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "enchantments", How: "destroy"}}
	v := newView([]protocol.PlayerView{
		newSeat(0, withLife(5), withHand(sweep)), newSeat(1, withLife(30), withHandCount(2)),
		newSeat(2, withLife(30), withHandCount(2)), newSeat(3, withLife(30), withHandCount(2)),
	}, withTurn(8, 0, "precombat_main"), withBattlefield(append(lands(2), descentOnTable(0, 4))...))
	in := input(0, v, passMove(0), castMove(t, 0, sweep.InstanceID, "Cast Enchantment Sweep"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Enchantment Sweep" {
		t.Errorf("own Descent at 5 life: chose %q, want the sweep", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.AnswerSymmetricDamage = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got == "Cast Enchantment Sweep" {
		t.Errorf("knob off chose %q; the test no longer shows the difference", got)
	}
}
