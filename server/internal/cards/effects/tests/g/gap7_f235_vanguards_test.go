package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// gap7_f235_vanguards_test.go — the Vanguard set's vanguards of batch f235
// (S82 #6479, seam S7-20, ADR 0232), each played from its real catalog
// entry while it sits in its owner's command zone.
//
//	902.7  Any abilities of a face-up vanguard card in the command zone
//	       function from that zone.

const (
	f235Tahngarth = "9abcb851-e4ca-4e7e-8e42-b50ff3c49aa5"
	f235Takara    = "426832e8-c95a-4666-91e8-9df8dc2ef1b9"
	f235Tawnos    = "4fea0034-ff61-4afd-bf54-b02821efdc86"
	f235Titania   = "024cfe2e-d3c0-4341-bb70-67664ed1595d"
	f235Urza      = "ed580415-6957-4f29-87d3-7adcabefecb6"
	f235Volrath   = "d44cecaf-3b28-4f5c-9bb8-39b218b70a33"
	f235Xantcha   = "a6ef1dd1-2b90-486d-a83b-5a0633b73395"
)

func TestGap7F235VanguardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f235Tahngarth: "Tahngarth",
		f235Takara:    "Takara",
		f235Tawnos:    "Tawnos",
		f235Titania:   "Titania",
		f235Urza:      "Urza",
		f235Volrath:   "Volrath",
		f235Xantcha:   "Xantcha",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// "Creatures you control have reach / vigilance / haste." — its owner's
// creatures only.
func TestGap7F235KeywordVanguardsGrantTheirOwnersCreatures(t *testing.T) {
	for _, c := range []struct{ oracle, kw string }{
		{f235Tahngarth, "haste"},
	} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
		if effectstest.HasKeywordOnBattlefield(t, g, mine, c.kw) {
			t.Fatalf("%s: a Bear has %s before the vanguard", c.kw, c.kw)
		}
		effectstest.GiveVanguard(t, g, me, c.oracle, 0, 0)
		if !effectstest.HasKeywordOnBattlefield(t, g, mine, c.kw) {
			t.Errorf("%s: my creature lacks it", c.kw)
		}
		if effectstest.HasKeywordOnBattlefield(t, g, theirs, c.kw) {
			t.Errorf("%s: an opponent's creature has it", c.kw)
		}
	}
}

// "You may play an additional land on each of your turns."
func TestGap7F235TitaniaGivesItsOwnerAnExtraLandDrop(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	var myBefore, oppBefore int
	g.ReadSnapshot(func() { myBefore, oppBefore = g.EffectiveLandDropsLocked(me), g.EffectiveLandDropsLocked(opp) })
	effectstest.GiveVanguard(t, g, me, f235Titania, 2, -5)
	var my, theirs int
	g.ReadSnapshot(func() { my, theirs = g.EffectiveLandDropsLocked(me), g.EffectiveLandDropsLocked(opp) })
	if my != myBefore+1 {
		t.Errorf("my land drops %d → %d, want +1", myBefore, my)
	}
	if theirs != oppBefore {
		t.Errorf("an opponent's land drops %d → %d, want no change", oppBefore, theirs)
	}
}

// "You may cast artifact, creature, and enchantment spells as though they
// had flash." — not an instant-speed sorcery or land, and not for others.
func TestGap7F235TawnosGivesFlashToArtifactCreatureAndEnchantmentSpells(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me, opp := g.Seats[seat], g.Seats[(seat+1)%len(g.Seats)]
	effectstest.AdvanceToMainOf(t, g, seat)
	effectstest.AdvanceToStepInTurn(t, g, game.StepBeginCombat)
	cast := func(p *game.Player, name, typeLine string) error {
		id := uuid.New()
		p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, Owner: p.ID, Controller: p.ID})
		return g.CastSpell(p.ID, id, game.CastSpellParams{Strict: true})
	}
	if err := cast(me, "Grizzly Bears", "Creature — Bear"); err == nil {
		t.Fatal("cast a creature in combat with no flash")
	}
	effectstest.GiveVanguard(t, g, me, f235Tawnos, 3, -4)
	for _, c := range [][2]string{{"Grizzly Bears", "Creature — Bear"}, {"Plain Enchantment", "Enchantment"}, {"Plain Artifact", "Artifact"}} {
		if err := cast(me, c[0], c[1]); err != nil {
			t.Errorf("%s was refused at flash speed: %v", c[1], err)
		}
	}
	if err := cast(me, "Plain Sorcery", "Sorcery"); err == nil {
		t.Error("a sorcery was given flash")
	}
	if err := cast(opp, "Grizzly Bears", "Creature — Bear"); err == nil {
		t.Error("an opponent's creature was given flash")
	}
}

