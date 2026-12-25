package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_conformance_delayed_test.go — #8038: a delayed trigger's
// body declares its footprint beside its registration (BodyRef.Footprint,
// game/delayed_footprint.go). This is the declarations' conformance test,
// the delayed-body half of footprint_conformance_test.go: each body's
// real item, made by the engine as the trigger fires at the end step,
// is resolved on a board, and the test fails on anything it changes or
// emits outside what the trigger-order check reads off the declaration.

// delayedConformanceCases lists, for each body that declares a footprint,
// the cards its trigger is created about: one of the controller's
// tokens, one of their nontoken creatures and an opponent's creature,
// unless the body lists none.
var delayedConformanceCases = map[string]bool{
	effects.SacrificeListedCardsBody.Key(): true,
	effects.ExileListedCardsBody.Key():     true,
	effects.DrawOneBody.Key():              false,
}

func TestEveryDelayedFootprintBodyHasAConformanceCase(t *testing.T) {
	bodies := game.DelayedFootprintBodies()
	if len(bodies) < len(delayedConformanceCases) {
		t.Fatalf("only %d bodies declare a footprint: %v", len(bodies), bodies)
	}
	for _, key := range bodies {
		if _, ok := delayedConformanceCases[key]; !ok {
			t.Errorf("%q declares a footprint and has no conformance case", key)
		}
	}
}

func TestDelayedBodyFootprintsDoOnlyWhatTheyDeclare(t *testing.T) {
	for _, key := range game.DelayedFootprintBodies() {
		lists, ok := delayedConformanceCases[key]
		if !ok {
			continue // reported by TestEveryDelayedFootprintBodyHasAConformanceCase
		}
		t.Run(key, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			effectstest.AdvanceToMain(t, g)
			var cards []uuid.UUID
			if lists {
				cards = []uuid.UUID{
					effectstest.PushToken(g, me.ID, game.Card{Name: "Copy", TypeLine: "Token Creature — Goblin", Power: 1, Toughness: 1}),
					effectstest.PushBattlefieldCreature(g, me.ID),
					effectstest.PushBattlefieldCreature(g, opp.ID),
				}
			}
			steps, _ := game.DelayedBodyFootprint(key)
			body := bodyRefOf(t, key)
			g.WithWriteLock(func() {
				g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{
					At: game.StepEnd, Controller: me.ID, Label: "Delayed conformance probe", Cards: cards, Body: body,
				})
			})
			effectstest.AdvanceTo(t, g, game.StepEnd)
			var item *game.StackItem
			for _, it := range g.StackMeta {
				if it != nil && it.Body == key {
					item = it
				}
			}
			if item == nil {
				t.Fatal("the delayed trigger is not on the stack at the end step")
			}

			var decl game.FootprintDeclaration
			var before confState
			var events int
			var applyErr error
			g.WithWriteLock(func() {
				decl, ok = footprintDeclarationOfSteps(g, item, steps)
				before = captureConformance(g)
				events = len(g.Events)
				applyErr = item.Effect(g, item)
			})
			if !ok {
				t.Fatal("the check refuses the body's own item")
			}
			if applyErr != nil {
				t.Fatalf("Effect: %v", applyErr)
			}
			answerConformancePrompts(t, g)
			after := captureConformance(g)

			emitted := 0
			for _, ev := range g.Events[events:] {
				emitted++
				if !decl.Emits[ev.Kind] {
					t.Errorf("emitted %q, which the footprint does not declare (declared %v)", ev.Kind, decl.Emits)
				}
			}
			if emitted == 0 {
				t.Error("emitted no event: the probe did nothing, so it proves nothing")
			}
			for id, b := range before.players {
				a := after.players[id]
				if a.life != b.life && !decl.LifeUp[id] && !decl.LifeDown[id] {
					t.Errorf("player %s's life changed (%d → %d) undeclared", id, b.life, a.life)
				}
				if (!equalIDs(a.library, b.library) || !equalIDs(a.hand, b.hand) || !equalIDs(a.graveyard, b.graveyard)) &&
					!decl.Cards[id] && !touchesOnlyWrites(b, a, decl) {
					t.Errorf("player %s's library, hand or graveyard changed undeclared", id)
				}
				if a.energy != b.energy || a.counters != b.counters {
					t.Errorf("player %s's counters changed undeclared", id)
				}
			}
			if before.monarch != after.monarch {
				t.Error("the monarch changed undeclared")
			}
			for id, b := range before.objects {
				a, still := after.objects[id]
				if still && a == b || decl.Writes[id] {
					continue
				}
				if h := cardZoneHolder(b); h != uuid.Nil && decl.Cards[h] && (!still || cardZoneHolder(a) == h) {
					continue
				}
				t.Errorf("object %s changed undeclared: %q → %q", id, b, a)
			}
			for id, a := range after.objects {
				if _, was := before.objects[id]; !was && !(confZoneOf(a) == "exile" && len(decl.Writes) > 0) {
					t.Errorf("new object %s undeclared: %q", id, a)
				}
			}
		})
	}
}

// bodyRefOf is the registered body for a key.
func bodyRefOf(t *testing.T, key string) game.BodyRef {
	for _, b := range []game.BodyRef{effects.SacrificeListedCardsBody, effects.ExileListedCardsBody, effects.DrawOneBody} {
		if b.Key() == key {
			return b
		}
	}
	t.Fatalf("no BodyRef for %q in bodyRefOf", key)
	return game.BodyRef{}
}

func equalIDs(a, b []uuid.UUID) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
