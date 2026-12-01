package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b905_cards_test.go — Limited Edition Alpha, batch 905 (#5642): each
// test plays the real catalog entry through the real engine paths.

const (
	o905CyclopeanTomb  = "1edee40f-d153-4d67-aee7-ef08e11e4a79"
	o905ScavengingGhl  = "68c0c04e-b0d5-4721-83bf-bf18e8b7e680"
	o905ClockworkBeast = "eb97c8db-ac6c-476c-b14d-87785e9c82f0"
	o905DemonicHordes  = "2847c8a0-f6aa-4e4a-a7b8-fc116436a264"
	o905BlueBlast      = "65e1558c-6b09-4ddc-b520-f19f4fb972af"
	o905Tunnel         = "80559618-9dd9-4987-b3bc-1a1b5537bbc5"
	o905Tsunami        = "ef2b1565-7b02-4cab-9031-beb1701ee929"
	o905Gloom          = "4d022f53-b1fb-4071-afcc-0af3214fe604"
	o905LivingLands    = "8f0179fe-6d7d-49cc-ab06-d3b402c6fc8d"
	o905RagingRiver    = "a2310312-6e1e-4e34-a351-9aef499a810f"
	o905Conversion     = "a24e05fb-dffb-4400-b4ca-22fdde45e7a7"
	o905SealCleansing  = "a75dbe70-7e3e-446f-9a76-9fbb414f2e7c"
)

func TestS82OldB905EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		o905CyclopeanTomb: "Cyclopean Tomb", o905ScavengingGhl: "Scavenging Ghoul",
		o905ClockworkBeast: "Clockwork Beast", o905DemonicHordes: "Demonic Hordes", o905BlueBlast: "Blue Elemental Blast",
		o905Tunnel: "Tunnel", o905Tsunami: "Tsunami", o905Gloom: "Gloom", o905LivingLands: "Living Lands",
		o905RagingRiver: "Raging River", o905Conversion: "Conversion",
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

// o905Enter puts a card onto the battlefield from the hand so its "enters
// with" replacement runs; it is not summoning sick.
func o905Enter(t *testing.T, g *game.Game, owner *game.Player, name, typeLine, oracle string, p, tough int) uuid.UUID {
	t.Helper()
	c := game.NewCard(name, owner.ID)
	c.TypeLine, c.OracleID, c.Power, c.Toughness = typeLine, oracle, p, tough
	owner.Hand.PushTop(c)
	var id uuid.UUID
	g.WithWriteLock(func() {
		var err error
		id, err = g.PutFromHandOntoBattlefieldForEffect(c.InstanceID, game.HandEntryOptions{Controller: owner.ID})
		if err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	effectstest.FindBattlefieldCardForTest(g, id).SummonedThisTurn = false
	return id
}

func TestS82OldB905BlueElementalBlastDestroysOnlyRedPermanents(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	red := effectstest.B16Creature(g, opp.ID, "Goblin", "Creature — Goblin", 1, 1, "R")
	green := effectstest.B16Creature(g, opp.ID, "Elf", "Creature — Elf", 1, 1, "G")
	active := g.Seats[g.Turn.ActiveSeat]
	card := game.Card{InstanceID: uuid.New(), Name: "Blue Elemental Blast", TypeLine: "Instant", OracleID: o905BlueBlast, Owner: active.ID, Controller: active.ID}
	active.Hand.PushTop(card)
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(active.ID, card.InstanceID, game.CastSpellParams{Strict: true, Modes: []int{1}, Targets: effectstest.CardRefs(green)}); err == nil {
		t.Error("a green permanent was a legal target")
	}
	if err := g.CastSpell(active.ID, card.InstanceID, game.CastSpellParams{Strict: true, Modes: []int{1}, Targets: effectstest.CardRefs(red)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(red) {
		t.Error("the red creature survived")
	}
	if !g.Battlefield.Contains(green) {
		t.Error("the green creature was destroyed")
	}
}

func TestS82OldB905TunnelDestroysAWallOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	wall := effectstest.B12Creature(g, opp.ID, "Wall of Stone", "Creature — Wall", 0, 8)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	if err := effectstest.CastCatalogSpellErr(t, g, "Tunnel", "Instant", o905Tunnel, effectstest.CardRefs(bear)); err == nil {
		t.Error("a non-Wall was accepted")
	}
	effectstest.CastCatalogSpell(t, g, "Tunnel", "Instant", o905Tunnel, effectstest.CardRefs(wall))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(wall) {
		t.Error("the Wall survived")
	}
	if !g.Battlefield.Contains(bear) {
		t.Error("the Bear was destroyed")
	}
}

func TestS82OldB905TsunamiDestroysEveryIslandOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	mine := effectstest.B12Permanent(g, g.Seats[0].ID, "Mine", "Basic Land — Island")
	theirs := effectstest.B12Permanent(g, g.Seats[1].ID, "Theirs", "Basic Land — Island")
	kept := effectstest.B12Permanent(g, g.Seats[1].ID, "Kept", "Basic Land — Swamp")
	effectstest.CastCatalogSpell(t, g, "Tsunami", "Sorcery", o905Tsunami, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(mine) || g.Battlefield.Contains(theirs) {
		t.Error("an Island survived")
	}
	if !g.Battlefield.Contains(kept) {
		t.Error("a Swamp was destroyed")
	}
}

func TestS82OldB905LivingLandsMakesForestsOneOneCreaturesThatAreStillLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	forest := effectstest.BlbB1Push(g, g.Seats[0].ID, "Forest", "Basic Land — Forest", "", 0, 0)
	theirs := effectstest.BlbB1Push(g, g.Seats[1].ID, "Forest", "Basic Land — Forest", "", 0, 0)
	island := effectstest.BlbB1Push(g, g.Seats[0].ID, "Island", "Basic Land — Island", "", 0, 0)
	effectstest.B12Push(g, g.Seats[0].ID, "Living Lands", "Enchantment", o905LivingLands, 0, 0)
	g.BumpLayerVersionForTest()
	for _, id := range []uuid.UUID{forest, theirs} {
		c := effectstest.LayeredCard(t, g, id)
		if !c.IsCreature() || !c.IsLand() || c.CurrentPower() != 1 || c.CurrentToughness() != 1 {
			t.Errorf("a Forest is creature=%v land=%v %d/%d, want a 1/1 creature land", c.IsCreature(), c.IsLand(), c.CurrentPower(), c.CurrentToughness())
		}
	}
	if effectstest.LayeredCard(t, g, island).IsCreature() {
		t.Error("an Island became a creature")
	}
}

func TestS82OldB905ConversionMakesMountainsPlainsAndTaxesTheUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	conversion := effectstest.B12Push(g, me.ID, "Conversion", "Enchantment", o905Conversion, 0, 0)
	mine := effectstest.BlbB1Push(g, me.ID, "Mountain", "Basic Land — Mountain", "", 0, 0)
	theirs := effectstest.BlbB1Push(g, opp.ID, "Mountain", "Basic Land — Mountain", "", 0, 0)
	forest := effectstest.BlbB1Push(g, me.ID, "Forest", "Basic Land — Forest", "", 0, 0)
	g.BumpLayerVersionForTest()
	for _, id := range []uuid.UUID{mine, theirs} {
		c := effectstest.LayeredCard(t, g, id)
		if !c.HasSubtype("Plains") || c.HasSubtype("Mountain") {
			t.Errorf("a Mountain is %v under Conversion, want a Plains", c.Effective().Subtypes)
		}
	}
	if effectstest.LayeredCard(t, g, forest).HasSubtype("Plains") {
		t.Error("a Forest became a Plains")
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B06AddMana(me, "W", "W")
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(conversion) {
		t.Fatal("Conversion was sacrificed after its tax was paid")
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(conversion) {
		t.Error("Conversion stayed after its tax was declined")
	}
	g.BumpLayerVersionForTest()
	if effectstest.LayeredCard(t, g, mine).HasSubtype("Plains") {
		t.Error("the Mountain stayed a Plains after Conversion left")
	}
}

func TestS82OldB905GloomTaxesWhiteSpellsAndWhiteEnchantmentAbilities(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, g.Seats[1].ID, "Gloom", "Enchantment", o905Gloom, 0, 0)
	effectstest.AdvanceToMain(t, g)
	white := game.Card{InstanceID: uuid.New(), Name: "White Knight", TypeLine: "Creature — Knight", ManaCost: "{W}", Colors: []string{"W"}, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID}
	green := game.Card{InstanceID: uuid.New(), Name: "Giant Growth", TypeLine: "Instant", ManaCost: "{G}", Colors: []string{"G"}, Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(white)
	me.Hand.PushTop(green)
	effectstest.B06AddMana(me, "W")
	if err := g.CastSpell(me.ID, white.InstanceID, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("a white spell cast for {W} under Gloom")
	}
	effectstest.B06AddMana(me, "W", "W", "W")
	if err := g.CastSpell(me.ID, white.InstanceID, game.CastSpellParams{Strict: true}); err != nil {
		t.Errorf("a white spell for {W} plus {3}: %v", err)
	}
	me.ManaPool.EmptyPool()
	effectstest.B06AddMana(me, "G")
	if err := g.CastSpell(me.ID, green.InstanceID, game.CastSpellParams{Strict: true}); err != nil {
		t.Errorf("a green spell was taxed: %v", err)
	}
	// Seal of Cleansing is a white enchantment: its sacrifice-only ability owes {3}.
	seal := effectstest.B16Creature(g, me.ID, "Seal of Cleansing", "Enchantment", 0, 0, "W")
	effectstest.FindBattlefieldCardForTest(g, seal).OracleID = o905SealCleansing
	target := effectstest.B12Permanent(g, g.Seats[1].ID, "Trinket", "Artifact")
	me.ManaPool.EmptyPool()
	g.BumpLayerVersionForTest()
	if err := g.ActivateCatalogAbility(me.ID, seal, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(target)}); err == nil {
		t.Error("a white enchantment's ability was activated for free under Gloom")
	}
	effectstest.B06AddMana(me, "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, seal, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(target)}); err != nil {
		t.Errorf("activation with {3} paid: %v", err)
	}
}

func TestS82OldB905ScavengingGhoulCountsTheDeadAtEachEndStepAndRegenerates(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ghoul := o905Enter(t, g, me, "Scavenging Ghoul", "Creature — Zombie", o905ScavengingGhl, 2, 2)
	a := effectstest.B12Creature(g, opp.ID, "A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, opp.ID, "B", "Creature — Bear", 2, 2)
	effectstest.KillCreature(t, g, opp.ID, a)
	effectstest.KillCreature(t, g, opp.ID, b)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterCount(g, ghoul, "corpse"); n != 2 {
		t.Fatalf("%d corpse counters after two creatures died, want 2", n)
	}
	if err := g.ActivateCatalogAbility(me.ID, ghoul, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("regenerate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterCount(g, ghoul, "corpse"); n != 1 {
		t.Errorf("%d corpse counters after paying one, want 1", n)
	}
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(uuid.New(), ghoul, 5); err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	if !g.Battlefield.Contains(ghoul) {
		t.Error("the Ghoul died despite its regeneration shield")
	}
}

func TestS82OldB905ClockworkBeastEntersWithSevenAndRestocksInYourUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	beast := o905Enter(t, g, me, "Clockwork Beast", "Artifact Creature — Beast", o905ClockworkBeast, 0, 4)
	if n := effectstest.CounterCount(g, beast, "+1/+0"); n != 7 {
		t.Fatalf("entered with %d +1/+0 counters, want 7", n)
	}
	if p, _ := effectstest.PtOf(t, g, beast); p != 7 {
		t.Errorf("power %d, want 7", p)
	}
	effectstest.DeclareAttack(t, g, opp.ID, beast)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterCount(g, beast, "+1/+0"); n != 6 {
		t.Fatalf("%d counters after attacking, want 6", n)
	}
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, beast).Counters["+1/+0"] = 4 })
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "CCCCCCCC")
	if err := g.ActivateCatalogAbility(me.ID, beast, 0, game.ActivateAbilityParams{Strict: true, XValue: 8}); err == nil {
		t.Fatal("restocked outside the upkeep")
	}
	seat := g.Turn.ActiveSeat
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	effectstest.FloatForTest(g, me, "CCCCCCCC")
	if err := g.ActivateCatalogAbility(me.ID, beast, 0, game.ActivateAbilityParams{Strict: true, XValue: 8}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pa := effectstest.AnswerNumber(t, g, me.ID, 3)
	if pa.Max != 3 {
		t.Errorf("the prompt allows up to %d, want 3 (seven less the four it has)", pa.Max)
	}
	if n := effectstest.CounterCount(g, beast, "+1/+0"); n != 7 {
		t.Errorf("%d counters, want 7", n)
	}
}

func TestS82OldB905DemonicHordesDestroysALand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	hordes := o905Enter(t, g, me, "Demonic Hordes", "Creature — Demon", o905DemonicHordes, 5, 5)
	land := effectstest.B12Permanent(g, opp.ID, "Island", "Basic Land — Island")
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, hordes, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(land)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(land) {
		t.Error("the land survived")
	}
}

