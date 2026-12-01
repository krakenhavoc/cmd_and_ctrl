package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c014_cards_test.go — S82 gap batch c014 (#5555 Duel Decks: Ajani vs.
// Nicol Bolas, #5556 Magic 2015). Every test plays the real catalog entry
// through the engine.

const (
	c014Tornado     = "822cecd9-f93e-4fd4-a496-9bec653b4099"
	c014Aquamorph   = "ed47dd31-f7cd-4ecb-960f-470cb8f4ed3c"
	c014Trickster   = "11a163cc-ade3-4b55-b50e-3b3bf7e1962c"
	c014EchoTracer  = "34efa2fe-95ef-4a06-9a84-97f03ec68908"
	c014HoldLine    = "1ff55bbd-cde2-4fe9-a129-16790831d665"
	c014Stonecloak  = "b2d597f4-162f-4adc-9dc9-6d44815b7a68"
	c014CausticTar  = "2b5f70ec-33da-4dff-9cff-fe05eb906685"
	c014Obedience   = "312a831a-5da9-4a22-9974-f2d90ae3eb75"
	c014FugitiveWiz = "381fa2a9-69fc-4558-a0ac-fb99c6f8d77f"
	c014Captain     = "b6801429-3995-4571-92f9-ef211675c5d5"
)

func TestS82OldC014EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		c014Tornado: "Tornado Elemental", c014Aquamorph: "Aquamorph Entity", c014Trickster: "Coral Trickster",
		c014EchoTracer: "Echo Tracer", c014HoldLine: "Hold the Line", c014Stonecloak: "Stonecloaker",
		c014CausticTar: "Caustic Tar", c014Obedience: "Endless Obedience", c014FugitiveWiz: "Fugitive Wizard",
		c014Captain: "Preeminent Captain",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestS82OldC014MorphCostsAreThePrintedOnes(t *testing.T) {
	for _, tc := range []struct{ name, oracle, cost string }{
		{"Aquamorph Entity", c014Aquamorph, "{2}{U}"},
		{"Coral Trickster", c014Trickster, "{U}"},
		{"Echo Tracer", c014EchoTracer, "{2}{U}"},
	} {
		ac := game.AlternativeCostByKey(tc.oracle, "morph")
		if ac == nil || ac.FaceDown == nil || ac.FaceDown.FaceUpCost != tc.cost || ac.ManaCost != effects.MorphCastCost {
			t.Errorf("%s: morph %+v, want face-up %s", tc.name, ac, tc.cost)
		}
	}
}

func c014CastFaceDown(t *testing.T, g *game.Game, name, typeLine, oracle string) uuid.UUID {
	t.Helper()
	id := effectstest.CastWithAltCost(t, g, name, typeLine, oracle, "morph")
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.FindCardAnywhere(t, g, id); !c.FaceDownIsPermanent() {
		t.Fatalf("%s did not enter face down", name)
	}
	return id
}

func c014TurnUp(t *testing.T, g *game.Game, id uuid.UUID, mana ...string) {
	t.Helper()
	p := g.Seats[g.Turn.ActiveSeat]
	g.WithWriteLock(func() { p.ManaPool.AddMana(effectstest.ManaTokens(mana...)...) })
	if err := g.PerformSpecialAction(p.ID, id, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
}

func TestS82OldC014AquamorphEntityChoosesItsShapeAsItTurnsFaceUp(t *testing.T) {
	for _, tc := range []struct{ pick, p, tough int }{{0, 5, 1}, {1, 1, 5}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		id := c014CastFaceDown(t, g, "Aquamorph Entity", "Creature — Shapeshifter", c014Aquamorph)
		if p, tough := effectstest.PtOf(t, g, id); p != 2 || tough != 2 {
			t.Fatalf("face down it is %d/%d, want 2/2", p, tough)
		}
		c014TurnUp(t, g, id, "U", "C", "C")
		effectstest.AnswerOptionPick(t, g, me.ID, tc.pick)
		effectstest.PassPriorityAroundTable(t, g)
		if _, ok := effectstest.BattlefieldCard(g, id); !ok {
			t.Fatalf("pick %d: it died before the answer", tc.pick)
		}
		if p, tough := effectstest.PtOf(t, g, id); p != tc.p || tough != tc.tough {
			t.Errorf("pick %d: it is %d/%d, want %d/%d", tc.pick, p, tough, tc.p, tc.tough)
		}
	}
}

func TestS82OldC014AquamorphEntityChoosesItsShapeAsItEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMainForCost(t, g)
	id := effectstest.PushHandCardWithManaCost(me, "Aquamorph Entity", "Creature — Shapeshifter", "")
	for i := range me.Hand.Cards {
		if me.Hand.Cards[i].InstanceID == id {
			me.Hand.Cards[i].OracleID = c014Aquamorph
		}
	}
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOptionPick(t, g, me.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, id); p != 1 || tough != 5 {
		t.Errorf("it is %d/%d, want 1/5", p, tough)
	}
}

func TestS82OldC014EchoTracerBouncesTheTarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	id := c014CastFaceDown(t, g, "Echo Tracer", "Creature — Human Wizard", c014EchoTracer)
	c014TurnUp(t, g, id, "U", "C", "C")
	effectstest.AnswerFirstPickTarget(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) == g.Battlefield.Contains(id) {
		t.Errorf("exactly one creature should have been returned (Bear on battlefield %v, Tracer %v)", g.Battlefield.Contains(bear), g.Battlefield.Contains(id))
	}
}

