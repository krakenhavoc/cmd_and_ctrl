package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d042_test.go — Onslaught gap batch d042 (#5610, S82): ten
// D–E cards. Each test plays the real catalog entry.

const (
	d042DoubtlessOne     = "23425b11-e40d-4f68-8903-3084ad45319f"
	d042DragonRoost      = "6dc98143-7c4c-4b75-9bbb-5226d800b1d6"
	d042DreamChisel      = "7776c114-c02a-4694-9b9d-00fbfad2d2a2"
	d042DwarvenBlastmine = "b373e978-c58b-465a-b68a-9d4acec9dce0"
	d042EbonbladeReaper  = "86fd4652-a629-429a-bf95-0b8724708a71"
	d042ElvishGuidance   = "8d6b94d5-bb53-4941-8c6b-7ebef764c1ce"
	d042ElvishPathcutter = "0bb860c5-41af-494e-9b0f-d05d6fa8255c"
	d042ElvishWarrior    = "da587161-da7e-48ae-8af6-7f02ee71afd8"
	d042EmbermageGoblin  = "f6e75db5-b119-4401-942c-bbaeeb694761"
	d042EntrailsFeaster  = "a1ef35fe-46a7-4456-b194-24779b8fde68"
)

func TestD042CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d042DoubtlessOne:     "Doubtless One",
		d042DragonRoost:      "Dragon Roost",
		d042DreamChisel:      "Dream Chisel",
		d042DwarvenBlastmine: "Dwarven Blastminer",
		d042EbonbladeReaper:  "Ebonblade Reaper",
		d042ElvishGuidance:   "Elvish Guidance",
		d042ElvishPathcutter: "Elvish Pathcutter",
		d042ElvishWarrior:    "Elvish Warrior",
		d042EmbermageGoblin:  "Embermage Goblin",
		d042EntrailsFeaster:  "Entrails Feaster",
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

func TestD042MorphCostsAreThePrintedOnes(t *testing.T) {
	for _, tc := range []struct{ name, oracle, faceUp string }{
		{"Dwarven Blastminer", d042DwarvenBlastmine, "{R}"},
		{"Ebonblade Reaper", d042EbonbladeReaper, "{3}{B}{B}"},
	} {
		ac := game.AlternativeCostByKey(tc.oracle, "morph")
		if ac == nil || ac.FaceDown == nil || ac.ManaCost != effects.MorphCastCost || ac.FaceDown.FaceUpCost != tc.faceUp {
			t.Errorf("%s: morph = %+v, want a {3} face-down cast turning up for %s", tc.name, ac, tc.faceUp)
		}
	}
}

func TestD042DoubtlessOneCountsEveryClericAndGainsTheDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	one := effectstest.B12Push(g, me.ID, "Doubtless One", "Creature — Cleric Avatar", d042DoubtlessOne, 0, 0)
	if p, th := effectstest.MkmMPPT(t, g, one); p != 1 || th != 1 {
		t.Fatalf("alone it is %d/%d, want 1/1 (it is a Cleric)", p, th)
	}
	effectstest.B12Creature(g, me.ID, "My Cleric", "Creature — Human Cleric", 1, 1)
	effectstest.B12Creature(g, opp.ID, "Their Cleric", "Creature — Human Cleric", 1, 1)
	effectstest.B12Creature(g, opp.ID, "Their Bears", "Creature — Bear", 2, 2)
	if p, th := effectstest.MkmMPPT(t, g, one); p != 3 || th != 3 {
		t.Fatalf("with three Clerics it is %d/%d, want 3/3", p, th)
	}
	life := me.Life
	effectstest.P2Ping(t, g, one, opp.ID, 3)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+3 {
		t.Errorf("life %d -> %d, want +3 (it dealt 3)", life, me.Life)
	}
}

func TestD042DragonRoostMakesAFiveFiveFlyingDragon(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	roost := effectstest.B12Push(g, me.ID, "Dragon Roost", "Enchantment", d042DragonRoost, 0, 0)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{C}{C}{C}{C}{C}{R}"); err != nil {
		t.Fatal(err)
	}
	if err := g.ActivateCatalogAbility(me.ID, roost, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated for six mana")
	}
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{R}"); err != nil {
		t.Fatal(err)
	}
	if err := g.ActivateCatalogAbility(me.ID, roost, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountTokensControlled(g, me.ID, "Dragon"); n != 1 {
		t.Fatalf("%d Dragon tokens, want 1", n)
	}
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.HasSubtype("Dragon") {
			if c.CurrentPower() != 5 || c.CurrentToughness() != 5 || !game.HasKeyword(&c, "flying") {
				t.Errorf("the Dragon is %d/%d flying=%v", c.CurrentPower(), c.CurrentToughness(), game.HasKeyword(&c, "flying"))
			}
		}
	}
}

