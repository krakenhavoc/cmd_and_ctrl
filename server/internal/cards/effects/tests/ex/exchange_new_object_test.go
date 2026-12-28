package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// exchange_new_object_test.go: a source blinked while its "exchange control
// of this permanent" waits comes back as a new object (CR 400.7), so the old
// ability has nothing to exchange (CR 701.12a) and nothing to sacrifice.

// exchangeUntil passes priority until `done`, leaving the rest of the stack.
func exchangeUntil(t *testing.T, g *game.Game, what string, done func() bool) {
	t.Helper()
	for i := 0; i < 24; i++ {
		if done() {
			return
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("passing until %s: %v", what, err)
		}
	}
	t.Fatalf("never reached: %s", what)
}

// exchangeCast casts an instant at `id` in response and resolves only it.
func exchangeCast(t *testing.T, g *game.Game, name, oracle string, id uuid.UUID) {
	t.Helper()
	spell := effectstest.CastCatalogSpell(t, g, name, "Instant", oracle, []game.TargetRef{{Kind: game.TargetCard, ID: id}})
	exchangeUntil(t, g, name+" resolves", func() bool { return !g.Stack.Contains(spell) })
}

// exchangeBlinks are two ways a source leaves and comes back before the
// ability under them resolves. Each returns the instance the card has now:
// Cloudshift's return is a new instance, while a creature that dies and
// comes back with Undying Evil keeps its instance and is a new object only
// by its epoch.
var exchangeBlinks = []struct {
	name string
	do   func(t *testing.T, g *game.Game, id uuid.UUID) uuid.UUID
}{
	{"Cloudshift", func(t *testing.T, g *game.Game, id uuid.UUID) uuid.UUID {
		t.Helper()
		before, _ := effectstest.BattlefieldCardByID(g, id)
		exchangeCast(t, g, "Cloudshift", effectstest.CloudshiftOracle, id)
		for _, c := range g.Battlefield.Cards {
			if c.Name == before.Name && c.InstanceID != id {
				return c.InstanceID
			}
		}
		t.Fatal("setup: Cloudshift returned nothing")
		return uuid.Nil
	}},
	{"Undying Evil and Murder", func(t *testing.T, g *game.Game, id uuid.UUID) uuid.UUID {
		t.Helper()
		before := effectstest.ObjectOf(t, g, id)
		exchangeCast(t, g, "Undying Evil", "3ceaeb1b-8b25-453d-ac09-e466cfdd9c77", id)
		exchangeCast(t, g, "Murder", "938b4e2c-88d9-4637-bc00-e228920c9a78", id)
		exchangeUntil(t, g, "the return", func() bool {
			c, ok := effectstest.BattlefieldCardByID(g, id)
			return ok && c.ObjectEpoch != before.Epoch
		})
		return id
	}},
}

// The Drake that came back exchanges itself through its own trigger. The
// trigger of the Drake that left changes nothing: it exchanges nothing, and
// its "sacrifice this creature" does not reach the new Drake either. The two
// triggers target different opponents' creatures, so the new Drake is
// already across the table when the old trigger resolves.
func TestExchangeTriggerOfABlinkedDrakeLeavesTheNewOneAlone(t *testing.T) {
	for _, tc := range []struct{ name, oracle string }{
		{"Gilded Drake", "7f06c098-6482-4bf3-a9a1-110d6d5b5703"},
		{"Volatile Stormdrake", "08d64b16-9221-4532-890c-d5cdbf181e28"},
	} {
		for _, blink := range exchangeBlinks {
			t.Run(tc.name+"/"+blink.name, func(t *testing.T) {
				g := effectstest.NewCatalogGame(t)
				me, opp, third := g.Seats[0], g.Seats[1], g.Seats[2]
				first := effectstest.CtrlPushCreature(g, third.ID, "First")
				second := effectstest.CtrlPushCreature(g, opp.ID, "Second")

				drake := effectstest.CastAndResolveCreature(t, g, tc.name, "Creature — Drake", tc.oracle)
				effectstest.PickCard(t, g, me.ID, first)
				drake = blink.do(t, g, drake)
				effectstest.PickCard(t, g, me.ID, second)
				effectstest.PassPriorityAroundTable(t, g)
				effectstest.PassPriorityAroundTable(t, g)

				if got := effectstest.ControllerOf(t, g, second); got != me.ID {
					t.Errorf("the new Drake's own trigger did not take its target: controller %v", got)
				}
				if got := effectstest.ControllerOf(t, g, first); got != third.ID {
					t.Error("the old trigger exchanged the new Drake")
				}
				if !effectstest.BattlefieldHas(g, drake) {
					t.Fatal("the old trigger sacrificed the new Drake")
				}
				if got := effectstest.ControllerOf(t, g, drake); got != opp.ID {
					t.Errorf("the new Drake is controlled by %v, want the opponent it was exchanged with", got)
				}
			})
		}
	}
}

// The exchanges that are activated abilities. Each source is a creature too
// here, so the same spells can blink it.
func TestExchangeAbilityOfABlinkedSourceDoesNothing(t *testing.T) {
	for _, tc := range []struct{ name, typeLine, oracle string }{
		{"Avarice Totem", "Artifact Creature — Construct", "c4698dcc-baa0-44c5-a283-22f9dfe150f5"},
		{"Eyes Everywhere", "Enchantment Creature — Eye", "7d0a1ae5-cd93-4789-9666-fc7bbbc6b613"},
	} {
		for _, blink := range exchangeBlinks {
			t.Run(tc.name+"/"+blink.name, func(t *testing.T) {
				g := effectstest.NewCatalogGame(t)
				me, opp := g.Seats[0], g.Seats[1]
				theirs := effectstest.CtrlPushCreature(g, opp.ID, "Theirs")
				source := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: tc.name,
					TypeLine: tc.typeLine, OracleID: tc.oracle, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
				effectstest.AdvanceToMain(t, g)
				if err := g.ActivateCatalogAbility(me.ID, source, 0, game.ActivateAbilityParams{
					Targets: []game.TargetRef{{Kind: game.TargetCard, ID: theirs}}}); err != nil {
					t.Fatalf("activate: %v", err)
				}
				source = blink.do(t, g, source)
				effectstest.PassPriorityAroundTable(t, g)
				if got := effectstest.ControllerOf(t, g, source); got != me.ID {
					t.Error("the old ability gave away the new object")
				}
				if got := effectstest.ControllerOf(t, g, theirs); got != opp.ID {
					t.Error("the old ability took the target without its source to exchange")
				}
			})
		}
	}
}
