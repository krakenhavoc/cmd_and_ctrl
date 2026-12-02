package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d056_test.go — Morningtide, gap batch d056 (#5592, S82): each test
// plays the real catalog entry through the engine.

const (
	d056AuntiesSnitch     = "d2964a68-36d9-4b05-8f34-540969b410bf"
	d056BattletideAlch    = "4867cc47-de84-4958-b1de-4a0a5050210e"
	d056BoldwyrHeavy      = "6fb45c80-0b6a-4283-a8e6-185b8e4bc756"
	d056BoskBanneret      = "b84dedfd-4020-444f-ac5a-54c65c0d0378"
	d056BramblewoodPar    = "be455184-c57d-4504-8c34-3be42bc3f04b"
	d056BrighthearthBan   = "04120095-74a5-4284-bfba-aeb0b509dc84"
	d056CloakAndDagger    = "73ca14bb-0586-4716-8d4c-738a93950ed5"
	d056CoordinatedBarr   = "690acf56-8af4-4e96-a3a7-c8bbfe524d24"
	d056CountrysideCrush  = "1636c4d2-f699-4af7-8508-dbce2f0b7b52"
	d056LightningBoltCard = "4457ed35-7c10-48c8-9776-456485fdf070"
)

func TestD056EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d056AuntiesSnitch: "Auntie's Snitch", d056BattletideAlch: "Battletide Alchemist", d056BoldwyrHeavy: "Boldwyr Heavyweights",
		d056BoskBanneret: "Bosk Banneret", d056BramblewoodPar: "Bramblewood Paragon", d056BrighthearthBan: "Brighthearth Banneret",
		d056CloakAndDagger: "Cloak and Dagger", d056CoordinatedBarr: "Coordinated Barrage", d056CountrysideCrush: "Countryside Crusher",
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

// d056Enter puts a creature card from its owner's graveyard onto the battlefield
// under their control, as an enters event.
func d056Enter(g *game.Game, owner *game.Player, name, typeLine string) uuid.UUID {
	id := effectstest.PushGraveyardPermanent(owner, name, typeLine, "")
	g.WithWriteLock(func() { _, _ = g.ReturnToBattlefieldForEffect(id, owner.ID, false) })
	return id
}

func TestD056BannaretsDiscountTheirTypesOnce(t *testing.T) {
	for _, tc := range []struct {
		banner, oracle, bannerType string
		cases                      []struct {
			typeLine string
			lands    int
			ok       bool
		}
	}{
		{"Bosk Banneret", d056BoskBanneret, "Creature — Treefolk Shaman", []struct {
			typeLine string
			lands    int
			ok       bool
		}{
			{"Creature — Treefolk", 2, true}, {"Creature — Human Shaman", 2, true},
			{"Creature — Treefolk Shaman", 2, false}, // {1} less once, not twice
			{"Creature — Treefolk Shaman", 3, true}, {"Creature — Human Warrior", 2, false},
		}},
		{"Brighthearth Banneret", d056BrighthearthBan, "Creature — Elemental Warrior", []struct {
			typeLine string
			lands    int
			ok       bool
		}{
			{"Creature — Elemental", 2, true}, {"Creature — Human Warrior", 2, true},
			{"Creature — Elemental Warrior", 2, false}, {"Creature — Elemental Warrior", 3, true},
			{"Creature — Human Shaman", 2, false},
		}},
	} {
		for _, c := range tc.cases {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			effectstest.B27Push(g, me.ID, tc.banner, tc.bannerType, tc.oracle, "{1}{G}", 1, 1)
			cost := "{2}{R}"
			if c.lands == 3 {
				cost = "{3}{R}"
			}
			if c.lands == 2 && !c.ok {
				cost = "{3}{R}"
			}
			_, err := effectstest.TrekB37CastFromHand(t, g, game.Card{Name: "Spell", TypeLine: c.typeLine, ManaCost: cost, Power: 1, Toughness: 1}, c.lands)
			if (err == nil) != c.ok {
				t.Errorf("%s: %s %s with %d Mountains: cast error %v, want ok=%v", tc.banner, c.typeLine, cost, c.lands, err, c.ok)
			}
		}
	}
}

func TestD056BrighthearthBanneretReinforcesFromHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	card := effectstest.PushCatalogHandCard(me, "Brighthearth Banneret", "Creature — Elemental Warrior", d056BrighthearthBan)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.FloatForTest(g, me, "CRR")
	if err := g.ActivateCatalogAbility(me.ID, card, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(bear)}); err != nil {
		t.Fatalf("reinforce: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, bear, game.CounterPlusOne); n != 1 {
		t.Errorf("%d +1/+1 counters, want 1", n)
	}
	if me.Hand.Contains(card) || !me.Graveyard.Contains(card) {
		t.Error("the Banneret was not discarded")
	}
}