func TestD042DreamChiselMakesFaceDownSpellsCostOneLess(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Dream Chisel", "Artifact", d042DreamChisel, 0, 0)
	id := effectstest.HandCardFull(me, "Dwarven Blastminer", "Creature — Dwarf", "{1}{R}", d042DwarvenBlastmine, []string{"R"})
	effectstest.FloatForTest(g, me, "C")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{AlternativeCost: "morph", Strict: true}); err == nil {
		t.Fatal("a face-down cast with one mana (cost {3}-{1}={2}) was allowed")
	}
	effectstest.FloatForTest(g, me, "C")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{AlternativeCost: "morph", Strict: true}); err != nil {
		t.Fatalf("face-down cast for {2}: %v", err)
	}
}

func TestD042DwarvenBlastminerDestroysOnlyANonbasicLand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	miner := effectstest.B12Push(g, me.ID, "Dwarven Blastminer", "Creature — Dwarf", d042DwarvenBlastmine, 1, 1)
	basic := effectstest.SeedLand(g, opp.ID, "Mountain", "Basic Land — Mountain", "")
	special := effectstest.SeedLand(g, opp.ID, "Strip Mine", "Land", "")
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{C}{C}{R}"); err != nil {
		t.Fatal(err)
	}
	if err := g.ActivateCatalogAbility(me.ID, miner, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(basic), Strict: true}); err == nil {
		t.Fatal("the Blastminer targeted a basic land")
	}
	if err := g.ActivateCatalogAbility(me.ID, miner, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(special), Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(special) || !g.Battlefield.Contains(basic) {
		t.Error("the nonbasic land survived or the basic land was destroyed")
	}
}

func TestD042EbonbladeReaperHalvesYourLifeWhenItAttacks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := effectstest.SeatsForCombat(g)
	reaper := effectstest.B12Push(g, me.ID, "Ebonblade Reaper", "Creature — Human Cleric", d042EbonbladeReaper, 1, 1)
	me.Life = 15
	effectstest.AttackWith(t, g, them.ID, reaper)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != 7 {
		t.Errorf("life = %d, want 7 (lose half of 15, rounded up = 8)", me.Life)
	}
}

func TestD042EbonbladeReaperHalvesTheVictimsLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, victim := g.Seats[0], g.Seats[1]
	reaper := effectstest.B12Push(g, me.ID, "Ebonblade Reaper", "Creature — Human Cleric", d042EbonbladeReaper, 1, 1)
	victim.Life = 21
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Actor: me.ID, Source: reaper, Target: victim.ID, Amount: 1, Combat: true})
	})
	effectstest.PassPriorityAroundTable(t, g)
	if victim.Life != 10 {
		t.Errorf("life = %d, want 10 (lose half of 21, rounded up = 11)", victim.Life)
	}
}

func TestD042ElvishGuidanceAddsAGreenPerElf(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	forest := effectstest.B31Push(g, me.ID, "Forest", "Basic Land — Forest", "", "", 0, 0)
	effectstest.PushAuraOnLand(t, g, me.ID, "Elvish Guidance", d042ElvishGuidance, forest)
	effectstest.TapForMana(t, g, me.ID, forest)
	if got := effectstest.SortedPool(me); len(got) != 1 {
		t.Fatalf("pool = %v with no Elf, want just the Forest's {G}", got)
	}
	effectstest.B12Creature(g, me.ID, "My Elf", "Creature — Elf", 1, 1)
	effectstest.B12Creature(g, opp.ID, "Their Elf", "Creature — Elf Warrior", 1, 1)
	effectstest.B12Creature(g, opp.ID, "Their Bears", "Creature — Bear", 2, 2)
	forest2 := effectstest.B31Push(g, me.ID, "Forest", "Basic Land — Forest", "", "", 0, 0)
	effectstest.PushAuraOnLand(t, g, me.ID, "Elvish Guidance", d042ElvishGuidance, forest2)
	effectstest.TapForMana(t, g, me.ID, forest2)
	if got := effectstest.SortedPool(me); len(got) != 4 {
		t.Errorf("pool = %v, want the first Forest's {G}, the second Forest's {G} and one per Elf (two)", got)
	}
}

