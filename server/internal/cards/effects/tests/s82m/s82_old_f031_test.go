package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f031_test.go — S82 gap7 batch f031 (#6479). Each test plays the
// real catalog entry.

const (
	f031UprootingOracle   = "497cdd11-989c-49a3-9953-7a982470d459"
	f031GroundbreakerOr   = "1a79cd7b-1d92-417d-949f-3b807772591f"
	f031RecyclerOracle    = "7d0c3826-1a54-458f-9665-d34c6e1ed304"
	f031AssemblerOracle   = "c18d9839-d04e-4ffc-b3d0-02745a3ef6b8"
	f031KariZevOracle     = "ce35dc1a-0142-464e-95b2-05c9dcf0bb5a"
	f031UltimusOracle     = "75f0241c-d838-44c5-8d41-926ea50b7fb9"
	f031MuralistOracle    = "15db62f0-c955-4c04-bc76-47300da198d6"
	f031TrainerOracle     = "28365384-2376-4b79-b49a-723ce40928c1"
	f031PeddlerOracle     = "1015f68c-f6fe-4e19-80c4-2bd489b379be"
	f031KindredOracle     = "dbb75957-0d17-4c35-a979-b1b63f287a55"
	f031ForestOracle      = "b34bb2dc-c1af-4d77-b0b3-a0fb342a5fc6"
	f031HangarbackOracle  = "dde55256-5259-44e7-a267-fca45a7f0d04"
	f031RagavanOracle     = "37108cd4-bbab-4ce3-9ed6-f60e8422e703"
	f031MarwynOracle      = "ee35de1c-aef1-4bd4-85fd-fe77bc927790"
	f031LlanowarOracle    = "68954295-54e3-4303-a6bc-fc4547a4e3a3"
	f031FoundryOracle     = "b43e9772-6ad4-49c7-9557-b18ee1e4587d"
	f031MitoticSlimeOracl = "1162c7ff-c0cb-469a-ad3c-322b0981ae1d"
)

// f031Named lists the cards of a zone named `name`, conjured or not.
func f031Named(z *game.Zone, name string, conjured bool) []game.Card {
	var out []game.Card
	if z == nil {
		return nil
	}
	for _, c := range z.Cards {
		if c.Name == name && (!conjured || c.Conjured) {
			out = append(out, c)
		}
	}
	return out
}

func f031Card(g *game.Game, id uuid.UUID) (c game.Card, ok bool) {
	g.ReadSnapshot(func() {
		if p := effectstest.FindBattlefieldCardForTest(g, id); p != nil {
			c, ok = *p, true
		}
	})
	return
}

func TestF031ArgothianUprootingAnimatesXLandsAndConjuresAForestWhenOneLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	l1 := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Test Land", "Basic Land — Plains", "", false)
	l2 := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Test Land 2", "Basic Land — Plains", "", false)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.CastFromHandForTest(t, g, me, "Argothian Uprooting", "Sorcery", "{X}{G}", f031UprootingOracle, game.CastSpellParams{
		XValue:  2,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: l1}, {Kind: game.TargetCard, ID: l2}},
	})
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{l1, l2} {
		c, ok := f031Card(g, id)
		if !ok {
			t.Fatalf("land %s left the battlefield", id)
		}
		if !c.IsLand() || !c.IsCreature() || !c.HasSubtype("Elemental") {
			t.Errorf("%s: land %v creature %v Elemental %v", c.Name, c.IsLand(), c.IsCreature(), c.HasSubtype("Elemental"))
		}
		if c.Counters[game.CounterPlusOne] != 2 || c.CurrentPower() != 2 || c.CurrentToughness() != 2 {
			t.Errorf("%s: %d counters, %d/%d, want two counters on a 0/0 (2/2)", c.Name, c.Counters[game.CounterPlusOne], c.CurrentPower(), c.CurrentToughness())
		}
		if !effectstest.P1g2HasKeyword(g, id, "reach") || !effectstest.P1g2HasKeyword(g, id, "haste") {
			t.Errorf("%s: reach %v haste %v", c.Name, effectstest.P1g2HasKeyword(g, id, "reach"), effectstest.P1g2HasKeyword(g, id, "haste"))
		}
	}
	// When one leaves the battlefield, a Forest is conjured onto the battlefield tapped.
	g.WithWriteLock(func() { _ = g.SacrificePermanentForEffect(l1) })
	effectstest.PassPriorityAroundTable(t, g)
	forests := 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Conjured && c.Name == "Forest" && c.Controller == me.ID {
				forests++
				if !c.Tapped {
					t.Error("the conjured Forest entered untapped")
				}
			}
		}
	})
	if forests != 1 {
		t.Fatalf("%d conjured Forests on the battlefield, want 1", forests)
	}
}

