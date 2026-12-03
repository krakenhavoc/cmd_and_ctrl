package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f070_cards_test.go — gap7 batch f070 (S82, #6479). Every test plays
// the real catalog entry through the engine.

const (
	oldF070SoulDrainer = "a0d90dcb-5e10-48bf-b147-bab06223c491"
	oldF070SoulMirrodn = "f5a9183c-a553-4a4c-b31d-253114db5d76"
	oldF070Wurm        = "4f7e67ac-4e02-4d0c-aca0-3405bf4b1c04"
	oldF070FilmStudent = "c5fc0e43-fb1a-40f1-b476-ac0caa54f23b"
	oldF070Sword       = "64bd0722-7123-43cf-b22d-0b4a385974e0"
)

func oldF070Cast(t *testing.T, g *game.Game, name, typeLine, cost, oracle string, power, toughness int) uuid.UUID {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{
			InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, OracleID: oracle,
			Power: power, Toughness: toughness, Owner: me.ID, Controller: me.ID,
		})
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	return id
}

func oldF070PT(t *testing.T, g *game.Game, id uuid.UUID) (int, int) {
	t.Helper()
	g.BumpLayerVersionForTest()
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	return effectstest.EffectivePTOf(t, g, id)
}

func TestOldF070EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldF070SoulDrainer: "Soul Drainer", oldF070SoulMirrodn: "Soul of Mirrodin",
		oldF070Wurm: "Stormscale Wurm", oldF070FilmStudent: "Strixhaven Film Student",
		oldF070FilmStudent + "#1": "Cut", oldF070Sword: "Sword of Fire and Ice and War and Peace",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// --- Soul Drainer ----------------------------------------------------------

func oldF070Commander(g *game.Game, owner uuid.UUID, name string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: "Legendary Creature — Bear", Power: 3, Toughness: 3,
		Owner: owner, Controller: owner, IsCommander: true,
	})
}

func TestOldF070SoulDrainerDestroysAnOpposingCommanderAndForgetsItsDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	theirs := oldF070Commander(g, opp.ID, "Their Commander")
	other := oldF070Commander(g, opp.ID, "Other Commander")
	g.WithWriteLock(func() {
		me.CommanderDamage[theirs] = 14
		me.CommanderDamage[other] = 6
		opp.CommanderDamage[theirs] = 2
	})
	effectstest.AdvanceToMain(t, g)
	oldF070Cast(t, g, "Soul Drainer", "Creature — Giant Wizard", "{5}{B}", oldF070SoulDrainer, 4, 5)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerTriggerTargets(t, g, me.ID, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(theirs) {
		t.Error("the targeted commander survived")
	}
	if !g.Battlefield.Contains(other) {
		t.Error("the other commander was destroyed")
	}
	g.ReadSnapshot(func() {
		if got := me.CommanderDamage[theirs]; got != 0 {
			t.Errorf("commander damage from the destroyed commander = %d, want 0", got)
		}
		if got := me.CommanderDamage[other]; got != 6 {
			t.Errorf("commander damage from the other commander = %d, want 6", got)
		}
		if got := opp.CommanderDamage[theirs]; got != 2 {
			t.Errorf("damage the commander dealt to someone else = %d, want 2 (only yours is removed)", got)
		}
	})
}

func TestOldF070SoulDrainerCannotTargetYourOwnCommanderOrANonCommander(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := oldF070Commander(g, me.ID, "My Commander")
	plain := effectstest.B12Creature(g, opp.ID, "Plain Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	oldF070Cast(t, g, "Soul Drainer", "Creature — Giant Wizard", "{5}{B}", oldF070SoulDrainer, 4, 5)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(mine) || !g.Battlefield.Contains(plain) {
		t.Error("a permanent that is not an opposing commander was destroyed")
	}
}

// --- Soul of Mirrodin ------------------------------------------------------

func oldF070Library(g *game.Game, p *game.Player) (cheap, dear, notArtifact uuid.UUID) {
	cheap, dear, notArtifact = uuid.New(), uuid.New(), uuid.New()
	g.WithWriteLock(func() {
		p.Library.PushTop(game.Card{InstanceID: cheap, Name: "Cheap Rock", TypeLine: "Artifact", ManaCost: "{5}", Owner: p.ID, Controller: p.ID})
		p.Library.PushTop(game.Card{InstanceID: dear, Name: "Dear Rock", TypeLine: "Artifact", ManaCost: "{6}", Owner: p.ID, Controller: p.ID})
		p.Library.PushTop(game.Card{InstanceID: notArtifact, Name: "Plain Bear", TypeLine: "Creature — Bear", ManaCost: "{1}", Owner: p.ID, Controller: p.ID})
	})
	return
}

