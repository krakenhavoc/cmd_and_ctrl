package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_aura_benefit_test.go is Config.WholeLandAuraBenefit (#7137):
// a mana Aura on the bot's own land is priced at the land's whole worth.
// ShareAuraBenefit's quarter is for a creature host, whose Aura's card
// value carries what it adds; nothing else prices Wild Growth's extra {G}.

// 52114 A turn 2 (mono-green-stompy, develop 2fa3864fc): Wild Growth on
// its own Forest scored +0.20 against the pass, under the cast floor, so
// the seat passed with two mana open; the pin cast it at +0.80.
func TestTheBotCastsWildGrowthOnItsOwnForest(t *testing.T) {
	wg := spell(cardID(1), 0, "Wild Growth", "{G}")
	wg.TypeLine = "Enchantment — Aura"
	wg.Purpose = &protocol.PurposeView{Aura: "benefit"}
	f1, f2 := forest(cardID(2)), forest(cardID(3))
	opp := land(cardID(4), 1)

	on := func(host protocol.CardView, label string) legal.Move {
		m := castMove(t, 0, wg.InstanceID, label)
		m.Params = mustJSON(t, map[string]any{"instance_id": wg.InstanceID, "from_zone": "hand",
			"targets": []map[string]string{cardTarget(host.InstanceID)}})
		return m
	}
	mine, theirs := on(f1, "Cast Wild Growth targeting Forest"), on(opp, "Cast Wild Growth targeting Mountain")
	v := newView([]protocol.PlayerView{newSeat(0, withHand(wg)), newSeat(1)},
		withBattlefield(f1, f2, opp), withTurn(2, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0), mine, theirs)

	if got := chose(t, in, decide(t, heuristic.New(), in)); got != mine.Label {
		t.Errorf("chose %q, want Wild Growth on the bot's own Forest", got)
	}
	share := withConfig(func(c *heuristic.Config) { c.WholeLandAuraBenefit = false })
	if got := chose(t, in, decide(t, share, in)); got != "Pass priority" {
		t.Errorf("control: with WholeLandAuraBenefit off the bot chose %q; the test needs the old pass", got)
	}
}