func TestS82OldC014CoralTricksterTapsOrUntapsAPermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	land := effectstest.PushLandFor(g, opp.ID, "Island", "Basic Land — Island")
	id := c014CastFaceDown(t, g, "Coral Trickster", "Creature — Merfolk Rogue", c014Trickster)
	c014TurnUp(t, g, id, "U")
	effectstest.AnswerFirstPickTarget(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	// The prompt asks tap, untap or neither: take "tap" (the first option).
	effectstest.AnswerOptionPick(t, g, me.ID, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.PermanentTapped(g, land) {
		t.Error("the targeted land was not tapped")
	}
}

func TestS82OldC014HoldTheLinePumpsOnlyBlockers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 3, 3)
	blocker := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Bear", 2, 6)
	idle := effectstest.B12Creature(g, opp.ID, "Idle", "Creature — Bear", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, attacker)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := effectstest.MbBlock(g, blocker, attacker); err != nil {
		t.Fatal(err)
	}
	effectstest.LockInBlocks(t, g)
	id := uuid.New()
	opp.Hand.PushTop(game.Card{InstanceID: id, Name: "Hold the Line", TypeLine: "Instant", OracleID: c014HoldLine, Owner: opp.ID, Controller: opp.ID})
	effectstest.FillPool(opp, 1)
	effectstest.FloatMana(t, g, opp, "{W}{W}")
	if err := g.CastSpell(opp.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, blocker); p != 9 || tough != 13 {
		t.Errorf("the blocker is %d/%d, want 9/13", p, tough)
	}
	if p, tough := effectstest.PtOf(t, g, idle); p != 2 || tough != 2 {
		t.Errorf("the idle creature is %d/%d, want 2/2", p, tough)
	}
	if p, tough := effectstest.PtOf(t, g, attacker); p != 3 || tough != 3 {
		t.Errorf("the attacker is %d/%d, want 3/3", p, tough)
	}
}

func TestS82OldC014StonecloakerReturnsACreatureAndExilesAGraveyardCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	friend := effectstest.B12Creature(g, me.ID, "Friend", "Creature — Bear", 2, 2)
	dead := effectstest.PushGraveyardCardTyped(me, "Dead Card", "Sorcery")
	id := effectstest.B12PlayFromHand(t, g, "Stonecloaker", "Creature — Gargoyle", c014Stonecloak, game.CastSpellParams{})
	// Answer whatever the two enters triggers ask, in whatever order the table
	// raises it, until the stack is empty again.
	for i := 0; i < 12; i++ {
		switch {
		case hasPendingKind(g, game.PendingChoiceTriggerOrder):
			effectstest.AnswerTriggerOrderInOfferedOrder(t, g)
		case hasPendingKind(g, game.PendingChoiceOwnPermanents):
			effectstest.AnswerOwnPermanents(t, g, me.ID, friend)
		case hasPendingKind(g, game.PendingChoicePickTarget):
			effectstest.AnswerFirstPickTarget(t, g)
		default:
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
	if g.Battlefield.Contains(friend) {
		t.Error("the chosen creature was not returned")
	}
	if !effectstest.HandHasID(me, friend) {
		t.Error("the chosen creature is not in hand")
	}
	if effectstest.B12ZoneOf(g, dead) != game.ZoneExile {
		t.Errorf("the graveyard card is in %v, want exile", effectstest.B12ZoneOf(g, dead))
	}
	if !g.Battlefield.Contains(id) {
		t.Error("Stonecloaker left the battlefield")
	}
	for _, kw := range []string{"flash", "flying"} {
		if !effectstest.HasKeywordOnBattlefield(t, g, id, kw) {
			t.Errorf("no %s", kw)
		}
	}
}

func TestS82OldC014TornadoElementalHitsFlyersAndAssignsAsThoughUnblocked(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	bird := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Bird", TypeLine: "Creature — Bird",
		Power: 1, Toughness: 9, Keywords: []string{"flying"}, Owner: opp.ID, Controller: opp.ID})
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 9)
	id := effectstest.B12PlayFromHand(t, g, "Tornado Elemental", "Creature — Elemental", c014Tornado, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageMarkedOn(g, bird); got != 6 {
		t.Errorf("the flyer took %d, want 6", got)
	}
	if got := effectstest.DamageMarkedOn(g, bear); got != 0 {
		t.Errorf("the ground creature took %d, want 0", got)
	}
	if got := effectstest.DamageMarkedOn(g, id); got != 0 {
		t.Errorf("the Elemental took %d, want 0", got)
	}
	if !effectstest.ApaLive(g, id).Effective().AssignsAsThoughUnblocked {
		t.Error("the Elemental cannot assign its combat damage as though it weren't blocked")
	}
}

