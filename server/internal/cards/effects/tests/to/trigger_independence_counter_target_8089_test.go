package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_counter_target_8089_test.go — #8089: Strixhaven
// Rivalry's "whenever you cast a spell that shares a color with your
// college, put a +1/+1 counter on up to one target creature" (and Ten
// Wizards Mountain's row of the same words) was a closure, so a cast
// that also triggered another "whenever you cast" row asked the planar
// controller to order a counter on one creature beside, here, a life
// gain that touches nothing the counter does.

var rivalryPlane = effectstest.PlaneFixture{Oracle: "f9bcc52c-7482-41aa-869c-ba488a710119", Name: "Strixhaven Rivalry", TypeLine: "Plane — Arcavios"}

const balefireLiegeOracle = "ee35ed62-d5a2-4e65-a7eb-fcdcb3665532"

// rivalryTable puts every player in a college (the planar controller in
// Lorehold, red-white) with Balefire Liege under the active player, and
// returns the game, that player and the Liege.
func rivalryTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g, plane := effectstest.NewPlaneGame(t, rivalryPlane)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventPlaneswalkTo, Actor: plane.Controller, CardID: plane.InstanceID})
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	for i, p := range effects.PlayersInTurnOrderFrom(g, me.ID) {
		effectstest.AnswerOptionPick(t, g, p, i) // Lorehold first
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := g.PlaneAffiliationForEffect(me.ID, game.AffiliationCollege); got != "Lorehold" {
		t.Fatalf("college %q, want Lorehold", got)
	}
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	liege := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Balefire Liege", TypeLine: "Creature — Spirit Horror", OracleID: balefireLiegeOracle, Power: 2, Toughness: 4})
	return g, me, liege
}

func castWhiteSorcery(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Rest", TypeLine: "Sorcery", Colors: []string{"W"}, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
}

func TestStrixhavenRivalryCounterBesideAGainDoesNotAsk(t *testing.T) {
	g, me, _ := rivalryTable(t)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	life := me.Life
	castWhiteSorcery(t, g, me)
	effectstest.AnswerPickTarget(t, g, bear)
	if ch := effectstest.TriggerOrderPromptFor(g, me.ID); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	for range 3 {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if c, _ := effectstest.BattlefieldCard(g, bear); c.Counters[game.CounterPlusOne] != 1 {
		t.Errorf("the bear has %d +1/+1 counters, want 1", c.Counters[game.CounterPlusOne])
	}
	if me.Life != life+3 {
		t.Errorf("life %d → %d, want +3", life, me.Life)
	}
}

// The Liege bears statics (its pumps of other red and white creatures),
// so a counter on it is read as a change to the rules, and the batch
// still asks.
func TestStrixhavenRivalryCounterOnARulesBearerStillAsks(t *testing.T) {
	g, me, liege := rivalryTable(t)
	castWhiteSorcery(t, g, me)
	effectstest.AnswerPickTarget(t, g, liege)
	ch := effectstest.TriggerOrderPromptFor(g, me.ID)
	if ch == nil {
		t.Fatal("no prompt, want one")
	}
	t.Logf("%q", ch.TriggerOrderWhy)
}
