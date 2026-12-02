package testsa

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const allStarKickerOracle = "9923b095-e97a-4bc1-8755-635c5064cbc8"

func TestAllStarKickerIsFullWithNoCaveats(t *testing.T) {
	spec, ok := effects.Lookup(allStarKickerOracle)
	if !ok {
		t.Fatal("All-Star Kicker is not registered")
	}
	if spec.Name != "All-Star Kicker" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

func allStarKickerTable(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bob := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	kicker := game.NewCard("All-Star Kicker", me.ID)
	kicker.OracleID = allStarKickerOracle
	kicker.TypeLine = "Creature — Orc Athlete"
	kicker.ManaCost = "{1}{R}"
	kicker.Power, kicker.Toughness = 2, 2
	me.Hand.PushTop(kicker)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	return g, me, bob, kicker.InstanceID, bear
}

func allStarKickerResolve(t *testing.T, g *game.Game) {
	t.Helper()
	for i := 0; i < 3 && (len(g.StackMeta) > 0 || len(g.PendingTriggers) > 0); i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
}

// Assist kicker: Bob pays the kicker's {3}; I pay the {1}{R}. The helper's
// ceiling is the kicker's generic (3), not the total's (4). Kicked, my
// creatures get +1/+1 and haste until end of turn ("your team" is me,
// CR 102.4).
func TestAllStarKickerAssistedKickerPumpsYourCreatures(t *testing.T) {
	g, me, bob, kicker, bear := allStarKickerTable(t)
	card, _ := effectstest.HandCardByID(g, me, kicker)
	g.WithWriteLock(func() {
		if n, _, ok := g.AssistOfferLocked(me.ID, card, game.ZoneHand); !ok || n != 3 {
			t.Errorf("assist offer up to %d (%v), want 3", n, ok)
		}
	})
	effectstest.ApaMana(me, "C", "R")
	effectstest.ApaMana(bob, "C", "C", "C")
	if err := g.CastSpell(me.ID, kicker, game.CastSpellParams{Strict: true, OptionalCosts: []int{0}, AssistPlayer: bob.ID}); err != nil {
		t.Fatalf("cast kicked with assist: %v", err)
	}
	if len(g.PendingChoices) != 1 || g.PendingChoices[0].Assist == nil {
		t.Fatalf("the cast did not wait for Bob: %d prompts", len(g.PendingChoices))
	}
	c := g.PendingChoices[0]
	if c.Chooser != bob.ID || c.PayAmount.Max != 3 || c.Assist.Generic != 3 {
		t.Fatalf("prompt to %v, max %d, generic %d; want Bob, 3, 3", c.Chooser, c.PayAmount.Max, c.Assist.Generic)
	}
	if err := g.ResolvePayAmount(c.ID, bob.ID, 3); err != nil {
		t.Fatalf("Bob helps: %v", err)
	}
	if me.ManaPool.Total() != 0 || bob.ManaPool.Total() != 0 {
		t.Fatalf("pools left %d and %d, want both spent", me.ManaPool.Total(), bob.ManaPool.Total())
	}
	allStarKickerResolve(t, g)
	if p := effectstest.EffectivePower(t, g, bear); p != 3 {
		t.Errorf("Bear power %d, want 3", p)
	}
	if p := effectstest.EffectivePower(t, g, kicker); p != 3 {
		t.Errorf("All-Star Kicker power %d, want 3", p)
	}
	c2, _ := effectstest.BattlefieldCard(g, bear)
	if !game.HasKeyword(&c2, "haste") {
		t.Error("the Bear did not gain haste")
	}
}

// Unkicked, there is nothing a helper may pay: the {1} of the mana cost is
// not the kicker's.
func TestAllStarKickerAssistCoversOnlyTheKicker(t *testing.T) {
	g, me, bob, kicker, _ := allStarKickerTable(t)
	effectstest.ApaMana(me, "C", "R")
	effectstest.ApaMana(bob, "C")
	err := g.CastSpell(me.ID, kicker, game.CastSpellParams{Strict: true, AssistPlayer: bob.ID})
	if !errors.Is(err, game.ErrAssistNoGeneric) {
		t.Fatalf("an unkicked cast asked for help: got %v, want ErrAssistNoGeneric", err)
	}
}

// Unkicked, the enters trigger does nothing.
func TestAllStarKickerUnkickedDoesNotPump(t *testing.T) {
	g, me, _, kicker, bear := allStarKickerTable(t)
	effectstest.ApaMana(me, "C", "R")
	if err := g.CastSpell(me.ID, kicker, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	allStarKickerResolve(t, g)
	if p := effectstest.EffectivePower(t, g, bear); p != 2 {
		t.Errorf("Bear power %d, want 2", p)
	}
}

// Kicked without help: the caster pays all five.
func TestAllStarKickerKickedAloneStillPumps(t *testing.T) {
	g, me, _, kicker, bear := allStarKickerTable(t)
	effectstest.ApaMana(me, "C", "C", "C", "C", "R")
	if err := g.CastSpell(me.ID, kicker, game.CastSpellParams{Strict: true, OptionalCosts: []int{0}}); err != nil {
		t.Fatalf("cast kicked: %v", err)
	}
	allStarKickerResolve(t, g)
	if p := effectstest.EffectivePower(t, g, bear); p != 3 {
		t.Errorf("Bear power %d, want 3", p)
	}
}
