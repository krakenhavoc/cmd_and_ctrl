package ws

import (
	"slices"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7826: at 1 life, Midnight Reaper's "1 damage to you" is lethal
// wherever it resolves, so the pre-sort puts Pitiless Plunderer's
// Treasure first, from both harvest orders, with the printed text.
func TestPresortPutsYourLethalLossLast(t *testing.T) {
	usePrintedText(t)
	for _, reverse := range []bool{false, true} {
		_, g := newAutoAnswerRoom(t)
		me := g.Seats[g.Turn.ActiveSeat]
		if err := g.SetTriggerOrderPreference(me.ID, game.TriggerOrderAlways); err != nil {
			t.Fatal(err)
		}
		for _, c := range [][2]string{{"Midnight Reaper", "Creature — Zombie Knight"}, {"Pitiless Plunderer", "Creature — Human Pirate"}} {
			presortPermanent(t, g, me, c[0], c[1], effectstest.OracleByName(c[0]), 2, 2)
		}
		presortPermanent(t, g, me, "Bear", "Creature — Bear", "", 2, 2)
		var bear game.Card
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Bear" {
				bear = c
			}
		}
		g.WithWriteLock(func() {
			me.Life = 1
			if err := g.DestroyPermanentForEffect(bear.InstanceID); err != nil {
				t.Fatal(err)
			}
		})
		var prompt *game.PendingChoice
		for i := 0; i < 8 && prompt == nil; i++ {
			if prompt = triggerOrderPromptOf(g, me.ID); prompt == nil {
				effectstest.PassPriorityAroundTable(t, g)
			}
		}
		if prompt == nil || len(prompt.TriggerOrderIDs) != 2 {
			t.Fatalf("reverse %v: trigger-order prompt = %+v, want one for two triggers", reverse, prompt)
		}
		if reverse {
			g.WithWriteLock(func() { slices.Reverse(prompt.TriggerOrderIDs) })
		}
		order := protocol.SuggestedTriggerOrder(g, prompt.ID)
		if len(order) != 2 {
			t.Fatalf("reverse %v: suggested order %v", reverse, order)
		}
		for _, it := range g.PendingTriggers {
			if it.ID == order[0] && !strings.HasPrefix(it.Label, "Pitiless Plunderer") {
				t.Errorf("reverse %v: suggested %q first, want Pitiless Plunderer's Treasure", reverse, it.Label)
			}
		}
	}
}