// "{3}: Urza deals 1 damage to any target."
func TestGap7F235UrzaDealsOneDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	v := effectstest.GiveVanguard(t, g, me, f235Urza, -1, 10)
	effectstest.AdvanceToMain(t, g)
	life := opp.Life
	effectstest.B06AddMana(me, "R", "R")
	params := game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}
	if err := g.ActivateCatalogAbility(me.ID, v, 0, params); err == nil {
		t.Fatal("activated for {2}")
	}
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.B06AddMana(me, "R", "R", "R")
	effectstest.B16Activate(t, g, me.ID, v, 0, params)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-1 {
		t.Errorf("the opponent's life %d → %d, want -1", life, opp.Life)
	}
}

// "Sacrifice a creature: Takara deals 1 damage to any target."
func TestGap7F235TakaraSacrificesACreatureToDealOneDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	v := effectstest.GiveVanguard(t, g, me, f235Takara, 3, -8)
	fodder := effectstest.B12Creature(g, me.ID, "Fodder", "Creature — Bear", 1, 1)
	land := effectstest.SeedLand(g, me.ID, "Forest", "Basic Land — Forest", "")
	effectstest.AdvanceToMain(t, g)
	life := opp.Life
	target := []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}
	if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true, Targets: target, SacrificeIDs: []uuid.UUID{land}}); err == nil {
		t.Fatal("a land paid the creature sacrifice")
	}
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true, Targets: target, SacrificeIDs: []uuid.UUID{fodder}})
	if g.Battlefield.Contains(fodder) {
		t.Error("the creature was not sacrificed")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-1 {
		t.Errorf("the opponent's life %d → %d, want -1", life, opp.Life)
	}
}

// "Sacrifice a permanent: Regenerate target creature." — the shield saves
// the creature from the next destruction.
func TestGap7F235XantchaRegeneratesACreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	v := effectstest.GiveVanguard(t, g, me, f235Xantcha, 1, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	land := effectstest.SeedLand(g, me.ID, "Forest", "Basic Land — Forest", "")
	effectstest.AdvanceToMain(t, g)
	params := game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(bear), SacrificeIDs: []uuid.UUID{land}}
	effectstest.B16Activate(t, g, me.ID, v, 0, params)
	if g.Battlefield.Contains(land) {
		t.Error("the permanent was not sacrificed")
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(bear) })
	if !g.Battlefield.Contains(bear) {
		t.Error("the regenerated creature was destroyed")
	}
}

// "Whenever a creature you control is put into your graveyard from the
// battlefield, you may put it on top of your library."
func TestGap7F235VolrathPutsADeadCreatureOnTopOfTheLibrary(t *testing.T) {
	for _, yes := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.GiveVanguard(t, g, me, f235Volrath, 2, -3)
		mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
		effectstest.B27Kill(g, theirs)
		g.RunStateChecksForTest()
		if effectstest.LatestConfirmFor(g, me.ID) != nil {
			t.Fatal("an opponent's creature dying was offered")
		}
		effectstest.B27Kill(g, mine)
		g.RunStateChecksForTest()
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerMayChoice(t, g, me.ID, yes)
		effectstest.PassPriorityAroundTable(t, g)
		top := effectstest.LibraryTopNames(me, 1)
		inYard := false
		for _, c := range me.Graveyard.Cards {
			inYard = inYard || c.InstanceID == mine
		}
		if yes && (len(top) != 1 || top[0] != "Bear" || inYard) {
			t.Errorf("yes: top of library %v, in graveyard %v; want the Bear on top", top, inYard)
		}
		if !yes && (!inYard || (len(top) == 1 && top[0] == "Bear")) {
			t.Errorf("no: top of library %v, in graveyard %v; want the Bear to stay", top, inYard)
		}
	}
}

// A token that dies is not a card in the graveyard: nothing is offered.
func TestGap7F235VolrathOffersNothingForAToken(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.GiveVanguard(t, g, me, f235Volrath, 2, -3)
	token := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Spirit", TypeLine: "Token Creature — Spirit",
		Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID,
	})
	effectstest.B27Kill(g, token)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestConfirmFor(g, me.ID) != nil {
		t.Error("a dead token was offered for the top of the library")
	}
}
