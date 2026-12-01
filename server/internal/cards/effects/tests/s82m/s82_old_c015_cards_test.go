package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c015_cards_test.go — S82 gap batch c015 (#5556 Magic 2015, #5557
// Conspiracy, #5559 Born of the Gods, #5560 Commander 2013). Every test plays
// the real catalog entry through the engine.

const (
	c015WallOfMulch  = "afd2141f-1b0f-46b5-b1ac-aa28982d16c0"
	c015Shocker      = "ae5cf0da-bea8-4ba7-9fb3-0fcb076257ae"
	c015Courage      = "359db1e6-bed9-412f-9e7c-f827ff6f2229"
	c015FlameKin     = "40832734-fa83-4c02-9fbf-4614ce2919b7"
	c015Lantern      = "ea871b01-ebaf-4987-a2bf-949cdd367ad1"
	c015Seahawk      = "02b5ea0b-c0a3-4213-9064-e688190fca5e"
	c015SyphonSoul   = "d47e55a6-7a16-4ed9-a94b-f1575588ee9e"
	c015Anger        = "6e3befe3-38c1-42d1-8825-c40eb0c6adec"
	c015FatedReturn  = "0eeab568-9186-4813-87e7-9c1e6a7c76e7"
	c015BloodRites   = "69757aaf-182e-41a0-a5b4-4404e4c81c45"
	c015AuraTypeLine = "Enchantment — Aura"
)

func TestS82OldC015EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		c015WallOfMulch: "Wall of Mulch", c015Shocker: "Barbed Shocker", c015Courage: "Echoing Courage",
		c015FlameKin: "Flaring Flame-Kin", c015Lantern: "Reito Lantern", c015Seahawk: "Screaming Seahawk",
		c015SyphonSoul: "Syphon Soul", c015Anger: "Uncontrollable Anger", c015FatedReturn: "Fated Return",
		c015BloodRites: "Blood Rites",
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

func TestS82OldC015WallOfMulchSacrificesAWallToDraw(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	wall := effectstest.B12Push(g, me.ID, "Wall of Mulch", "Creature — Wall", c015WallOfMulch, 0, 4)
	other := effectstest.B12Creature(g, me.ID, "Other Wall", "Creature — Wall", 0, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if !effectstest.HasKeywordOnBattlefield(t, g, wall, "defender") {
		t.Error("no defender")
	}
	hand := len(me.Hand.Cards)
	effectstest.FillPoolColored(me, "G", 1)
	effectstest.Pr7Activate(t, g, me.ID, wall, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{other}})
	if g.Battlefield.Contains(other) {
		t.Error("the other Wall was not sacrificed")
	}
	if len(me.Hand.Cards) != hand+1 {
		t.Errorf("hand %d → %d, want +1", hand, len(me.Hand.Cards))
	}
	// A non-Wall is not a legal sacrifice.
	effectstest.FillPoolColored(me, "G", 1)
	if err := g.ActivateCatalogAbility(me.ID, wall, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{bear}}); err == nil {
		t.Error("a Bear was accepted as the Wall to sacrifice")
	}
}

func TestS82OldC015BarbedShockerWheelsTheDamagedPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	shocker := effectstest.B12Push(g, me.ID, "Barbed Shocker", "Creature — Insect", c015Shocker, 2, 2)
	for _, kw := range []string{"trample", "haste"} {
		if !effectstest.HasKeywordOnBattlefield(t, g, shocker, kw) {
			t.Errorf("no %s", kw)
		}
	}
	for i := 0; i < 3; i++ {
		opp.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Old Card", TypeLine: "Sorcery", Owner: opp.ID, Controller: opp.ID})
	}
	opp.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Fresh A", TypeLine: "Sorcery", Owner: opp.ID, Controller: opp.ID})
	opp.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Fresh B", TypeLine: "Sorcery", Owner: opp.ID, Controller: opp.ID})
	opp.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Fresh C", TypeLine: "Sorcery", Owner: opp.ID, Controller: opp.ID})
	handBefore := len(opp.Hand.Cards)
	gyBefore := len(opp.Graveyard.Cards)
	effectstest.DeclareAttack(t, g, opp.ID, shocker)
	effectstest.LockInAttacks(t, g)
	for i := 0; i < 8; i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if len(opp.Hand.Cards) != handBefore {
		t.Errorf("hand size %d → %d, want the same after the wheel", handBefore, len(opp.Hand.Cards))
	}
	if len(opp.Graveyard.Cards) < gyBefore+handBefore {
		t.Errorf("graveyard %d → %d, want the whole hand (%d) discarded", gyBefore, len(opp.Graveyard.Cards), handBefore)
	}
	for _, c := range opp.Hand.Cards {
		if c.Name == "Old Card" {
			t.Error("an old card is still in hand")
		}
	}
}