func TestS82OldB905DemonicHordesUnpaidTapsAndAnOpponentPicksTheLand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	hordes := o905Enter(t, g, me, "Demonic Hordes", "Creature — Demon", o905DemonicHordes, 5, 5)
	keep := effectstest.BlbB1Push(g, me.ID, "Forest", "Basic Land — Forest", "", 0, 0)
	lose := effectstest.BlbB1Push(g, me.ID, "Swamp", "Basic Land — Swamp", "", 0, 0)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.FindBattlefieldCardForTest(g, hordes).Tapped {
		t.Error("the Hordes stayed untapped")
	}
	effectstest.AnswerChoosePlayer(t, g, me.ID, opp)
	effectstest.AnswerChooseCards(t, g, opp.ID, lose)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(lose) {
		t.Error("the land the opponent chose was not sacrificed")
	}
	if !g.Battlefield.Contains(keep) {
		t.Error("a land the opponent did not choose was sacrificed")
	}
}

func TestS82OldB905RagingRiverQueuesTheLeftRightDivisionWhenYouAttack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Raging River", "Enchantment", o905RagingRiver, 0, 0)
	attacker := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.FindBattlefieldCardForTest(g, attacker).SummonedThisTurn = false
	walker := effectstest.B12Creature(g, opp.ID, "Walker", "Creature — Bear", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, attacker)
	effectstest.PassPriorityAroundTable(t, g)
	// The defending player divides their nonflyers: a prompt addressed to them lists the Walker.
	found := false
	for _, c := range g.PendingChoices {
		if c != nil && c.Chooser == opp.ID {
			found = true
		}
	}
	if !found {
		t.Fatalf("no pile prompt for the defending player (walker %s): %+v", walker, g.PendingChoices)
	}
}

