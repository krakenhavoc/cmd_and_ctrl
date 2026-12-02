package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d017_test.go — Odyssey, gap batch d017 (#5613). Each test plays the
// real catalog entry.

const (
	d017Minotaur = "22374ec2-61b3-46eb-82ed-93bbb42403c4"
	d017Molten   = "d955a26a-d474-4dff-9eba-69fcfe92d8ae"
	d017Muscle   = "97487ea5-2bbd-4ef6-a870-7e9f2db5e5e0"
	d017Elder    = "001c233f-2959-479b-a82a-64a25ac60830"
	d017Mentor   = "b79378e7-99db-403f-8f63-4d71ebdb3f6c"
	d017Shrine   = "fc32ec2b-5432-41cc-ab4c-d9f986126392"
	d017Speed    = "8894ab96-17e1-41d8-a4fb-28b510807394"
	d017Frontier = "71362163-2ac3-4f8b-86b9-34fe083e2095"
	d017Familiar = "fbfa8b3f-58a7-44ca-8c22-6747b56fdcb9"
)

func TestOldD017EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d017Minotaur: "Minotaur Explorer", d017Molten: "Molten Influence", d017Muscle: "Muscle Burst",
		d017Elder: "Nantuko Elder", d017Mentor: "Nantuko Mentor", d017Shrine: "Nantuko Shrine",
		d017Speed: "Need for Speed", d017Frontier: "New Frontiers", d017Familiar: "Obstinate Familiar",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v; want Full with none", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestOldD017MinotaurExplorerIsKeptOnlyByDiscardingAtRandom(t *testing.T) {
	for _, discard := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		effectstest.HandCardFull(me, "Spare", "Instant", "{U}", "", []string{"U"})
		hand := me.Hand.Size()
		id := effectstest.HandCardFull(me, "Minotaur Explorer", "Creature — Minotaur Scout", "{1}{R}", d017Minotaur, []string{"R"})
		effectstest.B06AddMana(me, "R", "R")
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerPayUnless(t, g, me.ID, discard)
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(id) != discard {
			t.Errorf("discard=%v: on the battlefield = %v", discard, g.Battlefield.Contains(id))
		}
		if discard && me.Hand.Size() != hand-1 {
			t.Errorf("hand %d → %d, want one card discarded", hand, me.Hand.Size())
		}
	}
}

func TestOldD017MoltenInfluenceCountersUnlessItsControllerTakesFour(t *testing.T) {
	for _, take := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.ToMainForCost(t, g)
		victim := effectstest.CastCatalogSpell(t, g, "Their Sorcery", "Sorcery", "", nil)
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
		life := me.Life
		effectstest.CastFromSeat(t, g, opp, "Molten Influence", "Instant", d017Molten, []game.TargetRef{{Kind: game.TargetCard, ID: victim}})
		effectstest.PassUntilTaxed(t, g, me.ID)
		effectstest.AnswerPayUnless(t, g, me.ID, take)
		effectstest.PassPriorityAroundTable(t, g)
		if take && me.Life != life-4 {
			t.Errorf("life %d → %d, want 4 damage", life, me.Life)
		}
		if !take && me.Life != life {
			t.Errorf("life %d → %d, want none lost", life, me.Life)
		}
	}
}

func TestOldD017MuscleBurstCountsCardsNamedMuscleBurstInAllGraveyards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.PushGraveyardCardTyped(me, "Muscle Burst", "Instant")
	effectstest.PushGraveyardCardTyped(opp, "Muscle Burst", "Instant")
	effectstest.PushGraveyardCardTyped(opp, "Other Card", "Instant")
	effectstest.ToMainForCost(t, g)
	effectstest.CastCatalogSpell(t, g, "Muscle Burst", "Instant", d017Muscle, []game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, bear); p != 7 || tough != 7 {
		t.Errorf("the Bear is %d/%d, want 7/7 (3 + two named cards)", p, tough)
	}
}

func TestOldD017NantukoElderTapsForColorlessAndGreen(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	elder := effectstest.B12Push(g, me.ID, "Nantuko Elder", "Creature — Insect Druid", d017Elder, 1, 2)
	if err := g.ActivateManaAbility(me.ID, elder, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap for mana: %v", err)
	}
	var c, gr int
	for _, m := range me.ManaPool {
		switch m.Color {
		case "C":
			c++
		case "G":
			gr++
		}
	}
	if c != 1 || gr != 1 || len(me.ManaPool) != 2 {
		t.Errorf("pool %v, want one {C} and one {G}", me.ManaPool)
	}
}

