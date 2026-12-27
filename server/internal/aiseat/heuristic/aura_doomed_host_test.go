package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// aura_doomed_host_test.go pins Config.AuraSkipsDoomedHosts (aura_host.go,
// #9328): a buff Aura doesn't go on the bot's creature that removal on the
// stack is about to take.

// doomedHostWindow is an aura_host prompt for a buff Aura while an
// opponent's Swords to Plowshares waits at the bot's 6/6.
func doomedHostWindow(t *testing.T, doomed bool) aiseat.Input {
	t.Helper()
	big := creature(cardID(1), 0, "Big", 6, 6)
	small := creature(cardID(2), 0, "Small", 2, 2)
	prompt := protocol.PendingChoiceView{ID: "ah", Kind: "aura_host", Chooser: seatID(0).String(), AuraPurpose: "benefit"}
	opts := []viewOpt{withBattlefield(big, small), withTurn(6, 1, "precombat_main"), withChoice(prompt)}
	if doomed {
		swords := stackSpell(cardID(10), 1, "Swords to Plowshares", &protocol.PurposeView{RemovesByExile: true, Answers: &[]string{"remove"}})
		opts = append(opts, withStack(swords), withStackItems(stackItem(swords.InstanceID, 1, big.InstanceID)))
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, opts...)
	return input(0, v,
		choiceMove(t, 0, "ah", "enchant big", map[string]any{"target": cardTarget(big.InstanceID)}),
		choiceMove(t, 0, "ah", "enchant small", map[string]any{"target": cardTarget(small.InstanceID)}),
	)
}

func TestABuffAuraSkipsTheCreatureTheStackRemoves(t *testing.T) {
	in := doomedHostWindow(t, true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "enchant small" {
		t.Errorf("chose %q; Swords to Plowshares is exiling the 6/6", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.AuraSkipsDoomedHosts = false })
	if got := chose(t, in, decide(t, off, in)); got != "enchant big" {
		t.Errorf("switch off: chose %q; the test shows nothing", got)
	}
	// With nothing on the stack the bigger creature still takes it.
	if got := chose(t, doomedHostWindow(t, false), decide(t, heuristic.New(), doomedHostWindow(t, false))); got != "enchant big" {
		t.Errorf("empty stack: chose %q", got)
	}
}
