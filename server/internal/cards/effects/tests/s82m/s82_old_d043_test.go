package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d043_test.go — Onslaught gap batch d043 (#5610, S82): ten E–G
// cards. Each test plays the real catalog entry.

const (
	d043EssenceFracture = "31a49fb9-1081-46c3-a352-0444869afdc9"
	d043FadeFromMemory  = "7c943883-06af-45a4-b5ed-b4564835dbb0"
	d043FallenCleric    = "7330201a-41ff-44bf-a623-2ed062878c58"
	d043FalseCure       = "fc4c969d-408c-46d1-8dba-fabecc2c30ce"
	d043FeedingFrenzy   = "d14fa263-a6ae-4ab4-b391-2f1ff356fa54"
	d043FeverCharm      = "d0b08a7b-8c9c-4440-9331-5a24917423ca"
	d043FleetingAven    = "7215b1d9-eb8b-41bc-a7e2-1930d9cd5365"
	d043FoothillGuide   = "d91c7e21-43af-40f9-b544-f39d1e77dee9"
	d043GangreneGoliath = "103c6037-18ff-44d8-84a1-fd6bdb3040c5"
	d043Gigapede        = "9be31785-2975-424f-aada-25ee2a0bf6d8"
)

func TestD043CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d043EssenceFracture: "Essence Fracture",
		d043FadeFromMemory:  "Fade from Memory",
		d043FallenCleric:    "Fallen Cleric",
		d043FalseCure:       "False Cure",
		d043FeedingFrenzy:   "Feeding Frenzy",
		d043FeverCharm:      "Fever Charm",
		d043FleetingAven:    "Fleeting Aven",
		d043FoothillGuide:   "Foothill Guide",
		d043GangreneGoliath: "Gangrenous Goliath",
		d043Gigapede:        "Gigapede",
	} {
		def, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if def.Name != name || def.Completeness != effects.CompletenessFull {
			t.Errorf("%s: name %q, completeness %v", name, def.Name, def.Completeness)
		}
	}
}

func TestD043MorphCostsAreThePrintedOnes(t *testing.T) {
	for _, tc := range []struct{ name, oracle, faceUp string }{
		{"Fallen Cleric", d043FallenCleric, "{4}{B}"},
		{"Foothill Guide", d043FoothillGuide, "{W}"},
	} {
		ac := game.AlternativeCostByKey(tc.oracle, "morph")
		if ac == nil || ac.FaceDown == nil || ac.ManaCost != effects.MorphCastCost || ac.FaceDown.FaceUpCost != tc.faceUp {
			t.Errorf("%s: morph = %+v, want a {3} face-down cast turning up for %s", tc.name, ac, tc.faceUp)
		}
	}
}

func TestD043EssenceFractureBouncesTwoCreaturesAndCycles(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a := effectstest.B12Creature(g, me.ID, "My Bears", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, opp.ID, "Their Ogre", "Creature — Ogre", 3, 3)
	effectstest.CastCatalogSpell(t, g, "Essence Fracture", "Sorcery", d043EssenceFracture, effectstest.CardTargets(a, b))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(a) || g.Battlefield.Contains(b) {
		t.Error("a target stayed on the battlefield")
	}
	if !me.Hand.Contains(a) || !opp.Hand.Contains(b) {
		t.Error("a creature did not return to its owner's hand")
	}
	effectstest.Ons1Cycle(t, effectstest.NewCatalogGame(t), "Essence Fracture", "Sorcery", d043EssenceFracture, "{C}{C}{U}")
}

func TestD043FadeFromMemoryExilesAGraveyardCardAndCycles(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	dead := uuid.New()
	opp.Graveyard.PushTop(game.Card{InstanceID: dead, Name: "Dead Bear", TypeLine: "Creature — Bear", Owner: opp.ID, Controller: opp.ID})
	effectstest.CastCatalogSpell(t, g, "Fade from Memory", "Instant", d043FadeFromMemory, effectstest.CardTarget(dead))
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Graveyard.Contains(dead) {
		t.Error("the card stayed in the graveyard")
	}
	if z := effectstest.ZoneOf(g, dead); z != "exile" {
		t.Errorf("the card is in %q, want exile", z)
	}
	effectstest.Ons1Cycle(t, effectstest.NewCatalogGame(t), "Fade from Memory", "Instant", d043FadeFromMemory, "{B}")
}