func TestOldD017NantukoMentorPumpsByThePowerOfItsTarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	mentor := effectstest.B12Push(g, me.ID, "Nantuko Mentor", "Creature — Insect Druid", d017Mentor, 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 3, 3)
	effectstest.B06AddMana(me, "G", "G", "G")
	effectstest.Pr7Activate(t, g, me.ID, mentor, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}})
	if p, tough := effectstest.PtOf(t, g, bear); p != 6 || tough != 6 {
		t.Errorf("the Bear is %d/%d, want 6/6", p, tough)
	}
	if !effectstest.PermanentTapped(g, mentor) {
		t.Error("the Mentor was not tapped to pay")
	}
}

func TestOldD017NeedForSpeedSacrificesALandForHaste(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ench := effectstest.B12Push(g, me.ID, "Need for Speed", "Enchantment", d017Speed, 0, 0)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, ench, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err == nil {
		t.Error("activated with no land to sacrifice")
	}
	land := effectstest.PushLandFor(g, me.ID, "Mountain", "Basic Land — Mountain")
	effectstest.Pr7Activate(t, g, me.ID, ench, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}, SacrificeIDs: []uuid.UUID{land},
	})
	if !effectstest.HasEffectiveKeyword(t, g, bear, "haste") {
		t.Error("the creature did not gain haste")
	}
	if g.Battlefield.Contains(land) {
		t.Error("the land was not sacrificed")
	}
}

func TestOldD017NewFrontiersLetsEachPlayerFetchUpToXBasicLandsTapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	picks := map[uuid.UUID][]uuid.UUID{}
	for _, p := range g.Seats {
		var ids []uuid.UUID
		for i := 0; i < 3; i++ {
			ids = append(ids, effectstest.B07LibraryLand(p, "Forest", "Basic Land — Forest"))
		}
		picks[p.ID] = ids[:2]
	}
	effectstest.ToMainForCost(t, g)
	effectstest.AssistCardCastX(t, g, "New Frontiers", "Sorcery", d017Frontier, "{X}{G}", []string{"G", "G", "G"}, 2, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for i, p := range g.Seats {
		if i == 1 {
			effectstest.AnswerSearchFailToFind(t, g, p.ID)
			continue
		}
		effectstest.AnswerSearchByID(t, g, p.ID, picks[p.ID]...)
	}
	for i, p := range g.Seats {
		for _, id := range picks[p.ID] {
			card, on := effectstest.BattlefieldCard(g, id)
			if i == 1 {
				if on {
					t.Error("seat 1 declined but a basic entered")
				}
				continue
			}
			if !on || !card.Tapped {
				t.Errorf("seat %d: basic should be on the battlefield tapped (on=%v)", i, on)
			}
		}
	}
}

func TestOldD017NantukoShrineMakesSquirrelsForEachCardWithTheSpellsName(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Nantuko Shrine", "Enchantment", d017Shrine, 0, 0)
	effectstest.PushGraveyardCardTyped(me, "Bolt Twin", "Instant")
	effectstest.PushGraveyardCardTyped(g.Seats[1], "Bolt Twin", "Instant")
	effectstest.ToMainForCost(t, g)
	effectstest.CastCatalogSpell(t, g, "Bolt Twin", "Sorcery", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountOnBattlefield(g, "Squirrel", me.ID); n != 2 {
		t.Errorf("%d Squirrels, want 2", n)
	}
	if n := effectstest.CountOnBattlefield(g, "Squirrel", g.Seats[1].ID); n != 0 {
		t.Errorf("the opponent got %d Squirrels, want 0", n)
	}
}

func TestOldD017ObstinateFamiliarMaySkipADraw(t *testing.T) {
	for _, skip := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.B12Push(g, me.ID, "Obstinate Familiar", "Creature — Lizard", d017Familiar, 1, 1)
		for i := 0; i < 3; i++ {
			me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Lib", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
		}
		hand := me.Hand.Size()
		g.WithWriteLock(func() { _ = g.DrawNForEffect(me.ID, 1) })
		if c := effectstest.PendingOfKind(g, game.PendingChoiceOptionalReplacement); c != nil {
			if err := g.ResolveOptionalReplacement(c.ID, c.Chooser, skip); err != nil {
				t.Fatal(err)
			}
		} else {
			t.Fatal("no optional replacement offered")
		}
		want := hand + 1
		if skip {
			want = hand
		}
		if me.Hand.Size() != want {
			t.Errorf("skip=%v: hand %d → %d, want %d", skip, hand, me.Hand.Size(), want)
		}
	}
}