func TestD056AuntiesSnitchCantBlockAndProwls(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	snitch := effectstest.B12Push(g, me.ID, "Auntie's Snitch", "Creature — Goblin Rogue", d056AuntiesSnitch, 3, 1)
	if !effectstest.MidB03CantBlock(t, g, snitch) {
		t.Error("Auntie's Snitch can block")
	}
	ac := game.AlternativeCostByKey(d056AuntiesSnitch, "prowl")
	if ac == nil || ac.ManaCost != "{1}{B}" {
		t.Fatalf("prowl = %+v, want {1}{B}", ac)
	}
	// Not prowled without combat damage from a Goblin or Rogue this turn.
	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[g2.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g2)
	id := effectstest.B13HandCard(me2, "Auntie's Snitch", "Creature — Goblin Rogue", d056AuntiesSnitch)
	effectstest.FloatForTest(g2, me2, "BC")
	if err := g2.CastSpell(me2.ID, id, game.CastSpellParams{Strict: true, AlternativeCost: "prowl"}); err == nil {
		t.Error("prowl was accepted with no combat damage dealt")
	}
	// Prowled after a Goblin connects.
	g3 := effectstest.NewCatalogGame(t)
	me3, opp3 := g3.Seats[g3.Turn.ActiveSeat], g3.Seats[(g3.Turn.ActiveSeat+1)%len(g3.Seats)]
	goblin := effectstest.B12Creature(g3, me3.ID, "Goblin", "Creature — Goblin", 2, 2)
	effectstest.AttackWith(t, g3, opp3.ID, goblin)
	effectstest.PassPriorityAroundTable(t, g3)
	effectstest.AdvanceTo(t, g3, game.StepPostcombatMain)
	id3 := effectstest.B13HandCard(me3, "Auntie's Snitch", "Creature — Goblin Rogue", d056AuntiesSnitch)
	effectstest.FloatForTest(g3, me3, "BC")
	if err := g3.CastSpell(me3.ID, id3, game.CastSpellParams{Strict: true, AlternativeCost: "prowl"}); err != nil {
		t.Fatalf("prowl was refused after a Goblin connected: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g3)
	if !g3.Battlefield.Contains(id3) {
		t.Error("the prowled Snitch did not resolve")
	}
}

func TestD056AuntiesSnitchReturnsFromTheGraveyardWhenAGoblinOrRogueConnects(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine string
		returns        bool
	}{
		{"goblin", "Creature — Goblin", true}, {"rogue", "Creature — Human Rogue", true}, {"bear", "Creature — Bear", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			snitch := uuid.New()
			me.Graveyard.PushTop(game.Card{InstanceID: snitch, Name: "Auntie's Snitch", TypeLine: "Creature — Goblin Rogue",
				OracleID: d056AuntiesSnitch, Power: 3, Toughness: 1, Owner: me.ID, Controller: me.ID})
			dealer := effectstest.B12Creature(g, me.ID, "Dealer", tc.typeLine, 2, 2)
			effectstest.AttackWith(t, g, opp.ID, dealer)
			if tc.returns {
				effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if got := me.Hand.Contains(snitch); got != tc.returns {
				t.Errorf("Snitch in hand = %v, want %v", got, tc.returns)
			}
		})
	}
}

func TestD056BoldwydHeavyweightsLetsEachOpponentFetchACreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	want := map[uuid.UUID]uuid.UUID{}
	for _, p := range g.Seats {
		if p.ID == me.ID {
			continue
		}
		want[p.ID] = effectstest.PushLibraryCardForTest(p, game.Card{Name: "Library Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: p.ID, Controller: p.ID})
		effectstest.PushLibraryCardForTest(p, game.Card{Name: "Library Island", TypeLine: "Basic Land — Island", Owner: p.ID, Controller: p.ID})
	}
	mine := effectstest.PushLibraryCardForTest(me, game.Card{Name: "My Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	effectstest.CastHoldCreature(t, g, "Boldwyr Heavyweights", "Creature — Giant Warrior", d056BoldwyrHeavy, 8, 8)
	effectstest.PassPriorityAroundTable(t, g)
	declined := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	for _, p := range g.Seats {
		if p.ID == me.ID {
			continue
		}
		c := effectstest.SearchChoiceFor(g, p.ID)
		if c == nil {
			t.Fatalf("opponent %s has no search prompt", p.ID)
		}
		if effectstest.SearchOptionNamed(g, c, "Library Island") != uuid.Nil {
			t.Error("a land was offered")
		}
		if p.ID == declined.ID {
			effectstest.AnswerSearchFailToFind(t, g, p.ID)
			continue
		}
		effectstest.AnswerSearchByID(t, g, p.ID, want[p.ID])
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		if p.ID == me.ID {
			continue
		}
		on := g.Battlefield.Contains(want[p.ID])
		if p.ID == declined.ID && on || p.ID != declined.ID && !on {
			t.Errorf("seat %s: Library Bear on the battlefield = %v", p.ID, on)
		}
	}
	if g.Battlefield.Contains(mine) {
		t.Error("the caster searched")
	}
}

func TestD056BramblewoodParagonCountersOtherWarriorsAndGrantsTrample(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	paragon := effectstest.B12Push(g, me.ID, "Bramblewood Paragon", "Creature — Elf Warrior", d056BramblewoodPar, 2, 2)
	if effectstest.HasKeywordOnBattlefield(t, g, paragon, "trample") {
		t.Error("the Paragon has trample with no counter on it")
	}
	warrior := d056Enter(g, me, "My Warrior", "Creature — Human Warrior")
	bear := d056Enter(g, me, "My Bear", "Creature — Bear")
	theirs := d056Enter(g, opp, "Their Warrior", "Creature — Human Warrior")
	if n := effectstest.CountersOn(g, warrior, game.CounterPlusOne); n != 1 {
		t.Errorf("my Warrior has %d counters, want 1", n)
	}
	if n := effectstest.CountersOn(g, bear, game.CounterPlusOne); n != 0 {
		t.Errorf("a Bear has %d counters, want 0", n)
	}
	if n := effectstest.CountersOn(g, theirs, game.CounterPlusOne); n != 0 {
		t.Errorf("an opponent's Warrior has %d counters, want 0", n)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, warrior, "trample") {
		t.Error("the countered Warrior has no trample")
	}
	if effectstest.HasKeywordOnBattlefield(t, g, bear, "trample") || effectstest.HasKeywordOnBattlefield(t, g, theirs, "trample") {
		t.Error("a creature without a counter has trample")
	}
	g.WithWriteLock(func() {
		_ = (effects.AddCounter{Target: paragon, Kind: game.CounterPlusOne, N: 1}).Apply(effects.KeyedContext(g, me.ID, paragon))
	})
	if !effectstest.HasKeywordOnBattlefield(t, g, paragon, "trample") {
		t.Error("the Paragon with its own counter has no trample")
	}
}

func TestD056CloakAndDaggerAttachesToAnEnteringRogue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	cloak := effectstest.PushCatalogPermanent(g, me.ID, "Cloak and Dagger", "Kindred Artifact — Rogue Equipment", d056CloakAndDagger, false)
	// A non-Rogue entering asks nothing.
	d056Enter(g, me, "Bear", "Creature — Bear")
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.PendingChoices) != 0 {
		t.Fatal("a Bear entering offered to attach")
	}
	rogue := d056Enter(g, me, "Rogue", "Creature — Human Rogue")
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.FindBattlefieldCardByID(g, cloak)
	if c == nil || !c.IsAttachedTo(rogue) {
		t.Fatal("the Equipment did not attach to the Rogue")
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, rogue, "shroud") {
		t.Error("the equipped Rogue has no shroud")
	}
	if p, _ := effectstest.PtOf(t, g, rogue); p != 4 {
		t.Errorf("the equipped Rogue has power %d, want 4", p)
	}
	// An opponent's Rogue may be attached to as well, and declining leaves it.
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	theirs := d056Enter(g, opp, "Their Rogue", "Creature — Human Rogue")
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	c = effectstest.FindBattlefieldCardByID(g, cloak)
	if c.IsAttachedTo(theirs) || !c.IsAttachedTo(rogue) {
		t.Error("declining moved the Equipment")
	}
}

func TestD056CoordinatedBarrageCountsPermanentsOfTheChosenType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.B12Creature(g, me.ID, "Elf A", "Creature — Elf", 1, 1)
	effectstest.B12Creature(g, me.ID, "Elf B", "Creature — Elf Warrior", 1, 1)
	effectstest.B12Permanent(g, me.ID, "Elf Banner", "Artifact — Elf") // a permanent of the type, not a creature
	effectstest.B12Creature(g, opp.ID, "Their Elf", "Creature — Elf", 1, 1)
	idle := effectstest.B12Creature(g, opp.ID, "Idle", "Creature — Bear", 2, 2)
	victim := effectstest.B12Creature(g, opp.ID, "Attacker", "Creature — Bear", 3, 3)
	d056Attacking(g, victim, me.ID)
	if err := effectstest.CastCatalogSpellErr(t, g, "Coordinated Barrage", "Instant", d056CoordinatedBarr, effectstest.CardTarget(idle)); err == nil {
		t.Fatal("Coordinated Barrage targeted a creature that is not attacking or blocking")
	}
	effectstest.CastCatalogSpell(t, g, "Coordinated Barrage", "Instant", d056CoordinatedBarr, effectstest.CardTarget(victim))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerCreatureType(t, g, me.ID, "Elf")
	effectstest.PassPriorityAroundTable(t, g)
	// Three Elf permanents of mine (two creatures and the artifact): 3 damage.
	if g.Battlefield.Contains(victim) {
		t.Error("the 3/3 attacker survived 3 damage")
	}
	if !g.Battlefield.Contains(idle) {
		t.Error("the untargeted creature was hit")
	}
}

func TestD056CountrysideCrusherBinsLandsAndGrowsFromThem(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	crusher := effectstest.B12Push(g, me.ID, "Countryside Crusher", "Creature — Giant Warrior", d056CountrysideCrush, 3, 3)
	for i := 0; i < 6; i++ {
		effectstest.P8LibraryTop(g, me, game.Card{Name: "Filler", TypeLine: "Creature — Bear"})
	}
	spell := effectstest.P8LibraryTop(g, me, game.Card{Name: "Top Spell", TypeLine: "Creature — Bear"})
	land2 := effectstest.P8LibraryTop(g, me, game.Card{Name: "Forest B", TypeLine: "Basic Land — Forest"})
	land1 := effectstest.P8LibraryTop(g, me, game.Card{Name: "Forest A", TypeLine: "Basic Land — Forest"})
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{land1, land2} {
		if !me.Graveyard.Contains(id) {
			t.Errorf("a land on top of the library was not put into the graveyard")
		}
	}
	if me.Graveyard.Contains(spell) {
		t.Error("the nonland card was put into the graveyard")
	}
	if n := effectstest.CountersOn(g, crusher, game.CounterPlusOne); n != 2 {
		t.Errorf("%d +1/+1 counters after binning two lands, want 2", n)
	}
}

func TestD056CountrysideCrusherGrowsFromAnyLandCardReachingYourGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	crusher := effectstest.B12Push(g, me.ID, "Countryside Crusher", "Creature — Giant Warrior", d056CountrysideCrush, 3, 3)
	count := func() int { return effectstest.CountersOn(g, crusher, game.CounterPlusOne) }
	// A land destroyed on the battlefield.
	land := effectstest.SeedLand(g, me.ID, "Forest", "Basic Land — Forest", "")
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(land) })
	effectstest.PassPriorityAroundTable(t, g)
	if count() != 1 {
		t.Errorf("after my land died: %d counters, want 1", count())
	}
	// An opponent's land does not count.
	theirs := effectstest.SeedLand(g, opp.ID, "Forest", "Basic Land — Forest", "")
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(theirs) })
	effectstest.PassPriorityAroundTable(t, g)
	if count() != 1 {
		t.Errorf("after an opponent's land died: %d counters, want 1", count())
	}
	// A land card discarded from hand.
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	effectstest.HandCardForTest(me, "Forest", "Basic Land — Forest", "")
	g.WithWriteLock(func() {
		if err := g.DiscardRandomForEffect(me.ID, 1); err != nil {
			t.Fatalf("discard: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if count() != 2 {
		t.Errorf("after discarding a land: %d counters, want 2", count())
	}
	// A land card milled from the library counts once, not once per event kind.
	effectstest.P8LibraryTop(g, me, game.Card{Name: "Milled Forest", TypeLine: "Basic Land — Forest"})
	g.WithWriteLock(func() { _ = g.MillNForEffect(me.ID, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if count() != 3 {
		t.Errorf("after milling a land: %d counters, want 3", count())
	}
}

func TestD056BattletideAlchemistPreventsXByChoice(t *testing.T) {
	for _, apply := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		effectstest.B12Push(g, me.ID, "Battletide Alchemist", "Creature — Kithkin Cleric", d056BattletideAlch, 3, 4)
		effectstest.B12Creature(g, me.ID, "Other Cleric", "Creature — Human Cleric", 1, 1)
		life := opp.Life
		effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", d056LightningBoltCard, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
		effectstest.PassPriorityAroundTable(t, g)
		c := effectstest.PendingOfKind(g, game.PendingChoiceOptionalReplacement)
		if c == nil {
			t.Fatal("the Alchemist's controller was not asked")
		}
		if c.Chooser != me.ID {
			t.Fatalf("asked %s, want the Alchemist's controller", c.Chooser)
		}
		if err := g.ResolveOptionalReplacement(c.ID, me.ID, apply); err != nil {
			t.Fatalf("answer: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		want := life - 3
		if apply {
			want = life - 1 // 3 damage, X = 2 Clerics
		}
		if opp.Life != want {
			t.Errorf("apply=%v: life %d → %d, want %d", apply, life, opp.Life, want)
		}
	}
}

func TestD056BattletideAlchemistCountsItselfAsACleric(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	alch := effectstest.B12Push(g, me.ID, "Battletide Alchemist", "Creature — Kithkin Cleric", d056BattletideAlch, 3, 4)
	_ = alch
	// The Alchemist is a Cleric itself, so X is 1: damage of 1 is prevented.
	life := opp.Life
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", d056LightningBoltCard, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.PendingOfKind(g, game.PendingChoiceOptionalReplacement)
	if c == nil {
		t.Fatal("not asked")
	}
	if err := g.ResolveOptionalReplacement(c.ID, me.ID, true); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 {
		t.Errorf("life %d → %d, want 2 damage with X = 1", life, opp.Life)
	}
}

func d056Attacking(g *game.Game, id, defender uuid.UUID) {
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].AttackingTarget = defender
			}
		}
	})
}
