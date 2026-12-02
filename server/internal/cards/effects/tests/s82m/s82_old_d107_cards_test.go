package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Champions of Kamigawa, S82 OLD gap batch d107 (#5603): each test plays the
// real cast, activation, trigger or combat on a catalog table.

const (
	d107BloodthirstyOgre = "9778dd66-6770-4230-9ee1-9b9419e322e6"
	d107BrutalDeceiver   = "578e0577-0ad8-4bfb-a317-9684c508770a"
	d107BurrGrafter      = "eb527a7d-8957-4667-b50d-ed4398418664"
	d107CallToGlory      = "b01d24d5-79d0-401f-99f5-da036628dd39"
	d107CallousDeceiver  = "e446bfa6-54b8-4dfa-98d3-023d12b7543d"
	d107CloudcrestLake   = "8df14d53-472c-416e-93c6-6c0b7f9b614e"
	d107CranialExtract   = "33528049-6ef7-4ace-89e1-b83993492193"
	d107CruelDeceiver    = "e0256da6-21f3-4019-9da0-75962b7f295c"
	d107CrushingPain     = "34424168-1353-46a9-9e60-d09a344c3573"
	d107CursedRonin      = "23e98711-0b3f-446d-abcc-9b0378178feb"
)

func TestD107CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d107BloodthirstyOgre: "Bloodthirsty Ogre", d107BrutalDeceiver: "Brutal Deceiver",
		d107BurrGrafter: "Burr Grafter", d107CallToGlory: "Call to Glory",
		d107CallousDeceiver: "Callous Deceiver", d107CloudcrestLake: "Cloudcrest Lake",
		d107CranialExtract: "Cranial Extraction", d107CruelDeceiver: "Cruel Deceiver",
		d107CrushingPain: "Crushing Pain", d107CursedRonin: "Cursed Ronin",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestD107BloodthirstyOgreCountsDevotionAndShrinksWithADemon(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	ogre := effectstest.PushCatalogPermanent(g, me.ID, "Bloodthirsty Ogre", "Creature — Ogre Warrior Shaman", d107BloodthirstyOgre, false)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Giant", 5, 5)
	untap := func() {
		g.WithWriteLock(func() {
			if c := effectstest.FindBattlefieldCardForTest(g, ogre); c != nil {
				c.Tapped = false
			}
		})
	}
	counters := func() int {
		var n int
		g.ReadSnapshot(func() { n = effectstest.FindBattlefieldCardForTest(g, ogre).Counters["devotion"] })
		return n
	}
	for i := 1; i <= 2; i++ {
		effectstest.B16Activate(t, g, me.ID, ogre, 0, game.ActivateAbilityParams{})
		effectstest.PassPriorityAroundTable(t, g)
		if got := counters(); got != i {
			t.Fatalf("%d devotion counters after %d activations", got, i)
		}
		untap()
	}
	target := game.ActivateAbilityParams{Targets: []game.TargetRef{effectstest.CardRef(victim)}}
	if err := g.ActivateCatalogAbility(me.ID, ogre, 1, target); err == nil {
		t.Fatal("the -X/-X ability was activated without a Demon")
	}
	effectstest.B12Creature(g, me.ID, "Pit Fiend", "Creature — Demon", 6, 6)
	effectstest.B16Activate(t, g, me.ID, ogre, 1, target)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, victim); p != 3 || tough != 3 {
		t.Errorf("the target is %d/%d, want 3/3 (two devotion counters)", p, tough)
	}
}

func d107Land(me *game.Player) uuid.UUID {
	return effectstest.TopOfLibrary(me, "Forest", "Basic Land — Forest", "")
}