func TestD043ProtectionFromAType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	fallen := effectstest.B12Push(g, me.ID, "Fallen Cleric", "Creature — Zombie Cleric", d043FallenCleric, 4, 2)
	guide := effectstest.B12Push(g, me.ID, "Foothill Guide", "Creature — Human Cleric", d043FoothillGuide, 1, 1)
	cleric := effectstest.B12Creature(g, opp.ID, "Their Cleric", "Creature — Human Cleric", 2, 2)
	goblin := effectstest.B12Creature(g, opp.ID, "Their Goblin", "Creature — Goblin", 2, 2)
	for _, tc := range []struct {
		name string
		from uuid.UUID
		to   uuid.UUID
	}{
		{"a Cleric hits Fallen Cleric", cleric, fallen},
		{"a Goblin hits Fallen Cleric", goblin, fallen},
		{"a Goblin hits Foothill Guide", goblin, guide},
		{"a Cleric hits Foothill Guide", cleric, guide},
	} {
		effectstest.P2Ping(t, g, tc.from, tc.to, 2)
	}
	if got := effectstest.DamageMarkedOn(g, fallen); got != 2 {
		t.Errorf("Fallen Cleric has %d damage, want 2 (only the Goblin's)", got)
	}
	if got := effectstest.DamageMarkedOn(g, guide); got != 2 {
		t.Errorf("Foothill Guide has %d damage, want 2 (only the Cleric's; the Goblin's was prevented)", got)
	}
}

func TestD043FalseCureMakesEveryLifeGainCostTwiceAsMuchUntilEndOfTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.CastCatalogSpell(t, g, "False Cure", "Instant", d043FalseCure, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range []*game.Player{me, opp} {
		life := p.Life
		g.WithWriteLock(func() {
			if err := g.ChangePlayerLifeForEffect(uuid.Nil, p.ID, 3); err != nil {
				t.Fatalf("gain: %v", err)
			}
		})
		effectstest.PassPriorityAroundTable(t, g)
		if p.Life != life+3-6 {
			t.Errorf("life %d -> %d, want a net loss of 3 (gain 3, lose 6)", life, p.Life)
		}
	}
}

func TestD043FeedingFrenzyShrinksByTheZombieCount(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Creature(g, me.ID, "My Zombie", "Creature — Zombie", 2, 2)
	effectstest.B12Creature(g, opp.ID, "Their Zombie", "Creature — Zombie Giant", 4, 4)
	effectstest.B12Creature(g, opp.ID, "Their Bears", "Creature — Bear", 2, 2)
	ogre := effectstest.B12Creature(g, opp.ID, "Their Ogre", "Creature — Ogre", 5, 5)
	effectstest.CastCatalogSpell(t, g, "Feeding Frenzy", "Instant", d043FeedingFrenzy, effectstest.CardTarget(ogre))
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.MkmMPPT(t, g, ogre); p != 3 || th != 3 {
		t.Errorf("the Ogre is %d/%d, want 3/3 (two Zombies)", p, th)
	}
}

func TestD043FeverCharmModes(t *testing.T) {
	cast := func(g *game.Game, mode int, target uuid.UUID) {
		me := g.Seats[g.Turn.ActiveSeat]
		id := effectstest.PushCatalogHandCard(me, "Fever Charm", "Instant", d043FeverCharm)
		effectstest.AdvanceToMain(t, g)
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{Modes: []int{mode}, Targets: effectstest.CardTarget(target)}); err != nil {
			t.Fatalf("cast mode %d: %v", mode, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	t.Run("haste", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		bear := effectstest.B12Creature(g, g.Seats[0].ID, "My Bears", "Creature — Bear", 2, 2)
		cast(g, 0, bear)
		if !effectstest.EffectiveAbilitiesContain(t, g, bear, "haste") {
			t.Error("no haste")
		}
	})
	t.Run("pump", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		bear := effectstest.B12Creature(g, g.Seats[0].ID, "My Bears", "Creature — Bear", 2, 2)
		cast(g, 1, bear)
		if p, th := effectstest.MkmMPPT(t, g, bear); p != 4 || th != 2 {
			t.Errorf("the Bear is %d/%d, want 4/2", p, th)
		}
	})
	t.Run("damage a Wizard", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		wiz := effectstest.B12Creature(g, g.Seats[1].ID, "Their Wizard", "Creature — Human Wizard", 1, 9)
		cast(g, 2, wiz)
		effectstest.P1g2WantDamage(t, g, wiz, 3, "the Wizard")
	})
	t.Run("damage mode refuses a non-Wizard", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		bear := effectstest.B12Creature(g, g.Seats[1].ID, "Their Bears", "Creature — Bear", 2, 2)
		id := effectstest.PushCatalogHandCard(me, "Fever Charm", "Instant", d043FeverCharm)
		effectstest.AdvanceToMain(t, g)
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{Modes: []int{2}, Targets: effectstest.CardTarget(bear), Strict: true}); err == nil {
			t.Error("the damage mode targeted a Bear")
		}
	})
}