func TestS82OldC015EchoingCourageBoostsEveryCreatureWithTheName(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a := effectstest.B12Creature(g, me.ID, "Twin", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, opp.ID, "Twin", "Creature — Bear", 2, 2)
	other := effectstest.B12Creature(g, me.ID, "Other", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Echoing Courage", "Instant", c015Courage, []game.TargetRef{{Kind: game.TargetCard, ID: a}})
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{a, b} {
		if p, tough := effectstest.PtOf(t, g, id); p != 4 || tough != 4 {
			t.Errorf("a Twin is %d/%d, want 4/4", p, tough)
		}
	}
	if p, tough := effectstest.PtOf(t, g, other); p != 2 || tough != 2 {
		t.Errorf("the other creature is %d/%d, want 2/2", p, tough)
	}
}

func TestS82OldC015FlaringFlameKinGrowsWhileEnchanted(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	kin := effectstest.B12Push(g, me.ID, "Flaring Flame-Kin", "Creature — Elemental Warrior", c015FlameKin, 2, 2)
	if p, tough := effectstest.PtOf(t, g, kin); p != 2 || tough != 2 {
		t.Fatalf("unenchanted it is %d/%d, want 2/2", p, tough)
	}
	if effectstest.HasEffectiveKeyword(t, g, kin, "trample") {
		t.Error("trample while unenchanted")
	}
	if idx, _ := effectstest.GrantedActivatedIndex(t, g, kin); idx >= 0 {
		t.Error("firebreathing while unenchanted")
	}
	aura := effectstest.PushAuraOnLand(t, g, me.ID, "Test Aura", "", kin)
	if p, tough := effectstest.PtOf(t, g, kin); p != 4 || tough != 4 {
		t.Errorf("enchanted it is %d/%d, want 4/4", p, tough)
	}
	if !effectstest.HasEffectiveKeyword(t, g, kin, "trample") {
		t.Error("no trample while enchanted")
	}
	idx, ref := effectstest.GrantedActivatedIndex(t, g, kin)
	if idx < 0 {
		t.Fatal("no firebreathing while enchanted")
	}
	effectstest.FillPoolColored(me, "R", 1)
	if err := g.ActivateCatalogAbility(me.ID, kin, idx, game.ActivateAbilityParams{Ref: ref}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.PtOf(t, g, kin); p != 5 {
		t.Errorf("after firebreathing power is %d, want 5", p)
	}
	effectstest.KillCreature(t, g, me.ID, aura)
	if p, tough := effectstest.PtOf(t, g, kin); p != 3 || tough != 2 {
		// +1/+0 from the firebreathing lasts until end of turn.
		t.Errorf("after the Aura left it is %d/%d, want 3/2", p, tough)
	}
	if effectstest.HasEffectiveKeyword(t, g, kin, "trample") {
		t.Error("trample after the Aura left")
	}
}

func TestS82OldC015ReitoLanternTucksAGraveyardCardOnTheBottom(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	lantern := effectstest.PushCatalogPermanent(g, me.ID, "Reito Lantern", "Artifact", c015Lantern, false)
	dead := effectstest.PushCatalogGraveyardCard(opp, "Their Dead", "Creature — Bear", "", 2, 2)
	effectstest.FillPool(me, 3)
	effectstest.Pr7Activate(t, g, me.ID, lantern, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: dead}}})
	if opp.Graveyard.Contains(dead) {
		t.Fatal("the card is still in the graveyard")
	}
	n := len(opp.Library.Cards)
	if n == 0 || opp.Library.Cards[0].InstanceID != dead && opp.Library.Cards[n-1].InstanceID != dead {
		t.Error("the card is not at an end of its owner's library")
	}
	if effectstest.B12ZoneOf(g, dead) != game.ZoneLibrary {
		t.Errorf("the card is in %v, want its owner's library", effectstest.B12ZoneOf(g, dead))
	}
}

func TestS82OldC015ScreamingSeahawkMaySearchForAnother(t *testing.T) {
	for _, decline := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		other := uuid.New()
		me.Library.PushTop(game.Card{InstanceID: other, Name: "Screaming Seahawk", TypeLine: "Creature — Bird", OracleID: c015Seahawk, Owner: me.ID, Controller: me.ID})
		decoy := uuid.New()
		me.Library.PushTop(game.Card{InstanceID: decoy, Name: "Screaming Seagull", TypeLine: "Creature — Bird", Owner: me.ID, Controller: me.ID})
		id := effectstest.B12PlayFromHand(t, g, "Screaming Seahawk", "Creature — Bird", c015Seahawk, game.CastSpellParams{})
		for i := 0; i < 6 && effectstest.SearchChoiceFor(g, me.ID) == nil; i++ {
			effectstest.PassPriorityAroundTable(t, g)
		}
		search := effectstest.SearchChoiceFor(g, me.ID)
		if search == nil {
			t.Fatalf("no search prompt: %+v", g.PendingChoices)
		}
		if decline {
			if err := g.DeclineSearchLibrary(search.ID, me.ID); err != nil {
				t.Fatalf("decline: %v", err)
			}
		} else {
			if err := g.BeginSearchLibrary(search.ID, me.ID); err != nil {
				t.Fatalf("begin: %v", err)
			}
			if err := g.ResolveSearchLibrary(search.ID, me.ID, []uuid.UUID{decoy}); err == nil {
				t.Fatal("a card with another name was accepted")
			}
			if err := g.ResolveSearchLibrary(search.ID, me.ID, []uuid.UUID{other}); err != nil {
				t.Fatalf("search: %v", err)
			}
		}
		g.SettleResolution()
		effectstest.PassPriorityAroundTable(t, g)
		if got := me.Hand.Contains(other); got == decline {
			t.Errorf("decline=%v: the second Seahawk in hand = %v", decline, got)
		}
		if !effectstest.HasKeywordOnBattlefield(t, g, id, "flying") {
			t.Error("no flying")
		}
	}
}

