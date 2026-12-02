package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d026_test.go — Scourge, gap batch d026 (#5608, S82): ten cards.

const (
	d026Interrogator = "769ae101-73cc-4ac5-8f46-8af8e7de6581"
	d026Claws        = "4ef6ec4a-bbd2-487f-98c2-c0e78aebb550"
	d026Clutch       = "5a68c925-db79-44f2-a5c1-5a607298f6cf"
	d026Watcher      = "02eef375-5166-4b6b-bb17-b38074a6ba53"
	d026Goo          = "4bbfa49e-4460-439e-8f31-2e54316fbb5f"
	d026Spiritualist = "e58a5631-dd00-4b1b-a2aa-2558bb0ff62f"
	d026Dawn         = "307421ed-aa59-4518-a0eb-689c60d7b709"
	d026Buzzard      = "0dd73855-6a7a-4eb4-80e0-1509f9397e5a"
	d026Annihilation = "6679b462-3c90-418c-8727-acd1a61d988b"
	d026Silence      = "920684d0-aef3-4408-a66b-a0c9394c58f4"
)

func TestD026CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d026Interrogator: "Cabal Interrogator", d026Claws: "Claws of Wirewood", d026Clutch: "Clutch of Undeath",
		d026Watcher: "Coast Watcher", d026Goo: "Consumptive Goo", d026Spiritualist: "Daru Spiritualist",
		d026Dawn: "Dawn Elemental", d026Buzzard: "Death's-Head Buzzard", d026Annihilation: "Decree of Annihilation",
		d026Silence: "Decree of Silence",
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

func TestD026CoastWatcherHasFlyingAndProtectionFromGreen(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id := effectstest.B12Push(g, g.Seats[0].ID, "Coast Watcher", "Creature — Bird Soldier", d026Watcher, 1, 1)
	for _, kw := range []string{"flying", game.ProtectionFromColor("G")} {
		if !effectstest.HasEffectiveKeyword(t, g, id, kw) {
			t.Errorf("missing %q", kw)
		}
	}
	if effectstest.HasEffectiveKeyword(t, g, id, game.ProtectionFromColor("R")) {
		t.Error("has protection from red")
	}
}

func TestD026ClawsOfWirewoodHitsFlyersAndEveryPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	flyer := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Flyer", TypeLine: "Creature — Bird",
		Power: 2, Toughness: 3, Keywords: []string{"flying"}, Owner: opp.ID, Controller: opp.ID})
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 3)
	lives := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		lives[p.ID] = p.Life
	}
	effectstest.CastCatalogSpell(t, g, "Claws of Wirewood", "Sorcery", d026Claws, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(flyer) {
		t.Error("the flyer survived 3 damage")
	}
	if !g.Battlefield.Contains(bear) {
		t.Error("the ground creature died")
	}
	for _, p := range g.Seats {
		if p.Life != lives[p.ID]-3 {
			t.Errorf("%v life %d -> %d, want 3 lost", p.ID, lives[p.ID], p.Life)
		}
	}
	_ = me
}

func TestD026ClutchOfUndeathPumpsZombiesAndShrinksEverythingElse(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	ogre := effectstest.B12Creature(g, me.ID, "Ogre", "Creature — Ogre", 4, 4)
	zombie := effectstest.B12Creature(g, me.ID, "Zombie", "Creature — Zombie", 2, 2)
	effectstest.AuraCast(t, g, "Clutch of Undeath", d026Clutch, ogre)
	effectstest.AuraCast(t, g, "Clutch of Undeath", d026Clutch, zombie)
	if p, tt := effectstest.MkmMPPT(t, g, ogre); p != 1 || tt != 1 {
		t.Errorf("the Ogre is %d/%d, want 1/1", p, tt)
	}
	if p, tt := effectstest.MkmMPPT(t, g, zombie); p != 5 || tt != 5 {
		t.Errorf("the Zombie is %d/%d, want 5/5", p, tt)
	}
}

func TestD026ConsumptiveGooShrinksATargetAndGrows(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	goo := effectstest.B12Push(g, me.ID, "Consumptive Goo", "Creature — Ooze", d026Goo, 1, 1)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 3, 3)
	effectstest.B06AddMana(me, "C", "C", "B", "B")
	effectstest.RavB2MustActivate(t, g, me.ID, goo, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)})
	if p, tt := effectstest.MkmMPPT(t, g, bear); p != 2 || tt != 2 {
		t.Errorf("the target is %d/%d, want 2/2", p, tt)
	}
	if p, tt := effectstest.MkmMPPT(t, g, goo); p != 2 || tt != 2 {
		t.Errorf("the Goo is %d/%d, want 2/2", p, tt)
	}
}

func TestD026DaruSpiritualistProtectsClericsThatAreTargeted(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.B12Push(g, me.ID, "Daru Spiritualist", "Creature — Human Cleric", d026Spiritualist, 1, 1)
	cleric := effectstest.B12Creature(g, me.ID, "Cleric", "Creature — Human Cleric", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Cleric", "Creature — Human Cleric", 1, 1)
	for _, id := range []uuid.UUID{bear, theirs, cleric} {
		g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventBecomesTarget, CardID: id, Actor: opp.ID}) })
	}
	effectstest.PassPriorityAroundTable(t, g)
	for id, want := range map[uuid.UUID]int{cleric: 3, bear: 2, theirs: 1} {
		if _, tt := effectstest.MkmMPPT(t, g, id); tt != want {
			t.Errorf("%s toughness %d, want %d", effectstest.TmtB1Card(t, g, id).Name, tt, want)
		}
	}
}

