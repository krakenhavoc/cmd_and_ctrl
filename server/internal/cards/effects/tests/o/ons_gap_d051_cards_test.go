package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ons_gap_d051_cards_test.go — Onslaught, GAP5 batch d051 (#5610, S82).

const (
	d051MarshalOracle    = "87105cdf-c28e-4fd9-83d0-0fef1704b174"
	d051ValeskOracle     = "d094f78b-acec-4181-9fee-ca523fb8ccc5"
	d051ThraggOracle     = "1a02cb6d-965a-4eeb-b126-8e153d4832a2"
	d051UndorakOracle    = "a932e265-604a-4aed-b8a9-6234a3db16a5"
	d051SparksmithOracle = "b27bc09a-ebea-498c-87f2-753852569a73"
	d051BasherOracle     = "4891923b-9c8c-4816-9623-d9362e4eb503"
	d051HandlerOracle    = "01990628-12b4-49c9-af3d-03120891efc4"
	d051GournaOracle     = "413e8f01-4ee0-48df-8647-c614db38681e"
	d051WolverineOracle  = "245b62a8-b606-4106-87c3-a60ce3e16906"
	d051SpyNetworkOracle = "81a5893a-764c-41ea-ba81-346b3c7558a4"
)

func TestD051CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d051MarshalOracle:    "Skirk Fire Marshal",
		d051ValeskOracle:     "Skittish Valesk",
		d051ThraggOracle:     "Snapping Thragg",
		d051UndorakOracle:    "Snarling Undorak",
		d051SparksmithOracle: "Sparksmith",
		d051BasherOracle:     "Spined Basher",
		d051HandlerOracle:    "Spitfire Handler",
		d051GournaOracle:     "Spitting Gourna",
		d051WolverineOracle:  "Spurred Wolverine",
		d051SpyNetworkOracle: "Spy Network",
	} {
		def, ok := effects.Lookup(oracle)
		if !ok || def.Name != name || def.Completeness != effects.CompletenessFull || len(def.Caveats) != 0 {
			t.Errorf("%s: %+v, %v", name, def, ok)
		}
	}
}

func TestD051MorphCostsAreThePrintedOnes(t *testing.T) {
	for _, tc := range []struct{ name, oracle, faceUp string }{
		{"Skittish Valesk", d051ValeskOracle, "{5}{R}"},
		{"Snapping Thragg", d051ThraggOracle, "{4}{R}{R}"},
		{"Snarling Undorak", d051UndorakOracle, "{1}{G}{G}"},
		{"Spined Basher", d051BasherOracle, "{2}{B}"},
		{"Spitting Gourna", d051GournaOracle, "{4}{G}"},
	} {
		ac := game.AlternativeCostByKey(tc.oracle, "morph")
		if ac == nil || ac.FaceDown == nil || ac.ManaCost != effects.MorphCastCost || ac.FaceDown.FaceUpCost != tc.faceUp {
			t.Errorf("%s morph = %+v", tc.name, ac)
		}
	}
}

func TestD051PrintedKeywords(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	m := effectstest.B12Push(g, me.ID, "Skirk Fire Marshal", "Creature — Goblin", d051MarshalOracle, 2, 2)
	if c := effectstest.LayeredCard(t, g, m); !game.HasKeyword(&c, "protection from red") {
		t.Errorf("Marshal keywords %v", c.Keywords)
	}
	gn := effectstest.B12Push(g, me.ID, "Spitting Gourna", "Creature — Beast", d051GournaOracle, 3, 4)
	if !effectstest.HasKeywordOnBattlefield(t, g, gn, "reach") {
		t.Error("Gourna has no reach")
	}
}