func TestD042ElvishPathcutterGrantsForestwalkToAnElfOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	cutter := effectstest.B12Push(g, me.ID, "Elvish Pathcutter", "Creature — Elf Scout", d042ElvishPathcutter, 1, 2)
	elf := effectstest.B12Creature(g, me.ID, "My Elf", "Creature — Elf Warrior", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "My Bears", "Creature — Bear", 2, 2)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{C}{C}{G}"); err != nil {
		t.Fatal(err)
	}
	if err := g.ActivateCatalogAbility(me.ID, cutter, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(bear), Strict: true}); err == nil {
		t.Fatal("the Pathcutter targeted a Bear")
	}
	if err := g.ActivateCatalogAbility(me.ID, cutter, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(elf), Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.EffectiveAbilitiesContain(t, g, elf, "forestwalk") {
		t.Error("the Elf did not gain forestwalk")
	}
}

func TestD042EmbermageGoblinFindsAnotherAndPings(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	other := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: other, Name: "Embermage Goblin", TypeLine: "Creature — Goblin Wizard", OracleID: d042EmbermageGoblin, Owner: me.ID, Controller: me.ID})
	decoy := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: decoy, Name: "Goblin Decoy", TypeLine: "Creature — Goblin", Owner: me.ID, Controller: me.ID})
	goblin := effectstest.CastCatalogSpell(t, g, "Embermage Goblin", "Creature — Goblin Wizard", d042EmbermageGoblin, nil)
	effectstest.PassPriorityAroundTable(t, g)
	search := effectstest.SearchChoiceFor(g, me.ID)
	if search == nil {
		t.Fatalf("no search prompt: %+v", g.PendingChoices)
	}
	if err := g.BeginSearchLibrary(search.ID, me.ID); err != nil {
		t.Fatalf("begin the search: %v", err)
	}
	if err := g.ResolveSearchLibrary(search.ID, me.ID, []uuid.UUID{decoy}); err == nil {
		t.Fatal("a card with another name was accepted")
	}
	if err := g.ResolveSearchLibrary(search.ID, me.ID, []uuid.UUID{other}); err != nil {
		t.Fatalf("search: %v", err)
	}
	g.SettleResolution()
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(other) {
		t.Fatalf("the second Embermage Goblin is in %q, not the hand", effectstest.ZoneOf(g, other))
	}
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == goblin {
				g.Battlefield.Cards[i].SummonedThisTurn = false
			}
		}
	})
	life := opp.Life
	if err := g.ActivateCatalogAbility(me.ID, goblin, 0, game.ActivateAbilityParams{Targets: effectstest.PlayerRefs(opp.ID), Strict: true}); err != nil {
		t.Fatalf("ping: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-1 {
		t.Errorf("life %d -> %d, want one damage", life, opp.Life)
	}
}

func TestD042EntrailsFeasterExilesACreatureCardAndGrows(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	feaster := effectstest.B12Push(g, me.ID, "Entrails Feaster", "Creature — Zombie Cat", d042EntrailsFeaster, 1, 1)
	dead := uuid.New()
	opp.Graveyard.PushTop(game.Card{InstanceID: dead, Name: "Dead Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID})
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, dead)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Graveyard.Contains(dead) {
		t.Error("the creature card was not exiled")
	}
	if p, th := effectstest.MkmMPPT(t, g, feaster); p != 2 || th != 2 {
		t.Errorf("the Feaster is %d/%d, want 2/2", p, th)
	}
	if effectstest.TappedOnBattlefield(t, g, feaster) {
		t.Error("the Feaster tapped although it exiled a card")
	}
}

func TestD042EntrailsFeasterTapsWhenYouDeclineOrHaveNoCard(t *testing.T) {
	for _, withCard := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		feaster := effectstest.B12Push(g, me.ID, "Entrails Feaster", "Creature — Zombie Cat", d042EntrailsFeaster, 1, 1)
		dead := uuid.New()
		if withCard {
			opp.Graveyard.PushTop(game.Card{InstanceID: dead, Name: "Dead Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID})
		}
		effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
		effectstest.PassPriorityAroundTable(t, g)
		if withCard {
			effectstest.AnswerChooseCards(t, g, me.ID)
			effectstest.PassPriorityAroundTable(t, g)
			if !opp.Graveyard.Contains(dead) {
				t.Error("a declined card left the graveyard")
			}
		}
		if !effectstest.TappedOnBattlefield(t, g, feaster) {
			t.Errorf("withCard=%v: the Feaster did not tap", withCard)
		}
		if p, th := effectstest.MkmMPPT(t, g, feaster); p != 1 || th != 1 {
			t.Errorf("withCard=%v: the Feaster is %d/%d, want 1/1", withCard, p, th)
		}
	}
}