func TestOldF070SoulOfMirrodinFetchesAnArtifactOfManaValueFiveOrLessTapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	soul := effectstest.B12Push(g, me.ID, "Soul of Mirrodin", "Artifact Creature — Spirit", oldF070SoulMirrodn, 6, 6)
	cheap, dear, notArtifact := oldF070Library(g, me)
	effectstest.B06AddMana(me, "C", "C", "C", "C", "C")
	effectstest.B16Activate(t, g, me.ID, soul, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search prompt")
	}
	if effectstest.SearchOptionNamed(g, c, "Dear Rock") != uuid.Nil || effectstest.SearchOptionNamed(g, c, "Plain Bear") != uuid.Nil {
		t.Error("the search offered a card that is too expensive or not an artifact")
	}
	effectstest.AnswerSearchByID(t, g, me.ID, cheap)
	effectstest.PassPriorityAroundTable(t, g)
	got, ok := effectstest.BattlefieldCard(g, cheap)
	if !ok {
		t.Fatal("the fetched artifact is not on the battlefield")
	}
	if !got.Tapped {
		t.Error("the fetched artifact entered untapped")
	}
	if g.Battlefield.Contains(dear) || g.Battlefield.Contains(notArtifact) {
		t.Error("a card that did not qualify entered")
	}
}

func TestOldF070SoulOfMirrodinWorksFromTheGraveyardAndExilesItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	soul := uuid.New()
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{InstanceID: soul, Name: "Soul of Mirrodin", TypeLine: "Artifact Creature — Spirit", OracleID: oldF070SoulMirrodn, Power: 6, Toughness: 6, Owner: me.ID, Controller: me.ID})
	})
	cheap, _, _ := oldF070Library(g, me)
	effectstest.B06AddMana(me, "C", "C", "C", "C", "C")
	effectstest.B16Activate(t, g, me.ID, soul, 1, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchByID(t, g, me.ID, cheap)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(cheap) {
		t.Error("the artifact was not put onto the battlefield")
	}
	if z := g.FindCardZoneForEffect(soul); z == nil || z.Kind != game.ZoneExile {
		t.Errorf("Soul of Mirrodin is in %v, want exile", z)
	}
}

// --- Stormscale Wurm -------------------------------------------------------

func TestOldF070StormscaleWurmStormsAndPumpsTheOtherWurms(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	// Two spells cast before it this turn.
	oldF070Cast(t, g, "Filler One", "Instant", "{1}", "", 0, 0)
	oldF070Cast(t, g, "Filler Two", "Instant", "{1}", "", 0, 0)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	wurm := oldF070Cast(t, g, "Stormscale Wurm", "Creature — Wurm", "{4}{G}{G}", oldF070Wurm, 6, 6)
	for i := 0; i < 6; i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	var wurms []uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Controller == me.ID && c.Name == "Stormscale Wurm" {
				wurms = append(wurms, c.InstanceID)
			}
		}
	})
	if len(wurms) != 3 {
		t.Fatalf("Stormscale Wurms on the battlefield = %d, want 3 (the cast one and two copies)", len(wurms))
	}
	tokens := 0
	for _, id := range wurms {
		if c, ok := g.LookupCardForEffect(id); ok && c.IsToken() {
			tokens++
		}
		if p, th := oldF070PT(t, g, id); p != 8 || th != 8 {
			t.Errorf("a Wurm is %d/%d, want 8/8 (6/6 with +1/+1 from each of the two others)", p, th)
		}
	}
	if tokens != 2 {
		t.Errorf("token copies = %d, want 2", tokens)
	}
	if !effectstest.HasEffectiveKeyword(t, g, wurm, "trample") {
		t.Error("Stormscale Wurm has no trample")
	}
}

func TestOldF070StormscaleWurmDoesNotPumpItselfOrAnOpponentsWurms(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	wurm := effectstest.B12Push(g, me.ID, "Stormscale Wurm", "Creature — Wurm", oldF070Wurm, 6, 6)
	theirs := effectstest.B12Push(g, opp.ID, "Their Wurm", "Creature — Wurm", "", 3, 3)
	if p, th := oldF070PT(t, g, wurm); p != 6 || th != 6 {
		t.Errorf("a lone Stormscale Wurm is %d/%d, want 6/6", p, th)
	}
	if p, th := oldF070PT(t, g, theirs); p != 3 || th != 3 {
		t.Errorf("an opponent's Wurm is %d/%d, want 3/3", p, th)
	}
	mine := effectstest.B12Push(g, me.ID, "My Wurm", "Creature — Wurm", "", 2, 2)
	if p, th := oldF070PT(t, g, mine); p != 3 || th != 3 {
		t.Errorf("another Wurm you control is %d/%d, want 3/3", p, th)
	}
}