func TestS82OldC014EndlessObedienceReanimatesFromAnyGraveyardWithConvoke(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	theirs := effectstest.PushCatalogGraveyardCard(opp, "Their Giant", "Creature — Giant", "", 4, 4)
	effectstest.CastCatalogSpell(t, g, "Endless Obedience", "Sorcery", c014Obedience, []game.TargetRef{{Kind: game.TargetCard, ID: theirs}})
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, theirs)
	if !ok || c.Controller != me.ID {
		t.Errorf("the creature did not enter under my control (found %v, controller %v)", ok, c.Controller)
	}
	spec, _ := effects.Lookup(c014Obedience)
	if spec.TapCost == nil {
		t.Error("no convoke tap cost")
	}
}

func TestS82OldC014CausticTarLetsTheLandsControllerDrainThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	land := effectstest.GaPut(g, me.ID, "Swamp", "Basic Land — Swamp", "")
	effectstest.PushAuraOnLand(t, g, me.ID, "Caustic Tar", c014CausticTar, land)
	idx, ref := effectstest.GrantedActivatedIndex(t, g, land)
	if idx < 0 {
		t.Fatal("the enchanted land has no granted ability")
	}
	life := opp.Life
	if err := g.ActivateCatalogAbility(me.ID, land, idx, game.ActivateAbilityParams{Ref: ref,
		Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-3 {
		t.Errorf("life %d → %d, want -3", life, opp.Life)
	}
	if !effectstest.PermanentTapped(g, land) {
		t.Error("the land was not tapped for the cost")
	}
}

func TestS82OldC014PreeminentCaptainPutsASoldierTappedAndAttacking(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	captain := effectstest.PushCatalogPermanent(g, me.ID, "Preeminent Captain", "Creature — Kithkin Soldier", c014Captain, false)
	soldier := game.NewCard("Hand Soldier", me.ID)
	soldier.TypeLine, soldier.ManaCost, soldier.Power, soldier.Toughness = "Creature — Human Soldier", "{4}", 3, 3
	me.Hand.PushTop(soldier)
	bear := game.NewCard("Hand Bear", me.ID)
	bear.TypeLine, bear.ManaCost, bear.Power, bear.Toughness = "Creature — Bear", "{1}", 1, 1
	me.Hand.PushTop(bear)
	effectstest.DeclareAttack(t, g, opp.ID, captain)
	effectstest.LockInAttacks(t, g)
	pc := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pc == nil {
		effectstest.PassPriorityAroundTable(t, g)
		pc = effectstest.ChooseCardsChoiceFor(g, me.ID)
	}
	if pc == nil {
		t.Fatal("no choose-cards prompt")
	}
	for _, id := range pc.ChooseCards {
		if id == bear.InstanceID {
			t.Error("a non-Soldier was offered")
		}
	}
	effectstest.AnswerChooseCards(t, g, me.ID, soldier.InstanceID)
	effectstest.AnswerOptionPick(t, g, me.ID, 0)
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := g.LookupCardForEffect(soldier.InstanceID)
	if !ok || !c.Tapped || c.AttackingTarget == uuid.Nil {
		t.Errorf("the put Soldier: found=%v tapped=%v attacking=%v, want tapped and attacking", ok, c.Tapped, c.AttackingTarget)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, captain, "first strike") {
		t.Error("no first strike")
	}
}

func hasPendingKind(g *game.Game, kind game.PendingChoiceKind) bool {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == kind {
			return true
		}
	}
	return false
}