func TestS82OldC015SyphonSoulDrainsEveryOtherPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	before := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		before[p.ID] = p.Life
	}
	effectstest.CastCatalogSpell(t, g, "Syphon Soul", "Sorcery", c015SyphonSoul, nil)
	effectstest.PassPriorityAroundTable(t, g)
	others := 0
	for _, p := range g.Seats {
		if p.ID == me.ID {
			continue
		}
		others++
		if p.Life != before[p.ID]-2 {
			t.Errorf("an opponent's life %d → %d, want -2", before[p.ID], p.Life)
		}
	}
	if me.Life != before[me.ID]+2*others {
		t.Errorf("my life %d → %d, want +%d", before[me.ID], me.Life, 2*others)
	}
}

func TestS82OldC015UncontrollableAngerPumpsAndForcesAnAttack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	host := effectstest.B12Creature(g, me.ID, "Ogre", "Creature — Ogre", 3, 3)
	aura := effectstest.B12PlayFromHand(t, g, c015AuraTypeLine, c015AuraTypeLine, c015Anger,
		game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: host}}})
	_ = aura
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, host); p != 5 || tough != 5 {
		t.Errorf("enchanted it is %d/%d, want 5/5", p, tough)
	}
	if len(effectstest.GaLayered(t, g, host).Effective().AttackRequirements) == 0 {
		t.Error("the enchanted creature does not have to attack each combat")
	}
	spec, _ := effects.Lookup(c015Anger)
	found := false
	for _, kw := range spec.PrintedKeywords {
		found = found || kw == "flash"
	}
	if !found {
		t.Error("no flash")
	}
}

func TestS82OldC015FatedReturnReanimatesWithIndestructibleAndScries(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	dead := effectstest.PushCatalogGraveyardCard(opp, "Their Giant", "Creature — Giant", "", 4, 4)
	me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Top", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Top2", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	effectstest.CastCatalogSpell(t, g, "Fated Return", "Instant", c015FatedReturn, []game.TargetRef{{Kind: game.TargetCard, ID: dead}})
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, dead)
	if !ok || c.Controller != me.ID {
		t.Fatalf("the creature did not enter under my control (found %v)", ok)
	}
	if !effectstest.HasEffectiveKeyword(t, g, dead, "indestructible") {
		t.Error("no indestructible")
	}
	if effectstest.ScryChoiceFor(g, me.ID) == nil {
		t.Error("no scry prompt on my own turn")
	} else {
		effectstest.AnswerScryKeepAll(t, g, me.ID)
	}
}

func TestS82OldC015FatedReturnDoesNotScryOnAnotherTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMainOf(t, g, 1)
	dead := effectstest.PushCatalogGraveyardCard(opp, "Their Giant", "Creature — Giant", "", 4, 4)
	me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Top", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Fated Return", TypeLine: "Instant", OracleID: c015FatedReturn, Owner: me.ID, Controller: me.ID})
	effectstest.FloatMana(t, g, me, "{B}{B}{B}")
	effectstest.FillPool(me, 4)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: dead}}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, dead); !ok {
		t.Fatal("the creature did not enter")
	}
	if effectstest.ScryChoiceFor(g, me.ID) != nil {
		t.Error("scried although it was not my turn")
	}
}

func TestS82OldC015BloodRitesSacrificesACreatureForTwoDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	rites := effectstest.PushCatalogPermanent(g, me.ID, "Blood Rites", "Enchantment", c015BloodRites, false)
	fodder := effectstest.B12Creature(g, me.ID, "Fodder", "Creature — Bear", 1, 1)
	life := opp.Life
	effectstest.FillPoolColored(me, "R", 1)
	effectstest.FillPool(me, 1)
	effectstest.Pr7Activate(t, g, me.ID, rites, 0, game.ActivateAbilityParams{
		SacrificeIDs: []uuid.UUID{fodder}, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}})
	if g.Battlefield.Contains(fodder) {
		t.Error("the creature was not sacrificed")
	}
	if opp.Life != life-2 {
		t.Errorf("life %d → %d, want -2", life, opp.Life)
	}
	// With no creature to sacrifice it cannot be activated.
	effectstest.KillCreature(t, g, me.ID, effectstest.B12Creature(g, me.ID, "Last", "Creature — Bear", 1, 1))
	effectstest.FillPoolColored(me, "R", 1)
	effectstest.FillPool(me, 1)
	if err := g.ActivateCatalogAbility(me.ID, rites, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err == nil {
		t.Error("activated with no creature to sacrifice")
	}
}
