package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_own_counter_8511_test.go — #8511: Taurean
// Mauler's and Forgotten Ancient's "you may put a +1/+1 counter on this
// creature" rows were closures with no footprint, so an opponent's spell
// under both asked for an order (13 prompts in seed 11200500). Each now
// declares CounterOnThis, as #7765's charge-counter rows do.

func TestMaulerAndAncientDeclareTheirCounter(t *testing.T) {
	want := game.FootprintStep{Kind: game.FootprintCounterOnSource, N: 1, Counter: game.CounterPlusOne}
	for name, oracle := range map[string]string{
		"Taurean Mauler":    effectstest.TaureanMaulerOracle,
		"Forgotten Ancient": effectstest.TdForgottenAncientOracle,
	} {
		rows := game.CatalogTriggers(oracle)
		if len(rows) == 0 {
			t.Fatalf("%s: no triggered rows", name)
		}
		fp := rows[0].Footprint
		if len(fp) != 1 || fp[0].Kind != want.Kind || fp[0].N != want.N || fp[0].Counter != want.Counter {
			t.Errorf("%s: cast row footprint %+v, want [%+v]", name, fp, want)
		}
	}
}

// maulerAndAncient puts both on my battlefield and has the next seat
// cast a sorcery in its own main phase: both rows trigger together.
func maulerAndAncient(t *testing.T) (g *game.Game, me *game.Player, mauler, ancient uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me, opp := g.Seats[seat], g.Seats[(seat+1)%len(g.Seats)]
	mauler = effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Taurean Mauler", TypeLine: "Creature — Shapeshifter",
		OracleID: effectstest.TaureanMaulerOracle, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID,
	})
	ancient = effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Forgotten Ancient", TypeLine: "Creature — Elemental",
		OracleID: effectstest.TdForgottenAncientOracle, Power: 0, Toughness: 3, Owner: me.ID, Controller: me.ID,
	})
	effectstest.HandCardForTest(opp, "Their Spell", "Sorcery", "")
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	g.Turn.ActiveSeat = (seat + 1) % len(g.Seats)
	return g, me, mauler, ancient
}

func castTheirSpell(t *testing.T, g *game.Game) {
	t.Helper()
	opp := g.Seats[g.Turn.ActiveSeat]
	for _, c := range opp.Hand.Cards {
		if c.Name == "Their Spell" {
			if err := g.CastSpell(opp.ID, c.InstanceID, game.CastSpellParams{}); err != nil {
				t.Fatalf("CastSpell: %v", err)
			}
			return
		}
	}
	t.Fatal("their spell is not in hand")
}

// The issue's batch: an opponent's spell under both. No prompt, and
// each "you may" taken puts one counter on its own creature.
func TestMaulerBesideForgottenAncientDoesNotAsk(t *testing.T) {
	g, _, mauler, ancient := maulerAndAncient(t)
	castTheirSpell(t, g)
	orders, mays := settleSayingYes(t, g)
	if orders != 0 {
		t.Errorf("%d trigger-order prompts, want none", orders)
	}
	if mays != 2 {
		t.Errorf("%d \"you may\" prompts, want 2", mays)
	}
	for name, id := range map[string]uuid.UUID{"Taurean Mauler": mauler, "Forgotten Ancient": ancient} {
		if n := effectstest.CounterCount(g, id, game.CounterPlusOne); n != 1 {
			t.Errorf("%s has %d +1/+1 counters, want 1", name, n)
		}
	}
}

// Beside something that watches counters going on permanents, the
// order can show, so it still asks.
func TestMaulerBesideForgottenAncientAsksBesideACounterWatcher(t *testing.T) {
	g, me, _, _ := maulerAndAncient(t)
	effectstest.B21Push(g, me.ID, "Cloaked Cadet", "Creature — Human Ranger", i7455Cadet, 2, 2)
	castTheirSpell(t, g)
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil || !strings.HasPrefix(ch.TriggerOrderWhy, "Cloaked Cadet watches counters") {
		t.Fatalf("want a prompt naming Cloaked Cadet, got %+v", ch)
	}
}
