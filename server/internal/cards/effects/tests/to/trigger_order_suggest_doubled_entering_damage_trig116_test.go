package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_order_suggest_doubled_entering_damage_trig116_test.go — trig116
// (#9100): under Panharmonicon and Yarok, a creature entering beside
// Cathars' Crusade and Marauding Raptor puts three copies of each on the
// stack. The prompt suggested every copy of the Raptor's 2 damage first,
// and a 5/5 died before its first counter. The counters now go first.

const (
	trig116PanharmoniconOracle = "76678885-3674-443d-b9a2-2a460cf6aac0"
	trig116YarokOracle         = "95b53836-18aa-451a-992d-2a111deeeab2"
	trig116CrusadeOracle       = "cc65ac73-5bef-4ecb-ad8e-39199084c027"
	trig116RaptorOracle        = "b3fe2f61-c58e-4ebc-a5e3-99d6b6f62caf"
)

// useTrig116Text answers oracletext with the two cards' printed text, as
// the Scryfall index does in production: the suggestion reads it.
func useTrig116Text(t *testing.T) {
	t.Helper()
	texts := map[string][2]string{
		trig116CrusadeOracle: {"Cathars' Crusade", "Whenever a creature you control enters, put a +1/+1 counter on each creature you control."},
		trig116RaptorOracle: {"Marauding Raptor", "Creature spells you cast cost {1} less to cast.\n" +
			"Whenever another creature you control enters, this creature deals 2 damage to it. If a Dinosaur is dealt damage this way, this creature gets +2/+0 until end of turn."},
	}
	oracletext.SetSource(func(id uuid.UUID) (oracletext.Card, bool) {
		c, ok := texts[id.String()]
		if !ok {
			return oracletext.Card{}, false
		}
		return oracletext.Card{Name: c[0], Faces: []oracletext.Face{{Name: c[0], Text: c[1]}}}, true
	})
	t.Cleanup(func() { oracletext.SetSource(nil) })
}

func TestDoubledCrusadeAndRaptorSuggestTheCountersFirst(t *testing.T) {
	for _, tc := range []struct {
		name     string
		doublers [][2]string
		size     int
	}{
		{"no doubler, a 2/2", nil, 2},
		{"Panharmonicon, a 4/4", [][2]string{{"Panharmonicon", trig116PanharmoniconOracle}}, 4},
		{"Panharmonicon and Yarok, a 5/5", [][2]string{{"Panharmonicon", trig116PanharmoniconOracle}, {"Yarok, the Desecrated", trig116YarokOracle}}, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			useTrig116Text(t)
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			for _, p := range g.Seats {
				p.TriggerOrder = game.TriggerOrderWhenItMatters
			}
			for _, d := range tc.doublers {
				typeLine := "Artifact"
				if d[0] != "Panharmonicon" {
					typeLine = "Legendary Creature — Elemental Horror"
				}
				effectstest.PushCatalogPermanent(g, me.ID, d[0], typeLine, d[1], false)
			}
			effectstest.PushCatalogPermanent(g, me.ID, "Cathars' Crusade", "Enchantment", trig116CrusadeOracle, false)
			effectstest.PushCatalogPermanent(g, me.ID, "Marauding Raptor", "Creature — Dinosaur", trig116RaptorOracle, false)
			effectstest.AdvanceToMain(t, g)
			beast := uuid.New()
			me.Hand.PushTop(game.Card{InstanceID: beast, Name: "Probe Beast", TypeLine: "Creature — Beast",
				Power: tc.size, Toughness: tc.size, Owner: me.ID, Controller: me.ID})
			if err := g.CastSpell(me.ID, beast, game.CastSpellParams{}); err != nil {
				t.Fatal(err)
			}
			ch := effectstest.SettleUntilOrderPrompt(t, g)
			if ch == nil {
				t.Fatal("the entry batch did not ask for an order")
			}
			copies := len(tc.doublers) + 1
			if len(ch.TriggerOrderIDs) != 2*copies {
				t.Fatalf("the prompt has %d triggers, want %d", len(ch.TriggerOrderIDs), 2*copies)
			}
			v := protocol.ViewOfGame(g)
			labels := map[string]string{}
			for _, it := range v.PendingTriggers {
				labels[it.ID] = it.Label
			}
			var order []uuid.UUID
			var suggested []string
			for _, c := range v.PendingChoices {
				if c.ID != ch.ID.String() {
					continue
				}
				for _, id := range c.TriggerOrderSuggested {
					order = append(order, uuid.MustParse(id))
					suggested = append(suggested, labels[id])
				}
			}
			if len(order) != 2*copies {
				t.Fatalf("suggested %d triggers, want %d", len(order), 2*copies)
			}
			for i, l := range suggested {
				wantCrusade := i < copies
				if isCrusade := l == "Cathars' Crusade — a +1/+1 counter on each creature you control"; isCrusade != wantCrusade {
					t.Fatalf("suggested %q, want every Crusade copy before every Raptor copy", suggested)
				}
			}
			if err := g.ResolveTriggerOrder(ch.ID, ch.Chooser, order); err != nil {
				t.Fatal(err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if !effectstest.StackFullyEmpty(g) {
				t.Fatal("the batch did not resolve")
			}
			c, ok := effectstest.BattlefieldCard(g, beast)
			if !ok {
				t.Fatalf("the %d/%d died", tc.size, tc.size)
			}
			if got := c.Counters[game.CounterPlusOne]; got != copies {
				t.Errorf("the creature has %d counters, want %d", got, copies)
			}
			if got := c.DamageMarked; got != 2*copies {
				t.Errorf("the creature was dealt %d damage, want %d", got, 2*copies)
			}
		})
	}
}