func TestD051SkirkFireMarshalTapsFiveGoblinsForTenDamageToEverything(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	marshal := effectstest.B12Push(g, me.ID, "Skirk Fire Marshal", "Creature — Goblin", d051MarshalOracle, 2, 2)
	var goblins []uuid.UUID
	goblins = append(goblins, marshal)
	for i := 0; i < 4; i++ {
		goblins = append(goblins, effectstest.B12Creature(g, me.ID, "Goblin", "Creature — Goblin", 1, 1))
	}
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.TapForTest(t, g, goblins[4])
	if err := g.ActivateCatalogAbility(me.ID, marshal, 0, game.ActivateAbilityParams{Strict: true, TapIDs: goblins}); err == nil {
		t.Fatal("tapped an already tapped Goblin as one of the five")
	}
	effectstest.Untap(g, goblins[4])
	lives := map[*game.Player]int{}
	for _, p := range g.Seats {
		lives[p] = p.Life
	}
	if err := g.ActivateCatalogAbility(me.ID, marshal, 0, game.ActivateAbilityParams{Strict: true, TapIDs: goblins[:4]}); err == nil {
		t.Fatal("paid with four Goblins")
	}
	if err := g.ActivateCatalogAbility(me.ID, marshal, 0, game.ActivateAbilityParams{Strict: true, TapIDs: goblins}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	for p, before := range lives {
		if p.Life != before-10 {
			t.Errorf("%v: life %d -> %d, want 10 less", p.ID, before, p.Life)
		}
	}
	for _, id := range append(goblins, bear) {
		if g.Battlefield.Contains(id) {
			t.Error("a creature survived 10 damage")
		}
	}
}

// At the beginning of your upkeep the controller calls a coin; a lost flip
// turns the Valesk face down. Both outcomes are seen over fresh tables.
func TestD051SkittishValeskFlipsAtUpkeepAndMayTurnFaceDown(t *testing.T) {
	sawKeep, sawDown := false, false
	for i := 0; i < 80 && !(sawKeep && sawDown); i++ {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		valesk := effectstest.B12Push(g, me.ID, "Skittish Valesk", "Creature — Beast", d051ValeskOracle, 5, 5)
		g.WithWriteLock(func() {
			g.EmitEvent(game.Event{Kind: game.EventBeginUpkeep, Actor: me.ID})
		})
		effectstest.PassPriorityAroundTable(t, g)
		ask := effectstest.LatestChoiceOfKind(g, game.PendingChoiceCoinCall)
		if ask == nil {
			t.Fatal("no coin call at the upkeep")
		}
		flips := len(effectstest.RandomEvents(g, game.EventFlipCoin))
		if err := g.ResolveCoinCall(ask.ID, me.ID, "heads"); err != nil {
			t.Fatalf("ResolveCoinCall: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		evs := effectstest.RandomEvents(g, game.EventFlipCoin)
		if len(evs) != flips+1 {
			t.Fatalf("%d coins flipped, want 1", len(evs)-flips)
		}
		c, ok := effectstest.BattlefieldCard(g, valesk)
		if !ok {
			t.Fatal("the Valesk left the battlefield")
		}
		if won := evs[len(evs)-1].Won; won {
			sawKeep = true
			if c.FaceDown {
				t.Fatal("won the flip but turned face down")
			}
		} else {
			sawDown = true
			if !c.FaceDown {
				t.Fatal("lost the flip but stayed face up")
			}
		}
	}
	if !sawKeep || !sawDown {
		t.Fatalf("outcomes seen: keep=%v down=%v", sawKeep, sawDown)
	}
}

func TestD051SnappingThraggMayDealThreeToTheDamagedPlayersCreature(t *testing.T) {
	for _, yes := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		other := g.Seats[2]
		thragg := effectstest.B12Push(g, me.ID, "Snapping Thragg", "Creature — Beast", d051ThraggOracle, 3, 3)
		victim := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 4, 4)
		elsewhere := effectstest.B12Creature(g, other.ID, "Elsewhere", "Creature — Ogre", 4, 4)
		effectstest.BrAttack(t, g, thragg)
		effectstest.AdvanceTo(t, g, game.StepCombatDamage)
		effectstest.B04WaitForPick(t, g, me.ID)
		p := effectstest.LatestPickTarget(g, me.ID)
		if p == nil || effectstest.HasID(p.PickTargetCards, elsewhere) || !effectstest.HasID(p.PickTargetCards, victim) {
			t.Fatalf("pick offered %+v: only the damaged player's creatures", p)
		}
		effectstest.PickCard(t, g, me.ID, victim)
		effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, yes)
		effectstest.PassPriorityAroundTable(t, g)
		g.RunStateChecksForTest()
		v := effectstest.FindBattlefieldCardForTest(g, victim)
		if v == nil {
			t.Fatalf("yes=%v: a 4/4 died to 3 damage", yes)
		}
		if got := v.DamageMarked; (got == 3) != yes {
			t.Errorf("yes=%v: the Ogre has %d damage", yes, got)
		}
	}
}

func TestD051SnarlingUndorakPumpsABeastOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	undorak := effectstest.B12Push(g, me.ID, "Snarling Undorak", "Creature — Beast", d051UndorakOracle, 3, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	beast := effectstest.B12Creature(g, me.ID, "Other Beast", "Creature — Beast", 2, 2)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{G}{C}{C}"); err != nil {
		t.Fatal(err)
	}
	if err := g.ActivateCatalogAbility(me.ID, undorak, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(bear)}); err == nil {
		t.Fatal("targeted a Bear")
	}
	if err := g.ActivateCatalogAbility(me.ID, undorak, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(beast)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LayeredCard(t, g, beast); c.CurrentPower() != 3 || c.CurrentToughness() != 3 {
		t.Fatalf("Beast is %d/%d, want 3/3", c.CurrentPower(), c.CurrentToughness())
	}
}

func TestD051SparksmithDealsXToTheCreatureAndToYou(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	smith := effectstest.B12Push(g, me.ID, "Sparksmith", "Creature — Goblin", d051SparksmithOracle, 1, 1)
	effectstest.B12Creature(g, opp.ID, "Their Goblin", "Creature — Goblin", 1, 1)
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 5, 5)
	before := me.Life
	if err := g.ActivateCatalogAbility(me.ID, smith, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(ogre)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageMarkedOn(g, ogre); got != 2 {
		t.Fatalf("the Ogre took %d damage, want 2 (two Goblins)", got)
	}
	if me.Life != before-2 {
		t.Fatalf("life %d -> %d, want 2 less", before, me.Life)
	}
}

