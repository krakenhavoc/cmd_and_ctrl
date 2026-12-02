package testss82m

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d036_test.go — gap batch d036 (S82 OLD, #5609, Legions). Every card is
// the real catalog entry played through the engine.

const (
	d036Escapee   = "28a1e053-eb14-4fbf-afd1-bfb6117a839a"
	d036Director  = "f7ae67c7-9005-4806-8130-5895dcd9879a"
	d036Mangler   = "d5a4edda-fb04-43fa-8e0e-cc9f19b0776b"
	d036Rockshard = "82cfba28-283f-44f6-8478-fd39ea5a1a29"
	d036Plower    = "859502df-127f-4577-88c0-923119d37b9d"
	d036Alarmist  = "a7d20fb0-005b-4bcc-9592-cdbd3fbdd43a"
	d036Sergeant  = "eb0d97a3-6494-4011-9f60-1b12b165a995"
	d036Outrider  = "40e52554-74e9-4d15-9a38-fc945f7d7ab8"
	d036Invoker   = "a6df9679-1e4c-4791-855b-28bc2fa35b49"
	d036Flock     = "54a4bde3-c61f-44ea-bd2f-cdbf6a76eefa"
)

func TestS82OldD036EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d036Escapee: "Primoc Escapee", d036Director: "Riptide Director", d036Mangler: "Riptide Mangler",
		d036Rockshard: "Rockshard Elemental", d036Plower: "Shaleskin Plower", d036Alarmist: "Skirk Alarmist",
		d036Sergeant: "Skirk Drill Sergeant", d036Outrider: "Skirk Outrider", d036Invoker: "Smokespew Invoker",
		d036Flock: "Sootfeather Flock",
	} {
		effectstest.CmdrB21AssertFull(t, oracle, name)
	}
}

func TestS82OldD036PrimocEscapeeCycles(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	before := me.Hand.Size()
	id, _ := effectstest.CycleFromHand(t, g, "Primoc Escapee", "Creature — Bird Beast", d036Escapee, "{C}{C}")
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(id) || me.Hand.Size() != before+1 {
		t.Errorf("cycling: in graveyard %v, hand %d (want %d)", me.Graveyard.Contains(id), me.Hand.Size(), before+1)
	}
	spec, _ := effects.Lookup(d036Escapee)
	if len(spec.PrintedKeywords) != 1 || spec.PrintedKeywords[0] != "flying" {
		t.Errorf("keywords %v", spec.PrintedKeywords)
	}
}

func TestS82OldD036RiptideDirectorDrawsPerWizard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	director := effectstest.PushCatalogPermanent(g, me.ID, "Riptide Director", "Creature — Human Wizard", d036Director, false)
	effectstest.B12Creature(g, me.ID, "Wizard B", "Creature — Human Wizard", 1, 1)
	effectstest.B12Creature(g, g.Seats[1].ID, "Their Wizard", "Creature — Human Wizard", 1, 1)
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.ManaPool.AddMana(effectstest.ManaTokens("U", "U", "C", "C")...) })
	before := me.Hand.Size()
	if err := g.ActivateCatalogAbility(me.ID, director, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - before; got != 2 {
		t.Errorf("drew %d, want 2 (the Director and one other Wizard of mine; theirs and the Bear do not count)", got)
	}
}

func TestS82OldD036RiptideManglerCopiesATargetsPowerForGood(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mangler := effectstest.B12Push(g, me.ID, "Riptide Mangler", "Creature — Beast", d036Mangler, 0, 3)
	ogre := effectstest.B12Creature(g, opp.ID, "Their Ogre", "Creature — Ogre", 4, 4)
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.ManaPool.AddMana(effectstest.ManaTokens("U", "C")...) })
	if err := g.ActivateCatalogAbility(me.ID, mangler, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{effectstest.PbCard(ogre)}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.EffectivePower(t, g, mangler); p != 4 {
		t.Errorf("power %d, want 4", p)
	}
	// "Indefinitely": it survives the end of the turn, and the target dying changes nothing.
	effectstest.KillCreature(t, g, opp.ID, ogre)
	effectstest.AdvanceToNextSeatsTurn(t, g)
	if p := effectstest.EffectivePower(t, g, mangler); p != 4 {
		t.Errorf("power %d on a later turn, want 4", p)
	}
}

func TestS82OldD036KeywordCreatures(t *testing.T) {
	for oracle, kw := range map[string]string{d036Rockshard: "double strike", d036Flock: "flying", d036Alarmist: "haste"} {
		spec, _ := effects.Lookup(oracle)
		found := false
		for _, k := range spec.PrintedKeywords {
			found = found || k == kw
		}
		if !found {
			t.Errorf("%s lacks %s", spec.Name, kw)
		}
	}
	for _, oracle := range []string{d036Rockshard, d036Flock, d036Plower} {
		spec, _ := effects.Lookup(oracle)
		if len(spec.AlternativeCosts) != 1 {
			t.Errorf("%s has %d alternative costs, want its morph", spec.Name, len(spec.AlternativeCosts))
		}
	}
}