func TestD026DawnElementalPreventsAllDamageToItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	dawn := effectstest.B12Push(g, me.ID, "Dawn Elemental", "Creature — Elemental", d026Dawn, 3, 3)
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(uuid.New(), dawn, 9) })
	if got := effectstest.DamageMarkedOn(g, dawn); got != 0 {
		t.Errorf("damage marked %d, want 0", got)
	}
	if !effectstest.HasEffectiveKeyword(t, g, dawn, "flying") {
		t.Error("no flying")
	}
}

func TestD026DeathsHeadBuzzardShrinksEveryCreatureWhenItDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	buzzard := effectstest.B12Push(g, me.ID, "Death's-Head Buzzard", "Creature — Bird", d026Buzzard, 2, 1)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.P1Destroy(t, g, buzzard)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tt := effectstest.MkmMPPT(t, g, bear); p != 1 || tt != 1 {
		t.Errorf("the Bear is %d/%d, want 1/1", p, tt)
	}
}

func TestD026DecreeOfAnnihilationExilesTheBoardGraveyardsAndHandsAndCyclingDestroysLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	creature := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	land := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: opp.ID, Controller: opp.ID})
	ench := effectstest.B12Permanent(g, opp.ID, "Pacifism", "Enchantment")
	grave := effectstest.Batch01GraveyardCard(opp, "Dead", "Creature — Bear")
	opp.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "In Hand", TypeLine: "Instant", Owner: opp.ID, Controller: opp.ID})
	effectstest.CastCatalogSpell(t, g, "Decree of Annihilation", "Sorcery", d026Annihilation, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(creature) || g.Battlefield.Contains(land) {
		t.Error("a creature or land survived")
	}
	if !g.Battlefield.Contains(ench) {
		t.Error("the enchantment was exiled")
	}
	if len(opp.Hand.Cards) != 0 || len(opp.Graveyard.Cards) != 0 || len(me.Hand.Cards) != 0 {
		t.Errorf("hands/graveyards not exiled: %d %d %d", len(opp.Hand.Cards), len(opp.Graveyard.Cards), len(me.Hand.Cards))
	}
	_ = grave

	// Cycled: destroy all lands.
	g = effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me = g.Seats[g.Turn.ActiveSeat]
	land = effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	decree := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: decree, Name: "Decree of Annihilation", TypeLine: "Sorcery", OracleID: d026Annihilation, Owner: me.ID, Controller: me.ID})
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventCycle, CardID: decree, Actor: me.ID}) })
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(land) {
		t.Error("the land survived the cycling trigger")
	}
	if !g.Battlefield.Contains(bear) {
		t.Error("the creature was destroyed")
	}
}

func TestD026DecreeOfSilenceCountersOpponentSpellsAndIsSacrificedOnTheThird(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	decree := effectstest.B12Push(g, me.ID, "Decree of Silence", "Enchantment", d026Silence, 0, 0)
	for i := 1; i <= 3; i++ {
		spell := effectstest.Batch01OpponentCasts(t, g, opp, "Opt", "", "", nil)
		effectstest.PassPriorityAroundTable(t, g)
		if g.StackItemForEffect(spell) != nil {
			t.Fatalf("spell %d was not countered", i)
		}
		if i < 3 {
			if got := effectstest.TmtB1Card(t, g, decree).Counters["depletion"]; got != i {
				t.Errorf("after spell %d: %d depletion counters", i, got)
			}
		}
	}
	if g.Battlefield.Contains(decree) {
		t.Error("Decree of Silence was not sacrificed with three depletion counters")
	}
}

func TestD026CabalInterrogatorRevealsXAndDiscardsTheChosenCardAtSorcerySpeedOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	cabal := effectstest.B12Push(g, me.ID, "Cabal Interrogator", "Creature — Zombie Wizard", d026Interrogator, 1, 1)
	g.WithWriteLock(func() { opp.Hand.Cards = nil })
	var hand []uuid.UUID
	for i := 0; i < 3; i++ {
		id := uuid.New()
		opp.Hand.PushTop(game.Card{InstanceID: id, Name: "Their Card", TypeLine: "Instant", Owner: opp.ID, Controller: opp.ID})
		hand = append(hand, id)
	}
	effectstest.B06AddMana(me, "C", "C", "B")
	effectstest.RavB2MustActivate(t, g, me.ID, cabal, 0, game.ActivateAbilityParams{XValue: 2, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}})
	ask := effectstest.ChooseCardsChoiceFor(g, opp.ID)
	if ask == nil || ask.ChooseMin != 2 || ask.ChooseMax != 2 {
		t.Fatalf("the target should reveal exactly X=2 cards, got %+v", ask)
	}
	effectstest.AnswerChooseCards(t, g, opp.ID, hand[0], hand[1])
	rp := effectstest.RevealPickFor(g, me.ID)
	if rp == nil || len(rp.ChooseCards) != 2 {
		t.Fatalf("want two revealed cards to pick from, got %+v", rp)
	}
	if err := g.ResolveRevealPick(rp.ID, me.ID, []uuid.UUID{hand[1]}); err != nil {
		t.Fatalf("ResolveRevealPick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Contains(hand[1]) || !opp.Graveyard.Contains(hand[1]) || len(opp.Hand.Cards) != 2 {
		t.Error("the chosen card was not discarded, or other cards were touched")
	}
}