func TestD107DeceiversRevealForALandOncePerTurn(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine, oracle, keyword string
		bonusP, bonusT                  int
	}{
		{"Brutal Deceiver", "Creature — Spirit", d107BrutalDeceiver, "first strike", 1, 0},
		{"Callous Deceiver", "Creature — Spirit", d107CallousDeceiver, "flying", 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me := g.Seats[g.Turn.ActiveSeat]
			id := effectstest.B12Push(g, me.ID, tc.name, tc.typeLine, tc.oracle, 2, 2)
			spell := effectstest.TopOfLibrary(me, "Bolt", "Instant", "{R}")
			effectstest.FloatMana(t, g, me, "{C}{C}{C}{C}{C}")
			// The look changes nothing.
			effectstest.B16Activate(t, g, me.ID, id, 0, game.ActivateAbilityParams{})
			effectstest.PassPriorityAroundTable(t, g)
			if top, _ := me.Library.Top(); top.InstanceID != spell {
				t.Fatal("looking moved the top card")
			}
			// A nonland top card: nothing, and the once-each-turn use is spent.
			effectstest.B16Activate(t, g, me.ID, id, 1, game.ActivateAbilityParams{})
			effectstest.PassPriorityAroundTable(t, g)
			if p, _ := effectstest.EffectivePTOf(t, g, id); p != 2 || effectstest.HasEffectiveKeyword(t, g, id, tc.keyword) {
				t.Errorf("a nonland card gave the boon: power %d", p)
			}
			if err := g.ActivateCatalogAbility(me.ID, id, 1, game.ActivateAbilityParams{}); err == nil {
				t.Error("the reveal was activated twice in one turn")
			}
		})
		t.Run(tc.name+" land", func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me := g.Seats[g.Turn.ActiveSeat]
			id := effectstest.B12Push(g, me.ID, tc.name, tc.typeLine, tc.oracle, 2, 2)
			d107Land(me)
			effectstest.FloatMana(t, g, me, "{C}{C}")
			effectstest.B16Activate(t, g, me.ID, id, 1, game.ActivateAbilityParams{})
			effectstest.PassPriorityAroundTable(t, g)
			if p, tough := effectstest.EffectivePTOf(t, g, id); p != 2+tc.bonusP || tough != 2+tc.bonusT || !effectstest.HasEffectiveKeyword(t, g, id, tc.keyword) {
				t.Errorf("after revealing a land the creature is %d/%d (%s %v)", p, tough, tc.keyword, effectstest.HasEffectiveKeyword(t, g, id, tc.keyword))
			}
			effectstest.EndTurn(t, g)
			if effectstest.HasEffectiveKeyword(t, g, id, tc.keyword) {
				t.Error("the keyword outlasted the turn")
			}
		})
	}
}

func TestD107CruelDeceiverDestroysACreatureItDamages(t *testing.T) {
	for _, revealed := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
		deceiver := effectstest.B12Push(g, me.ID, "Cruel Deceiver", "Creature — Spirit", d107CruelDeceiver, 2, 1)
		wall := effectstest.PushVanillaCreature(g, opp.ID, "Wall", 0, 9)
		if revealed {
			d107Land(me)
		} else {
			effectstest.TopOfLibrary(me, "Bolt", "Instant", "{R}")
		}
		effectstest.FloatMana(t, g, me, "{C}{C}")
		effectstest.B16Activate(t, g, me.ID, deceiver, 1, game.ActivateAbilityParams{})
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
		if err := g.DeclareAttacker(deceiver, opp.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
		effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
		if err := g.DeclareBlocker(wall, deceiver); err != nil {
			t.Fatalf("DeclareBlocker: %v", err)
		}
		effectstest.LockInCombatDeclaration(t, g)
		effectstest.AdvanceTo(t, g, game.StepCombatDamage)
		effectstest.PassPriorityAroundTable(t, g)
		if gone := !g.Battlefield.Contains(wall); gone != revealed {
			t.Errorf("land revealed %v: the blocker was destroyed = %v", revealed, gone)
		}
	}
}

func TestD107BurrGrafterSacrificesToPumpAndSoulshifts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	grafter := effectstest.B12Push(g, me.ID, "Burr Grafter", "Creature — Spirit", d107BurrGrafter, 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	spirit := effectstest.PushGraveyardCardWithTypeLineID(me, "Little Spirit", "Creature — Spirit")
	effectstest.B16Activate(t, g, me.ID, grafter, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{effectstest.CardRef(bear)}})
	if g.Battlefield.Contains(grafter) {
		t.Error("the Grafter was not sacrificed as a cost")
	}
	// Soulshift 3 on its death goes on the stack above the pump: return the
	// Spirit card from the graveyard.
	effectstest.AnswerPickTarget(t, g, spirit)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(spirit) {
		t.Error("soulshift did not return the Spirit card to hand")
	}
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 4 || tough != 4 {
		t.Errorf("the target is %d/%d, want 4/4", p, tough)
	}
}