func TestD051SpitfireHandlerCantBlockGreaterPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 3, 3)
	small := effectstest.B12Creature(g, me.ID, "Small", "Creature — Bear", 1, 1)
	handler := effectstest.B12Push(g, opp.ID, "Spitfire Handler", "Creature — Goblin", d051HandlerOracle, 1, 1)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, id := range []uuid.UUID{attacker, small} {
		if err := g.DeclareAttacker(id, opp.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(handler, attacker); err == nil {
		t.Fatal("a 1-power Handler blocked a 3-power attacker")
	}
	if err := g.DeclareBlocker(handler, small); err != nil {
		t.Fatalf("a 1-power Handler could not block a 1-power attacker: %v", err)
	}
}

// Equal power may be blocked ("greater than" is strict), and the {R} pump
// raises the Handler's own power by one until end of turn.
func TestD051SpitfireHandlerMayBlockEqualPowerAndPumpsForR(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
	handler := effectstest.B12Push(g, opp.ID, "Spitfire Handler", "Creature — Goblin", d051HandlerOracle, 1, 1)
	opp.ManaPool.AddMana(game.ManaToken{Color: "R"})
	if err := g.ActivateCatalogAbility(opp.ID, handler, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("pump: %v", err)
	}
	effectstest.ResolveTopOfStack(t, g)
	if c := effectstest.LayeredCard(t, g, handler); c.CurrentPower() != 2 || c.CurrentToughness() != 1 {
		t.Fatalf("pumped Handler is %d/%d, want 2/1", c.CurrentPower(), c.CurrentToughness())
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(handler, attacker); err != nil {
		t.Fatalf("a 2-power Handler could not block a 2-power attacker: %v", err)
	}
}

func TestD051SpurredWolverineTapsTwoBeastsForFirstStrike(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	wolf := effectstest.B12Push(g, me.ID, "Spurred Wolverine", "Creature — Wolverine Beast", d051WolverineOracle, 3, 2)
	beast := effectstest.B12Creature(g, me.ID, "Beast", "Creature — Beast", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, wolf, 0, game.ActivateAbilityParams{Strict: true, TapIDs: []uuid.UUID{wolf, bear}, Targets: effectstest.CardTarget(bear)}); err == nil {
		t.Fatal("tapped a Bear as one of the two Beasts")
	}
	if err := g.ActivateCatalogAbility(me.ID, wolf, 0, game.ActivateAbilityParams{Strict: true, TapIDs: []uuid.UUID{wolf, beast}, Targets: effectstest.CardTarget(bear)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "first strike") {
		t.Fatal("the target did not gain first strike")
	}
	for _, id := range []uuid.UUID{wolf, beast} {
		if c := effectstest.FindBattlefieldCardForTest(g, id); c == nil || !c.Tapped {
			t.Error("a paying Beast stayed untapped")
		}
	}
}

func TestD051SpyNetworkLooksAtHandFaceDownCreaturesAndTheTopCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.SeedLibrary(me, "M1", "M2", "M3", "M4", "M5")
	effectstest.SeedLibrary(opp, "T1", "T2", "T3")
	card := effectstest.RfdHandCard(opp, "Hidden Card", "Sorcery", "{1}", "", 0, 0)
	down := effectstest.B12Creature(g, opp.ID, "Morphed", "Creature — Ogre", 3, 3)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Ogre", 3, 3)
	g.WithWriteLock(func() { g.TurnFaceDownListedForEffect(uuid.Nil, nil, down) })
	known := func(id uuid.UUID) bool {
		c := effectstest.FindBattlefieldCardForTest(g, id)
		return c != nil && c.IsKnownTo(me.ID)
	}
	if known(down) {
		t.Fatal("the caster could read an opposing face-down creature before Spy Network")
	}
	handKnown := func() bool {
		for i := range opp.Hand.Cards {
			if opp.Hand.Cards[i].InstanceID == card {
				return opp.Hand.Cards[i].IsKnownTo(me.ID)
			}
		}
		t.Fatal("the card left the hand")
		return false
	}
	if handKnown() {
		t.Fatal("the caster knew the hand before Spy Network")
	}
	_ = mine
	effectstest.CastCatalogSpell(t, g, "Spy Network", "Instant", d051SpyNetworkOracle, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if !known(down) {
		t.Error("the caster did not get to look at the face-down creature")
	}
	if !handKnown() {
		t.Error("the caster did not look at the hand")
	}
	// The top card of their library is looked at and goes back on top (Mishra's
	// Bauble's look: one card has one order, so nothing is asked), then the
	// caster looks at their own top four.
	top, _ := opp.Library.Top()
	if !top.IsKnownTo(me.ID) {
		t.Error("the caster did not look at the top card of their library")
	}
	c := effectstest.LookAtTopChoiceFor(g, me.ID)
	if c == nil || len(c.ScryCards) != 4 || c.FromPlayer != me.ID {
		t.Fatalf("look = %+v, want four cards of the caster's library", c)
	}
	reordered := []uuid.UUID{c.ScryCards[3], c.ScryCards[0], c.ScryCards[1], c.ScryCards[2]}
	if err := g.ResolveLookAtTop(c.ID, me.ID, reordered); err != nil {
		t.Fatalf("ResolveLookAtTop: %v", err)
	}
}