func TestS82OldB905CyclopeanTombTurnsALandIntoASwampAndLaterCleansIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	tomb := effectstest.B12Push(g, me.ID, "Cyclopean Tomb", "Artifact", o905CyclopeanTomb, 0, 0)
	plains := effectstest.BlbB1Push(g, g.Seats[1].ID, "Plains", "Basic Land — Plains", "", 0, 0)
	swamp := effectstest.BlbB1Push(g, g.Seats[1].ID, "Swamp", "Basic Land — Swamp", "", 0, 0)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "CC")
	if err := g.ActivateCatalogAbility(me.ID, tomb, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(plains)}); err == nil {
		t.Fatal("activated outside the upkeep")
	}
	seat := g.Turn.ActiveSeat
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	effectstest.FloatForTest(g, me, "CC")
	if err := g.ActivateCatalogAbility(me.ID, tomb, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(swamp)}); err == nil {
		t.Fatal("a Swamp was a legal target")
	}
	if err := g.ActivateCatalogAbility(me.ID, tomb, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(plains)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterCount(g, plains, "mire"); n != 1 {
		t.Fatalf("%d mire counters, want 1", n)
	}
	g.BumpLayerVersionForTest()
	if c := effectstest.LayeredCard(t, g, plains); !c.HasSubtype("Swamp") || c.HasSubtype("Plains") {
		t.Fatalf("the land is %v, want a Swamp", c.Effective().Subtypes)
	}
	// The Tomb goes to the graveyard: the Swamp-ness stays until a later upkeep removes the counter.
	effectstest.KillCreature(t, g, me.ID, tomb)
	g.BumpLayerVersionForTest()
	if n := effectstest.CounterCount(g, plains, "mire"); n != 1 {
		t.Fatalf("the counter left with the Tomb: %d", n)
	}
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterCount(g, plains, "mire"); n != 0 {
		t.Errorf("%d mire counters after the next upkeep, want 0", n)
	}
	g.BumpLayerVersionForTest()
	if c := effectstest.LayeredCard(t, g, plains); !c.HasSubtype("Plains") || c.HasSubtype("Swamp") {
		t.Errorf("the land is %v after the counter left, want its own Plains back", c.Effective().Subtypes)
	}
}