func TestD107CallToGloryUntapsEverythingAndPumpsSamurai(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	samurai := effectstest.B12Creature(g, me.ID, "Samurai", "Creature — Human Samurai", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Samurai", "Creature — Human Samurai", 2, 2)
	effectstest.TapForTest(t, g, samurai, bear, theirs)
	effectstest.CastCatalogSpell(t, g, "Call to Glory", "Instant", d107CallToGlory, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{samurai, bear} {
		if effectstest.TmtB1Card(t, g, id).Tapped {
			t.Error("one of my creatures stayed tapped")
		}
	}
	if !effectstest.TmtB1Card(t, g, theirs).Tapped {
		t.Error("an opponent's creature was untapped")
	}
	for id, want := range map[uuid.UUID]int{samurai: 3, bear: 2, theirs: 2} {
		if p, _ := effectstest.EffectivePTOf(t, g, id); p != want {
			t.Errorf("a creature has power %d, want %d", p, want)
		}
	}
}

func TestD107CloudcrestLakeFreezesAfterColoredMana(t *testing.T) {
	spec, ok := effects.Lookup(d107CloudcrestLake)
	if !ok || len(spec.ManaAbilities) != 2 {
		t.Fatalf("Cloudcrest Lake registers %d mana abilities, want 2 (colorless, and W or U that freezes the land)", len(spec.ManaAbilities))
	}
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	lake := effectstest.PushCatalogPermanent(g, me.ID, "Cloudcrest Lake", "Land", d107CloudcrestLake, false)
	if err := g.ActivateManaAbility(me.ID, lake, 1, game.ManaAbilityParams{Colors: []string{"W"}}); err != nil {
		t.Fatalf("the coloured ability: %v", err)
	}
	if !effectstest.TmtB1Card(t, g, lake).Tapped {
		t.Error("the land did not tap for mana")
	}
	effectstest.EndTurn(t, g)
	effectstest.EndTurn(t, g)
	effectstest.EndTurn(t, g)
	effectstest.EndTurn(t, g)
	if !effectstest.TmtB1Card(t, g, lake).Tapped {
		t.Error("the land untapped in its controller's next untap step")
	}
}

func TestD107CranialExtractionExilesEveryCopyFromEveryZone(t *testing.T) {
	x := effectstest.ExtractionSetUp(t, "Lightning Bolt", "Instant")
	effectstest.CastCatalogSpell(t, x.G, "Cranial Extraction", "Sorcery — Arcane", d107CranialExtract, []game.TargetRef{{Kind: game.TargetPlayer, ID: x.Opp.ID}})
	effectstest.PassPriorityAroundTable(t, x.G)
	effectstest.ActNameFor(t, x.G, x.Me.ID, "lightning bolt")
	effectstest.AnswerSearchByID(t, x.G, x.Me.ID, x.Cards["hand"], x.Cards["lib"], x.Cards["gy"], x.Cards["gy 2"])
	effectstest.PassPriorityAroundTable(t, x.G)
	x.Exiled(t, "gy", "gy 2", "hand", "lib")
	x.NotExiled(t, "gy other", "hand other", "lib other", "gy forest")
	if x.Searches() != 1 {
		t.Errorf("the library was searched and shuffled %d times, want 1", x.Searches())
	}
}

func TestD107CranialExtractionFindsNothingForALandName(t *testing.T) {
	x := effectstest.ExtractionSetUp(t, "Forest", "Basic Land — Forest")
	effectstest.CastCatalogSpell(t, x.G, "Cranial Extraction", "Sorcery — Arcane", d107CranialExtract, []game.TargetRef{{Kind: game.TargetPlayer, ID: x.Me.ID}})
	effectstest.PassPriorityAroundTable(t, x.G)
	effectstest.ActNameFor(t, x.G, x.Me.ID, "Forest")
	if c := effectstest.SearchPromptFor(x.G, x.Me.ID); c != nil && len(c.SearchCards) != 0 {
		t.Errorf("a search offered %d candidates for a land name", len(c.SearchCards))
	}
	x.NotExiled(t, "gy", "gy 2", "hand", "lib", "gy forest")
}

func TestD107CrushingPainNeedsADamagedCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	source := effectstest.B12Creature(g, me.ID, "Pinger", "Creature — Bear", 1, 1)
	hurt := effectstest.B12Creature(g, opp.ID, "Hurt", "Creature — Giant", 7, 7)
	fresh := effectstest.B12Creature(g, opp.ID, "Fresh", "Creature — Giant", 3, 3)
	effectstest.DealDamageTo(t, g, source, hurt, 1)
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Crushing Pain", "Instant — Arcane", d107CrushingPain, []game.TargetRef{effectstest.CardRef(fresh)}); err == nil {
		t.Error("a creature that was not dealt damage was accepted as the target")
	}
	effectstest.CastCatalogSpell(t, g, "Crushing Pain", "Instant — Arcane", d107CrushingPain, []game.TargetRef{effectstest.CardRef(hurt)})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(hurt) {
		t.Error("the damaged 7/7 survived six more damage")
	}
	if !g.Battlefield.Contains(fresh) {
		t.Error("the undamaged creature died")
	}
	_ = me
}

func TestD107CursedRoninPumpsForBAndHasBushido(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	ronin := effectstest.B12Push(g, me.ID, "Cursed Ronin", "Creature — Human Samurai", d107CursedRonin, 1, 1)
	effectstest.FloatMana(t, g, me, "{B}{B}")
	for i := 0; i < 2; i++ {
		effectstest.B16Activate(t, g, me.ID, ronin, 0, game.ActivateAbilityParams{})
		effectstest.PassPriorityAroundTable(t, g)
	}
	if p, tough := effectstest.EffectivePTOf(t, g, ronin); p != 3 || tough != 3 {
		t.Errorf("Cursed Ronin is %d/%d after two pumps, want 3/3", p, tough)
	}
	spec, _ := effects.Lookup(d107CursedRonin)
	if len(spec.Triggered) != 1 {
		t.Errorf("%d triggered abilities, want bushido", len(spec.Triggered))
	}
}
