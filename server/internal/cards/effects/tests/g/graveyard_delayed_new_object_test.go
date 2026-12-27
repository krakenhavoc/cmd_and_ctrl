package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// graveyard_delayed_new_object_test.go — "exile it / sacrifice it / return it
// at the beginning of the next end step" is about the object the effect
// named. A card that has changed zones since is a new object, and the
// trigger does nothing to it (CR 400.7, 603.7c).

const (
	feignDeathOracle   = "f718e507-296b-4f22-842b-5fb91322069b"
	goryosOracle       = "3ea3c681-f0ad-45a2-bc25-2813efd8d560"
	kamiIndustryOracle = "b308fa9a-3f69-4e59-9d4b-8007d9a2b1f1"
	locustGodOracle    = "e025a714-02da-4b0c-8021-cf3e8dc9b19e"
	shallowGraveOracle = "9843d8a6-bcbf-40c2-8c41-316e97db9c62"
)

func legendInGraveyard(me *game.Player) uuid.UUID {
	id := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: id, Owner: me.ID, Controller: me.ID,
		Name: "Old Legend", TypeLine: "Legendary Creature — Dragon", Power: 6, Toughness: 6})
	return id
}

// killAndLetReturn casts Feign Death on the creature, then kills it: it dies
// and comes back as a new object with a +1/+1 counter.
func killAndLetReturn(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID) {
	t.Helper()
	effectstest.CastCatalogSpell(t, g, "Feign Death", "Instant", feignDeathOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: id}})
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() {
		if err := (effects.SacrificePermanent{Target: id}).Apply(effectstest.CtxFor(g, &game.StackItem{Controller: me.ID})); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCardByID(g, id)
	if !ok || c.Counters[game.CounterPlusOne] != 1 {
		t.Fatalf("Feign Death did not return the creature with a counter (there: %v)", ok)
	}
}

func TestReanimatedCreatureThatDiedAndCameBackOutlastsTheEndStepExile(t *testing.T) {
	for _, c := range []struct {
		name, typeLine, oracle string
		targets                bool
	}{
		{"Goryo's Vengeance", "Instant — Arcane", goryosOracle, true},
		{"Shallow Grave", "Instant", shallowGraveOracle, false},
	} {
		for _, newObject := range []bool{false, true} {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			legend := legendInGraveyard(me)
			var targets []game.TargetRef
			if c.targets {
				targets = []game.TargetRef{{Kind: game.TargetCard, ID: legend}}
			}
			effectstest.CastCatalogSpell(t, g, c.name, c.typeLine, c.oracle, targets)
			effectstest.PassPriorityAroundTable(t, g)
			if !g.Battlefield.Contains(legend) {
				t.Fatalf("%s: the creature is not on the battlefield", c.name)
			}
			if newObject {
				killAndLetReturn(t, g, me, legend)
			}
			effectstest.AdvanceTo(t, g, game.StepEnd)
			effectstest.PassPriorityAroundTable(t, g)
			if got := g.Battlefield.Contains(legend); got != newObject {
				t.Errorf("%s, died and came back %v: on the battlefield after the end step = %v, want %v (exiled: %v)",
					c.name, newObject, got, newObject, g.Exile.Contains(legend))
			}
		}
	}
}

// "Sacrifice it at the beginning of the next end step" (Kami of Industry).
func TestReturnedArtifactThatDiedAndCameBackIsNotSacrificed(t *testing.T) {
	for _, newObject := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		golem := uuid.New()
		me.Graveyard.PushTop(game.Card{InstanceID: golem, Owner: me.ID, Controller: me.ID,
			Name: "Test Golem", TypeLine: "Artifact Creature — Golem", ManaCost: "{2}", Power: 2, Toughness: 2})
		effectstest.CastCatalogSpell(t, g, "Kami of Industry", "Creature — Spirit", kamiIndustryOracle, nil)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.PickTriggerTarget(t, g, me.ID, golem)
		effectstest.PassPriorityAroundTable(t, g)
		if !g.Battlefield.Contains(golem) {
			t.Fatal("the artifact did not return")
		}
		if newObject {
			killAndLetReturn(t, g, me, golem)
		}
		effectstest.AdvanceTo(t, g, game.StepEnd)
		effectstest.PassPriorityAroundTable(t, g)
		if got := g.Battlefield.Contains(golem); got != newObject {
			t.Errorf("died and came back %v: on the battlefield after the end step = %v, want %v", newObject, got, newObject)
		}
	}
}

// The graveyard half: The Locust God returns to hand only as the object it
// became when it died. One that left the graveyard and is back is a new one.
func TestLocustGodThatLeftTheGraveyardAndCameBackStaysThere(t *testing.T) {
	for _, newObject := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		god := effectstest.PushCatalogPermanent(g, me.ID, "The Locust God", "Legendary Creature — God", locustGodOracle, false)
		g.WithWriteLock(func() {
			if err := (effects.SacrificePermanent{Target: god}).Apply(effectstest.CtxFor(g, &game.StackItem{Controller: me.ID})); err != nil {
				t.Fatal(err)
			}
		})
		effectstest.PassPriorityAroundTable(t, g)
		if newObject {
			g.WithWriteLock(func() {
				ctx := effectstest.CtxFor(g, &game.StackItem{Controller: me.ID})
				if err := (effects.ReturnFromGraveyard{Target: god, Dest: game.ZoneHand}).Apply(ctx); err != nil {
					t.Fatal(err)
				}
				if err := g.DiscardCardsKeyedForEffect(me.ID, []uuid.UUID{god}, uuid.Nil, game.KeyedTail{}); err != nil {
					t.Fatal(err)
				}
			})
			if !me.Graveyard.Contains(god) {
				t.Fatal("the God was not discarded")
			}
		}
		effectstest.AdvanceTo(t, g, game.StepEnd)
		effectstest.PassPriorityAroundTable(t, g)
		if got := me.Graveyard.Contains(god); got != newObject {
			t.Errorf("left the graveyard and came back %v: in the graveyard after the end step = %v, want %v", newObject, got, newObject)
		}
	}
}