func TestF031FoundryGroundbreakerSacrificesALandThenConjuresTwoTappedFoundries(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	land := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Test Land", "Basic Land — Plains", "", false)
	effectstest.EnterFromHand(t, g, me.ID, "Foundry Groundbreaker", "Creature — Human Artificer", f031GroundbreakerOr)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOwnPermanents(t, g, me.ID, land)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ZoneOf(g, land) == game.ZoneBattlefield {
		t.Fatal("the land was not sacrificed")
	}
	n := 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Conjured && c.Name == "Mishra's Foundry" {
				n++
				if !c.Tapped {
					t.Error("a Foundry entered untapped")
				}
			}
		}
	})
	if n != 2 {
		t.Fatalf("%d conjured Mishra's Foundries, want 2", n)
	}
}

func TestF031FoundryGroundbreakerStillConjuresWithNoLandToSacrifice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.EnterFromHand(t, g, me.ID, "Foundry Groundbreaker", "Creature — Human Artificer", f031GroundbreakerOr)
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Conjured && c.Name == "Mishra's Foundry" {
				n++
			}
		}
	})
	if n != 2 {
		t.Fatalf("%d conjured Mishra's Foundries with no land to sacrifice, want 2", n)
	}
}

func TestF031GixianRecyclerConjuresACopyWhenItDiesIsDiscardedOrMilledButNotInALoop(t *testing.T) {
	// Dies.
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Gixian Recycler", "Artifact Creature — Phyrexian Horror", f031RecyclerOracle, false)
	g.WithWriteLock(func() { _ = g.SacrificePermanentForEffect(id) })
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f031Named(me.Graveyard, "Gixian Recycler", false)); n != 2 {
		t.Fatalf("after dying: %d Recyclers in the graveyard, want 2 (itself and the conjured one)", n)
	}
	if n := len(f031Named(me.Graveyard, "Gixian Recycler", true)); n != 1 {
		t.Fatalf("%d conjured, want 1", n)
	}
	// Discarded from the hand.
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[0]
	hid := effectstest.HandCardForTest(me, "Gixian Recycler", "Artifact Creature — Phyrexian Horror", f031RecyclerOracle)
	g.WithWriteLock(func() { _ = g.DiscardCardsKeyedForEffect(me.ID, []uuid.UUID{hid}, uuid.Nil, game.KeyedTail{}) })
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f031Named(me.Graveyard, "Gixian Recycler", false)); n != 2 {
		t.Fatalf("after a discard: %d Recyclers in the graveyard, want 2", n)
	}
	// Put into the graveyard from the library (a mill).
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[0]
	me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Gixian Recycler", TypeLine: "Artifact Creature — Phyrexian Horror", OracleID: f031RecyclerOracle, Owner: me.ID, Controller: me.ID})
	g.WithWriteLock(func() { _ = g.MillNForEffect(me.ID, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f031Named(me.Graveyard, "Gixian Recycler", false)); n != 2 {
		t.Fatalf("after a mill: %d Recyclers in the graveyard, want 2", n)
	}
}

func TestF031HangarbackAssemblerConjuresAWalkerWithACounterAndGrowsArtifactsAtMaxSpeed(t *testing.T) {
	g, me := effectstest.SpeedGame(t)
	effectstest.EnterFromHand(t, g, me.ID, "Hangarback Assembler", "Artifact", f031AssemblerOracle)
	effectstest.PassPriorityAroundTable(t, g)
	var walker uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Conjured && c.Name == "Hangarback Walker" {
				walker = c.InstanceID
				if c.Counters[game.CounterPlusOne] != 1 {
					t.Errorf("the Walker has %d +1/+1 counters, want 1", c.Counters[game.CounterPlusOne])
				}
			}
		}
	})
	if walker == uuid.Nil {
		t.Fatal("no conjured Hangarback Walker on the battlefield")
	}
	// Max speed: a counter on each artifact creature at your end step.
	g.SetSpeedForTest(me.ID, game.MaxSpeed)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if c, ok := f031Card(g, walker); !ok || c.Counters[game.CounterPlusOne] != 2 {
		t.Fatalf("the Walker after the end step: %+v, want 2 counters", c.Counters)
	}
}

func TestF031MotivatedMuralistConjuresInspiringStatuary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.EnterFromHand(t, g, me.ID, "Motivated Muralist", "Creature — Dwarf Bard", f031MuralistOracle)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f031Named(me.Hand, "Inspiring Statuary", true)); n != 1 {
		t.Fatalf("%d conjured Inspiring Statuary in hand, want 1", n)
	}
}