func TestS82OldD036ShaleskinPlowerDestroysALandWhenTurnedFaceUp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	land := effectstest.SeedLandOnBattlefield(g, opp.ID, "Forest", "Basic Land — Forest")
	id := effectstest.S36CastFaceDown(t, g, "Shaleskin Plower", "Creature — Beast", d036Plower, "morph", 3, 2)
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.MkmMPTurnFaceUp(t, g, me, id, "R", "C", "C", "C", "C")
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickCard(t, g, me.ID, land)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(land) {
		t.Error("the land was not destroyed")
	}
}

func TestS82OldD036SkirkAlarmistTurnsAFaceDownCreatureUpAndSacrificesItAtTheEnd(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	alarmist := effectstest.PushCatalogPermanent(g, me.ID, "Skirk Alarmist", "Creature — Human Wizard", d036Alarmist, false)
	down := effectstest.S36CastFaceDown(t, g, "Sootfeather Flock", "Creature — Bird", d036Flock, "morph", 3, 2)
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	if err := g.ActivateCatalogAbility(me.ID, alarmist, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{effectstest.PbCard(alarmist)}}); err == nil {
		t.Fatal("a face-up creature was accepted as the target")
	}
	if err := g.ActivateCatalogAbility(me.ID, alarmist, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{effectstest.PbCard(down)}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.FindCardAnywhere(t, g, down); c.FaceDown {
		t.Error("the creature is still face down")
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(down) {
		t.Error("the creature was not sacrificed at the next end step")
	}
}

func TestS82OldD036SkirkDrillSergeantRevealsOnAGoblinDeath(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine string
		wantBattle     bool
	}{{"Top Goblin", "Creature — Goblin", true}, {"Top Bear", "Creature — Bear", false}} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.PushCatalogPermanent(g, me.ID, "Skirk Drill Sergeant", "Creature — Goblin", d036Sergeant, false)
		victim := effectstest.B12Creature(g, opp.ID, "Their Goblin", "Creature — Goblin", 1, 1)
		top := effectstest.SeedLibraryTop(me, tc.name, tc.typeLine, "")
		effectstest.AdvanceToMain(t, g)
		effectstest.FillPoolColored(me, "R", 3)
		effectstest.KillCreature(t, g, opp.ID, victim)
		g.RunStateChecksForTest()
		effectstest.PassPriorityAroundTable(t, g)
		prompt := effectstest.AnswerPayUnless(t, g, me.ID, true)
		if prompt.PayCost != "{2}{R}" {
			t.Errorf("payment = %q, want {2}{R}", prompt.PayCost)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := g.Battlefield.Contains(top); got != tc.wantBattle {
			t.Errorf("%s: on the battlefield %v, want %v", tc.name, got, tc.wantBattle)
		}
		if !tc.wantBattle && !me.Graveyard.Contains(top) {
			t.Errorf("%s did not go to the graveyard", tc.name)
		}
	}
}

func TestS82OldD036SkirkDrillSergeantDecliningRevealsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	sergeant := effectstest.PushCatalogPermanent(g, me.ID, "Skirk Drill Sergeant", "Creature — Goblin", d036Sergeant, false)
	top := effectstest.SeedLibraryTop(me, "Top Goblin", "Creature — Goblin", "")
	effectstest.KillCreature(t, g, me.ID, sergeant)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(top) || me.Graveyard.Contains(top) {
		t.Error("the top card moved though the payment was declined")
	}
}

func TestS82OldD036SkirkOutriderGrowsWhileYouControlABeast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	outrider := effectstest.B12Push(g, me.ID, "Skirk Outrider", "Creature — Goblin", d036Outrider, 2, 2)
	effectstest.B12Creature(g, opp.ID, "Their Beast", "Creature — Beast", 1, 1)
	if p, tt := effectstest.MkmMPPT(t, g, outrider); p != 2 || tt != 2 || effectstest.HasEffectiveKeyword(t, g, outrider, "trample") {
		t.Fatalf("an opponent's Beast changed it: %d/%d", p, tt)
	}
	mine := effectstest.B12Creature(g, me.ID, "My Beast", "Creature — Beast", 1, 1)
	if p, tt := effectstest.MkmMPPT(t, g, outrider); p != 4 || tt != 4 || !effectstest.HasEffectiveKeyword(t, g, outrider, "trample") {
		t.Errorf("with a Beast it is %d/%d trample=%v, want 4/4 trample", p, tt, effectstest.HasEffectiveKeyword(t, g, outrider, "trample"))
	}
	effectstest.KillCreature(t, g, me.ID, mine)
	if p, _ := effectstest.MkmMPPT(t, g, outrider); p != 2 {
		t.Errorf("power %d after the Beast died, want 2", p)
	}
}

func TestS82OldD036SmokespewInvokerShrinksATarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	invoker := effectstest.PushCatalogPermanent(g, me.ID, "Smokespew Invoker", "Creature — Zombie Mutant", d036Invoker, false)
	ogre := effectstest.B12Creature(g, opp.ID, "Their Ogre", "Creature — Ogre", 4, 4)
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.ManaPool.AddMana(effectstest.ManaTokens("B", "C", "C", "C", "C", "C", "C", "C")...) })
	if err := g.ActivateCatalogAbility(me.ID, invoker, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{effectstest.PbCard(ogre)}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tt := effectstest.MkmMPPT(t, g, ogre); p != 1 || tt != 1 {
		t.Errorf("the Ogre is %d/%d, want 1/1", p, tt)
	}
}
