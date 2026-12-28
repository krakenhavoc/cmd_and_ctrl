package teststo

import (
	"sort"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_drain_after_quiet_sba_test.go — CR 704.3: "If any state-based
// actions are performed as a result of a check, the check is repeated;
// otherwise all triggered abilities that are waiting to be put on the
// stack are put on the stack." A wipe that kills by damage (Blasphemous
// Act) kills in a state-based pass, and a second pass then takes what
// the first left behind: an Aura whose creature died, a commander's
// CR 903.9a question. The triggers of both passes wait for the quiet
// pass and go on the stack in one APNAP drain (CR 603.3b). The engine
// used to drain after the first pass, so the second pass's triggers
// landed on top whoever controlled them.

const (
	tdqEyeOfNidhogg = "c288f184-0beb-4cc9-9b0a-5f3c4b9e70d7"
	tdqBloodtracker = "fcf9ced2-867d-4bc5-b7b6-6153ed2cac97"
)

type tdqItem struct {
	controller uuid.UUID
	source     uuid.UUID
}

func (i tdqItem) String() string {
	return "{controller " + i.controller.String() + ", source " + i.source.String() + "}"
}

// tdqStack is the triggered items on the stack, bottom first.
func tdqStack(g *game.Game) []tdqItem {
	var items []*game.StackItem
	g.ReadSnapshot(func() {
		for _, it := range g.StackMeta {
			if it != nil && it.Kind == game.StackItemTriggered {
				items = append(items, it)
			}
		}
	})
	sort.Slice(items, func(i, j int) bool { return items[i].Seq < items[j].Seq })
	out := make([]tdqItem, len(items))
	for i, it := range items {
		out[i] = tdqItem{it.Controller, it.SourceCardID}
	}
	return out
}

// tdqCastAndWait casts the wipe and passes until it has resolved or a
// prompt is open.
func tdqCastAndWait(t *testing.T, g *game.Game, name, oracle string) {
	t.Helper()
	id := effectstest.CastCatalogSpell(t, g, name, "Sorcery", oracle, nil)
	for i := 0; i < 12; i++ {
		onStack := false
		g.ReadSnapshot(func() { _, onStack = g.StackMeta[id] })
		if !onStack || len(g.PendingChoices) > 0 {
			return
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass: %v", err)
		}
	}
	t.Fatalf("%s did not resolve", name)
}

// The active player's Eye of Nidhogg falls off a dying creature one
// pass after the next player's Bloodtracker died. Under Wrath of God
// (deaths at resolution, the Aura in the first pass) and under
// Blasphemous Act (deaths in the first pass, the Aura in the second)
// the active player's trigger goes on the stack first, so the other
// player's resolves first.
func TestSecondPassTriggersGoOnTheStackInAPNAPOrder(t *testing.T) {
	for _, w := range []struct{ name, oracle string }{
		{"Wrath of God", effectstest.WrathOfGodOracle},
		{"Blasphemous Act", effectstest.BlasphemousActOracle},
	} {
		t.Run(w.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			ap := g.Seats[g.Turn.ActiveSeat]
			nap := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			bear := effectstest.PushVanillaCreature(g, nap.ID, "Bear", 2, 2)
			eye := effectstest.PushCatalogPermanent(g, ap.ID, "Eye of Nidhogg", "Enchantment — Aura", tdqEyeOfNidhogg, false)
			effectstest.AttachForTest(t, g, eye, bear)
			tracker := effectstest.PushCatalogPermanent(g, nap.ID, "Bloodtracker", "Creature — Vampire Wizard", tdqBloodtracker, false)
			tdqCastAndWait(t, g, w.name, w.oracle)
			got := tdqStack(g)
			want := []tdqItem{{ap.ID, eye}, {nap.ID, tracker}}
			if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
				t.Fatalf("stack bottom first = %v, want the active player's Eye of Nidhogg %v under Bloodtracker %v", got, eye, tracker)
			}
		})
	}
}

// One player's triggers from both passes are ordered in one prompt:
// Bloodtracker dies in Blasphemous Act's pass, and the same player's
// Eye of Nidhogg falls off in the next.
func TestBothPassesTriggersShareOneOrderPrompt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	ap := g.Seats[g.Turn.ActiveSeat]
	ap.TriggerOrder = game.TriggerOrderAlways
	bear := effectstest.PushVanillaCreature(g, ap.ID, "Bear", 2, 2)
	eye := effectstest.PushCatalogPermanent(g, ap.ID, "Eye of Nidhogg", "Enchantment — Aura", tdqEyeOfNidhogg, false)
	effectstest.AttachForTest(t, g, eye, bear)
	effectstest.PushCatalogPermanent(g, ap.ID, "Bloodtracker", "Creature — Vampire Wizard", tdqBloodtracker, false)
	tdqCastAndWait(t, g, "Blasphemous Act", effectstest.BlasphemousActOracle)
	ch := effectstest.TriggerOrderPromptFor(g, ap.ID)
	if ch == nil {
		t.Fatalf("no trigger-order prompt; stack %v", tdqStack(g))
	}
	if len(ch.TriggerOrderIDs) != 2 {
		t.Fatalf("the prompt orders %d triggers, want Bloodtracker's and Eye of Nidhogg's together", len(ch.TriggerOrderIDs))
	}
}

// CR 903.9a's question is a state-based action, so a commander killed by
// Blasphemous Act is asked about before any trigger-order prompt opens.
// The waiting triggers go on the stack after the answer.
func TestCommanderQuestionComesBeforeTheOrderPromptUnderADamageWipe(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	ap := g.Seats[g.Turn.ActiveSeat]
	ap.TriggerOrder = game.TriggerOrderAlways
	effectstest.B21Commander(g, ap.ID, "Commander Bear", "Legendary Creature — Bear", 2, 2)
	effectstest.PushCatalogPermanent(g, ap.ID, "Bloodtracker", "Creature — Vampire Wizard", tdqBloodtracker, false)
	effectstest.PushCatalogPermanent(g, ap.ID, "Bloodtracker", "Creature — Vampire Wizard", tdqBloodtracker, false)
	tdqCastAndWait(t, g, "Blasphemous Act", effectstest.BlasphemousActOracle)
	if effectstest.TriggerOrderPrompt(g) != nil {
		t.Fatal("a trigger-order prompt opened while the commander's CR 903.9a question was still open")
	}
	effectstest.AnswerCommanderReturn(t, g, ap.ID, true)
	ch := effectstest.TriggerOrderPromptFor(g, ap.ID)
	if ch == nil || len(ch.TriggerOrderIDs) != 2 {
		t.Fatalf("after the answer: prompt %v, want one ordering both Bloodtracker triggers", ch)
	}
}