func TestD043FleetingAvenReturnsWhenAnyPlayerCycles(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	aven := effectstest.B12Push(g, opp.ID, "Fleeting Aven", "Creature — Bird Wizard", d043FleetingAven, 2, 2)
	if !effectstest.EffectiveAbilitiesContain(t, g, aven, "flying") {
		t.Error("no flying")
	}
	effectstest.CycleFromHand(t, g, "Essence Fracture", "Sorcery", d043EssenceFracture, "{C}{C}{U}")
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(aven) || !opp.Hand.Contains(aven) {
		t.Errorf("the opponent's Aven is in %q after I cycled a card, want its owner's hand", effectstest.ZoneOf(g, aven))
	}
}

func TestD043GangrenousGoliathReturnsByTappingThreeClerics(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	goliath := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: goliath, Name: "Gangrenous Goliath", TypeLine: "Creature — Zombie Giant", OracleID: d043GangreneGoliath,
		Power: 4, Toughness: 4, Owner: me.ID, Controller: me.ID})
	var clerics []uuid.UUID
	for i := 0; i < 3; i++ {
		clerics = append(clerics, effectstest.B12Creature(g, me.ID, "My Cleric", "Creature — Human Cleric", 1, 1))
	}
	bear := effectstest.B12Creature(g, me.ID, "My Bears", "Creature — Bear", 2, 2)
	for _, id := range append(clerics, bear) {
		g.WithWriteLock(func() {
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == id {
					g.Battlefield.Cards[i].SummonedThisTurn = false
				}
			}
		})
	}
	if err := g.ActivateCatalogAbility(me.ID, goliath, 0, game.ActivateAbilityParams{TapIDs: []uuid.UUID{clerics[0], clerics[1], bear}, Strict: true}); err == nil {
		t.Fatal("a Bear paid for a Cleric tap")
	}
	if err := g.ActivateCatalogAbility(me.ID, goliath, 0, game.ActivateAbilityParams{TapIDs: clerics[:2], Strict: true}); err == nil {
		t.Fatal("two Clerics paid for three")
	}
	if err := g.ActivateCatalogAbility(me.ID, goliath, 0, game.ActivateAbilityParams{TapIDs: clerics, Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(goliath) {
		t.Errorf("the Goliath is in %q, want the hand", effectstest.ZoneOf(g, goliath))
	}
	for _, id := range clerics {
		if !effectstest.TappedOnBattlefield(t, g, id) {
			t.Error("a Cleric was not tapped to pay")
		}
	}
}

func TestD043GigapedeReturnsByDiscardingAtUpkeep(t *testing.T) {
	for _, discard := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		pede := uuid.New()
		me.Graveyard.PushTop(game.Card{InstanceID: pede, Name: "Gigapede", TypeLine: "Creature — Insect", OracleID: d043Gigapede,
			Power: 6, Toughness: 1, Owner: me.ID, Controller: me.ID})
		fodder := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: fodder, Name: "Fodder", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
		effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
		effectstest.PassPriorityAroundTable(t, g)
		if discard {
			effectstest.AnswerDiscard(t, g, me.ID, fodder)
		} else {
			effectstest.AnswerDiscard(t, g, me.ID)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := me.Hand.Contains(pede); got != discard {
			t.Errorf("discard=%v: Gigapede in hand = %v (in %q)", discard, got, effectstest.ZoneOf(g, pede))
		}
		if me.Hand.Contains(fodder) == discard {
			t.Errorf("discard=%v: the discarded card is in hand = %v", discard, me.Hand.Contains(fodder))
		}
	}
}

func TestD043GigapedeHasShroud(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id := effectstest.B12Push(g, g.Seats[0].ID, "Gigapede", "Creature — Insect", d043Gigapede, 6, 1)
	if !effectstest.EffectiveAbilitiesContain(t, g, id, "shroud") {
		t.Error("no shroud")
	}
}