// --- Strixhaven Film Student // Cut ---------------------------------------

func TestOldF070FilmStudentBecomesPreparedWhenALegendaryCreatureConnects(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	student := effectstest.PushBattlefieldCardWithTimestamp(g, effectstest.FraCard(me.ID, oldF070FilmStudent, nil,
		game.Face{Name: "Strixhaven Film Student", TypeLine: "Creature — Human Advisor", ManaCost: "{4}{R}", Colors: []string{"R"}, Power: 4, Toughness: 3},
		game.Face{Name: "Cut", TypeLine: "Sorcery", ManaCost: "{1}{R}", Colors: []string{"R"}}))
	plain := effectstest.B12Creature(g, me.ID, "Plain Bear", "Creature — Bear", 2, 2)
	legend := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Legend", TypeLine: "Legendary Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID,
	})
	victim := effectstest.B12Creature(g, opp.ID, "Big Bear", "Creature — Bear", 4, 4)
	effectstest.AdvanceToMain(t, g)
	effectstest.DealCombatDamageToPlayer(g, plain, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if g.IsPreparedForEffect(student) {
		t.Fatal("a nonlegendary creature made the Film Student prepared")
	}
	effectstest.DealCombatDamageToPlayer(g, legend, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.IsPreparedForEffect(student) {
		t.Fatal("a legendary creature dealing combat damage did not prepare the Film Student")
	}
	effectstest.AdvanceToMain(t, g)
	cp, ok := effectstest.PrepareCopyOf(g, "Cut")
	if !ok {
		t.Fatal("no Cut copy was made in exile")
	}
	if err := effectstest.FraCastCopy(t, g, me, cp, effectstest.CardRefs(victim)...); err != nil {
		t.Fatalf("casting the prepare spell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(victim) {
		t.Error("Cut left a 4/4 alive")
	}
}

func TestOldF070CutDealsFourDamageToACreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	bear := effectstest.B12Creature(g, opp.ID, "Big Bear", "Creature — Bear", 4, 4)
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Cut", "Sorcery", oldF070FilmStudent+"#1", effectstest.CardRefs(bear))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("a 4/4 survived Cut")
	}
}

// --- Sword of Fire and Ice and War and Peace --------------------------------

func TestOldF070SwordGivesPlusFourAndThreeProtectionsAndRunsBothTriggers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, third := g.Seats[0], g.Seats[1], g.Seats[2]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	sword := effectstest.B12Push(g, me.ID, "Sword of Fire and Ice and War and Peace", effectstest.EquipTypeLine, oldF070Sword, 0, 0)
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "C", "C", "C", "C")
	effectstest.B16Activate(t, g, me.ID, sword, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)})
	if p, th := oldF070PT(t, g, bear); p != 6 || th != 6 {
		t.Errorf("equipped Bear is %d/%d, want 6/6", p, th)
	}
	for _, kw := range []string{"protection from white", "protection from blue", "protection from red"} {
		if !effectstest.HasEffectiveKeyword(t, g, bear, kw) {
			t.Errorf("equipped creature lacks %s", kw)
		}
	}
	for i := 0; i < 3; i++ {
		g.WithWriteLock(func() {
			opp.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Their Card", TypeLine: "Instant", Owner: opp.ID, Controller: opp.ID})
		})
	}
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "My Card", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
	})
	theirHand := opp.Hand.Size()
	myHand := me.Hand.Size() + 1 // the draw comes first
	life, oppLife, thirdLife := effectstest.LifeOf(g, me.ID), effectstest.LifeOf(g, opp.ID), effectstest.LifeOf(g, third.ID)
	effectstest.DealCombatDamageToPlayer(g, bear, opp.ID, 6)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetPlayer(t, g, third.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := thirdLife - effectstest.LifeOf(g, third.ID); got != 2 {
		t.Errorf("the chosen target lost %d, want 2", got)
	}
	if got := oppLife - effectstest.LifeOf(g, opp.ID); got != theirHand {
		t.Errorf("the defending player lost %d, want their hand size %d", got, theirHand)
	}
	if got := effectstest.LifeOf(g, me.ID) - life; got != myHand {
		t.Errorf("I gained %d, want my hand size after the draw, %d", got, myHand)
	}
}
