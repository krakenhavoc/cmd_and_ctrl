package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_kami_9896_test.go — #9896 (trig189). Kami of
// Whispered Hopes' "if one or more +1/+1 counters would be put on a
// permanent you control, that many plus one are put on it instead" is
// Hardened Scales' replacement over every permanent, but it didn't declare
// ScalesOnly as Hardened Scales does, so the trigger-order check read it as
// a reactor: "Kami of Whispered Hopes watches counters being put on
// permanents" beside Managorger Hydra's and Forgotten Ancient's counters on
// themselves (trig132's audit, 13304 t11). It reads only the placement and
// its permanent's controller, so each placement gets its +1 in any order.

func t189KamiBatch(t *testing.T) (*game.Game, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g, me, mauler, ancient := maulerAndAncient(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Kami of Whispered Hopes", "Creature — Spirit", effectstest.OracleByName("Kami of Whispered Hopes"), false)
	return g, me, mauler, ancient
}

// The audit's shape: two counters on their own sources beside the Kami.
// No prompt, and each creature gets 1 + 1 counters.
func TestKamiBesideTwoSelfCountersDoesNotAsk9896(t *testing.T) {
	g, _, mauler, ancient := t189KamiBatch(t)
	castTheirSpell(t, g)
	orders, mays := settleSayingYes(t, g)
	if orders != 0 {
		t.Errorf("%d trigger-order prompts, want none", orders)
	}
	if mays != 2 {
		t.Errorf("%d \"you may\" prompts, want 2", mays)
	}
	for name, id := range map[string]uuid.UUID{"Taurean Mauler": mauler, "Forgotten Ancient": ancient} {
		if n := effectstest.CounterCount(g, id, game.CounterPlusOne); n != 2 {
			t.Errorf("%s has %d +1/+1 counters, want 2 (one and the Kami's one more)", name, n)
		}
	}
}

// Beside a row that watches counters going on permanents, the order can
// show, so the batch still asks, and names that row, not the Kami.
func TestKamiBesideTwoSelfCountersAndACounterWatcherStillAsks9896(t *testing.T) {
	g, me, _, _ := t189KamiBatch(t)
	effectstest.B21Push(g, me.ID, "Cloaked Cadet", "Creature — Human Ranger", i7455Cadet, 2, 2)
	castTheirSpell(t, g)
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil || !strings.HasPrefix(ch.TriggerOrderWhy, "Cloaked Cadet watches counters") {
		t.Fatalf("want a prompt naming Cloaked Cadet, got %+v", ch)
	}
}
