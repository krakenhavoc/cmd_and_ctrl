package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	cardsa "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/a"
	cardshu "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/hu"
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

// delayedLists is what a body's trigger is created about in its case.
type delayedLists int

const (
	// listsNothing: the body lists no card.
	listsNothing delayedLists = iota
	// listsPermanents: one of the controller's tokens, one of their
	// nontoken creatures and an opponent's creature.
	listsPermanents
	// listsExiled: cards in exile, as a flicker leaves them (#8039): the
	// controller's creature card, a planeswalker card of theirs, an
	// opponent's land card (it returns under its owner) and a creature
	// card that has left exile since.
	listsExiled
	// listsObject: the body names one object in Params.Object
	// (BodyRef.FootprintOfObject, #8214): one of the controller's
	// nontoken creatures, as Sneak Attack names the creature it put
	// onto the battlefield.
	listsObject
	// listsGraveyard: cards in graveyards, as a dies trigger leaves them
	// (The Locust God, #8216): the controller's creature card, an
	// opponent's creature card and a creature card still on the
	// battlefield.
	listsGraveyard
	// listsGraveyardObject: one card in a graveyard, named both as the
	// card the trigger lists and in Params.Object (Agyrem's end-step
	// returns, #8089): the controller's creature card.
	listsGraveyardObject
	// listsController: the body acts on the player its trigger names in
	// Params.Player, the item's controller (BodyRef.FootprintOfController:
	// the monarch's end-step draw, #8461).
	listsController
	// listsControllerWithSpeed is listsController for a player who has
	// speed 1 (the speed trigger's increase, #8545).
	listsControllerWithSpeed
	// listsEpoch: one of the controller's nontoken creatures, with its
	// ObjectEpoch in Params.Amount (blitz's sacrifice and dash's return,
	// #9098).
	listsEpoch
	// listsWarped: the body reads a turn floor in Params.Amount
	// (BodyRef.FootprintWithTurnFloor: warp's exile, #9122) beside its pins: the
	// controller's creature, an opponent's creature they control and a
	// creature that has left the battlefield.
	listsWarped
	// listsDeparted: the body reads the creature its triggering exit
	// names, as it last existed (Infested Thrinax's Saprolings, #10216):
	// the controller's 3/3 creature, destroyed, with the item's trigger
	// naming it.
	listsDeparted
)