func TestF031MitotocUltimusCostsLessAndConjuresTwoSlimesWhenItDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Big Bear", "Creature — Bear", "", 5, 5)
	card := game.Card{Name: "Mitotic Ultimus", TypeLine: "Legendary Creature — Ooze Giant", ManaCost: "{7}{G}{G}", OracleID: f031UltimusOracle, Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(card)
	if got := effectstest.NsPrice(t, g, me, card); got.Generic != 2 {
		t.Fatalf("with a 5-power creature: {%d} generic, want 2", got.Generic)
	}
	id := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Mitotic Ultimus", "Legendary Creature — Ooze Giant", f031UltimusOracle, false)
	g.WithWriteLock(func() { _ = g.SacrificePermanentForEffect(id) })
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Conjured && c.Name == "Mitotic Slime" {
				n++
			}
		}
	})
	if n != 2 {
		t.Fatalf("%d conjured Mitotic Slimes, want 2", n)
	}
}

func TestF031MarwynsKindredConjuresMarwynAndXLlanowarElves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.CastFromHandForTest(t, g, me, "Marwyn's Kindred", "Sorcery", "{X}{2}{G}{G}", f031KindredOracle, game.CastSpellParams{XValue: 3})
	effectstest.PassPriorityAroundTable(t, g)
	marwyn, elves := 0, 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			switch {
			case c.Conjured && c.Name == "Marwyn, the Nurturer":
				marwyn++
			case c.Conjured && c.Name == "Llanowar Elves":
				elves++
			}
		}
	})
	if marwyn != 1 || elves != 3 {
		t.Fatalf("Marwyn %d, Llanowar Elves %d, want 1 and 3", marwyn, elves)
	}
}

func TestF031TrackhandTrainerExhaustConjuresTrainingGroundsOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	trainer := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Trackhand Trainer", "Creature — Merfolk", f031TrainerOracle, false)
	effectstest.PayMana(t, g, me, "{U}")
	if err := g.ActivateCatalogAbility(me.ID, trainer, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("exhaust: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Conjured && c.Name == "Training Grounds" {
				n++
			}
		}
	})
	if n != 1 {
		t.Fatalf("%d conjured Training Grounds, want 1", n)
	}
	effectstest.PayMana(t, g, me, "{U}")
	if err := g.ActivateCatalogAbility(me.ID, trainer, 1, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("exhaust activated twice")
	}
}

func TestF031JuggernautPeddlerExilesAChosenNonlandAndConjuresAJuggernautForThatPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for opp.Hand.Size() > 0 {
		_, _ = opp.Hand.PopTop()
	}
	bear := effectstest.HandCardForTest(opp, "Their Bear", "Creature — Bear", "")
	land := effectstest.HandCardForTest(opp, "Their Plains", "Basic Land — Plains", "")
	id := effectstest.EnterFromHand(t, g, me.ID, "Juggernaut Peddler", "Creature — Human Artificer", f031PeddlerOracle)
	_ = id
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.OpenVariant(t, g)
	for _, cand := range c.DiscardOptions {
		if cand == land {
			t.Fatal("the land was offered: only nonland cards are revealed")
		}
	}
	if err := g.ResolvePendingChoice(c.ID, me.ID, []uuid.UUID{bear}); err != nil {
		t.Fatalf("resolve the pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InExile(g, bear) {
		t.Fatalf("their Bear is in %q, want exile", effectstest.ZoneOf(g, bear))
	}
	if n := len(f031Named(opp.Hand, "Juggernaut", true)); n != 1 {
		t.Fatalf("%d conjured Juggernauts in THEIR hand, want 1", n)
	}
	if n := len(f031Named(me.Hand, "Juggernaut", true)); n != 0 {
		t.Fatalf("%d Juggernauts in my hand, want 0", n)
	}
}

func TestF031KariZevConjuresATappedAttackingRagavanAndReturnsItAtEndOfTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	kari := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Kari Zev, Crew of Two", "Legendary Creature — Human Pirate", f031KariZevOracle, false)
	effectstest.AttackWithTrigger(t, g, kari, opp.ID, uuid.Nil)
	var ragavan uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Conjured && c.Name == "Ragavan, Nimble Pilferer" {
				ragavan = c.InstanceID
				if !c.Tapped || c.AttackingTarget != opp.ID {
					t.Errorf("Ragavan tapped %v attacking %v, want tapped and attacking the opponent", c.Tapped, c.AttackingTarget == opp.ID)
				}
			}
		}
	})
	if ragavan == uuid.Nil {
		t.Fatal("no conjured Ragavan on the battlefield")
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ZoneOf(g, ragavan); got != game.ZoneHand {
		t.Fatalf("Ragavan is in %q at the end step, want its owner's hand", got)
	}
}

func TestF031KariZevConjuresNothingWhileYouControlALegendaryMonkey(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Test Monkey", "Legendary Creature — Monkey", "", false)
	kari := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Kari Zev, Crew of Two", "Legendary Creature — Human Pirate", f031KariZevOracle, false)
	effectstest.AttackWithTrigger(t, g, kari, opp.ID, uuid.Nil)
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Conjured {
				t.Fatalf("conjured %s while a legendary Monkey was in play", c.Name)
			}
		}
	})
}