// delayedConformanceCases lists, for each body that declares a footprint,
// the cards its trigger is created about.
var delayedConformanceCases = map[string]delayedLists{
	effects.SacrificeListedCardsBody.Key():               listsPermanents,
	effects.ExileListedCardsBody.Key():                   listsPermanents,
	effects.DrawOneBody.Key():                            listsNothing,
	effects.PortentDrawBody.Key():                        listsNothing, // #9098
	effects.ReturnExiledToOwnersBody.Key():               listsExiled,
	effects.ReturnExiledToOwnersTappedBody.Key():         listsExiled,
	effects.ReturnExiledWithAdditionalCountersBody.Key(): listsExiled,
	effects.ReturnExiledLandsTappedBody.Key():            listsExiled,
	effects.StdB66MeekAttackSacrifice.Key():              listsObject,
	effects.Cmdr2S12SoulstokeSacrifice.Key():             listsObject,
	effects.ZaraReturnToHandBody.Key():                   listsObject,
	effects.ReturnListedGraveyardToHandBody.Key():        listsGraveyard,
	effects.ReturnExiledWithAPlusOneCounterBody.Key():    listsExiled,
	cardsa.AgyremReturnToBattlefieldBody.Key():           listsGraveyardObject,
	cardsa.AgyremReturnToHandBody.Key():                  listsGraveyardObject,
	game.MonarchDrawBody.Key():                           listsController,
	game.DecayedSacrificeBody.Key():                      listsObject, // #8656
	game.SpeedIncreaseBody.Key():                         listsControllerWithSpeed,
	game.BlitzSacrificeBody().Key():                      listsEpoch,    // #9098
	game.DashReturnBody().Key():                          listsEpoch,    // #9098
	game.WarpExileBody.Key():                             listsWarped,   // #9122
	cardshu.InfestedThrinaxSaprolingsBody.Key():          listsDeparted, // #10216
	effects.SacrificeTheReturnedCreatureBody.Key():       listsObject,   // #10216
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
			var params game.EffectParams
			switch lists {
			case listsController:
				params.Player = me.ID
			case listsControllerWithSpeed:
				params.Player = me.ID
				g.SetSpeedForTest(me.ID, 1)
			case listsEpoch:
				id := effectstest.PushBattlefieldCreature(g, me.ID)
				c, _ := g.LookupCardForEffect(id)
				cards = []uuid.UUID{id}
				params.Amount = c.ObjectEpoch
			case listsObject:
				id := effectstest.PushBattlefieldCreature(g, me.ID)
				c, _ := g.LookupCardForEffect(id)
				params.Object = game.ObjectRef{ID: id, Epoch: c.ObjectEpoch}
			case listsGraveyardObject:
				id := uuid.New()
				me.Graveyard.PushTop(game.Card{InstanceID: id, Owner: me.ID, Controller: me.ID, Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
				c, _ := g.LookupCardForEffect(id)
				cards = []uuid.UUID{id}
				params.Object = game.ObjectRef{ID: id, Epoch: c.ObjectEpoch}
			case listsGraveyard:
				mine, theirs := uuid.New(), uuid.New()
				me.Graveyard.PushTop(game.Card{InstanceID: mine, Owner: me.ID, Controller: me.ID, Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
				opp.Graveyard.PushTop(game.Card{InstanceID: theirs, Owner: opp.ID, Controller: opp.ID, Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
				cards = []uuid.UUID{mine, theirs, effectstest.PushBattlefieldCreature(g, me.ID)}
			case listsWarped:
				params.Amount = g.Turn.Seq + 1
				stolen, gone := effectstest.PushBattlefieldCreature(g, me.ID), effectstest.PushBattlefieldCreature(g, me.ID)
				g.WithWriteLock(func() {
					for i := range g.Battlefield.Cards {
						if g.Battlefield.Cards[i].InstanceID == stolen {
							g.Battlefield.Cards[i].Owner = opp.ID
						}
					}
				})
				if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, gone); err != nil {
					t.Fatalf("move the gone creature off the battlefield: %v", err)
				}
				cards = []uuid.UUID{effectstest.PushBattlefieldCreature(g, me.ID), stolen, gone}
			case listsPermanents:
				cards = []uuid.UUID{
					effectstest.PushToken(g, me.ID, game.Card{Name: "Copy", TypeLine: "Token Creature — Goblin", Power: 1, Toughness: 1}),
					effectstest.PushBattlefieldCreature(g, me.ID),
					effectstest.PushBattlefieldCreature(g, opp.ID),
				}
			case listsExiled:
				gone := effectstest.CoaxExile(g, me.ID, "Gone Bear", "Creature — Bear", false)
				cards = []uuid.UUID{
					exiledCard(g, me.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}),
					exiledCard(g, me.ID, game.Card{Name: "Walker", TypeLine: "Planeswalker — Test", StartingLoyalty: 3}),
					exiledCard(g, opp.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"}),
					gone,
				}
				if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneExile}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, gone); err != nil {
					t.Fatalf("move the gone card out of exile: %v", err)
				}
			}
			var departed uuid.UUID
			if lists == listsDeparted {
				departed = effectstest.B12Creature(g, me.ID, "Doomed Bear", "Creature — Bear", 3, 3)
				g.WithWriteLock(func() {
					if err := g.DestroyPermanentForEffect(departed); err != nil {
						t.Fatalf("destroy the departed creature: %v", err)
					}
				})
			}
			steps, _ := game.DelayedBodyFootprint(key)
			body := bodyRefOf(t, key)
			g.WithWriteLock(func() {
				g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{
					At: game.StepEnd, Controller: me.ID, Label: "Delayed conformance probe", Cards: cards, Body: body, Params: params,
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

			objectKeyed := lists == listsObject || lists == listsGraveyardObject
			if objectKeyed != game.DelayedBodyIsObjectKeyed(key) {
				t.Fatalf("the case lists an object: %v; the body is object-keyed: %v", objectKeyed, game.DelayedBodyIsObjectKeyed(key))
			}
			if (lists == listsEpoch) != game.DelayedBodyIsEpochKeyed(key) {
				t.Fatalf("the case is epoch-keyed: %v; the body is: %v", lists == listsEpoch, game.DelayedBodyIsEpochKeyed(key))
			}
			controller := lists == listsController || lists == listsControllerWithSpeed
			if controller != game.DelayedBodyIsControllerKeyed(key) {
				t.Fatalf("the case names the controller: %v; the body is controller-keyed: %v", controller, game.DelayedBodyIsControllerKeyed(key))
			}
			if (lists == listsWarped) != game.DelayedBodyHasTurnFloor(key) {
				t.Fatalf("the case has a turn floor: %v; the body reads one: %v", lists == listsWarped, game.DelayedBodyHasTurnFloor(key))
			}
			// The steps' listed card is the object for an object-keyed
			// body, as delayedTriggerAccessLocked reads it. The body reads
			// only Params, so the probe resolves as the item does.
			if lists == listsDeparted {
				cp := *item
				cp.Trigger = &game.TriggerContext{Event: game.Event{Kind: game.EventLTB, CardID: departed,
					OldZone: game.ZoneBattlefield, NewZone: game.ZoneGraveyard}}
				item = &cp
			}
			if objectKeyed {
				cp := *item
				cp.Targets = append(append([]game.TargetRef(nil), item.Targets...), game.TargetRef{Kind: game.TargetCard, ID: params.Object.ID})
				item = &cp
			}
			resolveWithinDeclaration(t, g, item, steps)
		})
	}
}

// resolveWithinDeclaration resolves an engine-made item on its board and
// fails on anything it changes or emits outside what the trigger-order
// check reads off steps, the item's declared footprint.
func resolveWithinDeclaration(t *testing.T, g *game.Game, item *game.StackItem, steps []game.FootprintStep) {
	t.Helper()
	ok := false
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
		if a.speed != b.speed && !decl.Speeds[id] {
			t.Errorf("player %s's speed changed (%d → %d) undeclared", id, b.speed, a.speed)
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
	entries := append([]game.FootprintEntryDeclaration(nil), decl.Entries...)
	for id, a := range after.objects {
		if _, was := before.objects[id]; was || confZoneOf(a) == "exile" && len(decl.Writes) > 0 {
			continue
		}
		if confZoneOf(a) == "battlefield" && decl.Emits[game.EventETB] && takeEntry(g, id, &entries) {
			continue
		}
		t.Errorf("new object %s undeclared: %q", id, a)
	}
}

// bodyRefOf is the registered body for a key.
func bodyRefOf(t *testing.T, key string) game.BodyRef {
	for _, b := range []game.BodyRef{
		effects.SacrificeListedCardsBody, effects.ExileListedCardsBody, effects.DrawOneBody, effects.PortentDrawBody,
		effects.ReturnExiledToOwnersBody, effects.ReturnExiledToOwnersTappedBody,
		effects.ReturnExiledWithAdditionalCountersBody, effects.ReturnExiledLandsTappedBody,
		effects.StdB66MeekAttackSacrifice, effects.Cmdr2S12SoulstokeSacrifice,
		effects.ZaraReturnToHandBody, effects.ReturnListedGraveyardToHandBody, effects.ReturnExiledWithAPlusOneCounterBody,
		cardsa.AgyremReturnToBattlefieldBody, cardsa.AgyremReturnToHandBody,
		game.MonarchDrawBody, game.DecayedSacrificeBody, game.SpeedIncreaseBody, game.WarpExileBody,
		game.BlitzSacrificeBody(), game.DashReturnBody(), cardshu.InfestedThrinaxSaprolingsBody,
		effects.SacrificeTheReturnedCreatureBody,
	} {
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

// exiledCard puts a card owned by owner into exile.
func exiledCard(g *game.Game, owner uuid.UUID, c game.Card) uuid.UUID {
	c.InstanceID, c.Owner, c.Controller = uuid.New(), owner, owner
	g.Exile.PushTop(c)
	return c.InstanceID
}

// takeEntry matches a permanent that entered against a declared entry:
// one under the same player that may be a land, if it is one. It uses
// up a returning card's entry; a token step's covers every token it makes.
func takeEntry(g *game.Game, id uuid.UUID, entries *[]game.FootprintEntryDeclaration) bool {
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		return false
	}
	for i, e := range *entries {
		if e.Controller == c.Controller && (!e.Nonland || !c.IsLand()) {
			// One token step declares one entry however many tokens it
			// makes, as footprint_conformance_test.go reads it (Infested
			// Thrinax's Saprolings, #10216). A card returning is one entry.
			if !c.IsToken() {
				*entries = append((*entries)[:i], (*entries)[i+1:]...)
			}
			return true
		}
	}
	return false
}
