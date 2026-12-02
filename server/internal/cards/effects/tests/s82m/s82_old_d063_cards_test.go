package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Darksteel gap batch d063 (S82 OLD, #5605).

const (
	oldD063Overseer  = "d57eb294-9707-4f93-82ad-b22d5f68c6c9"
	oldD063Glaive    = "77ec26f9-c7de-4bd8-bafb-8b9825891015"
	oldD063Sled      = "6a1a9e8a-a323-489a-b4db-b04da76662f4"
	oldD063CarryAway = "913b57de-f921-40ea-9124-0da35a269181"
	oldD063Egg       = "3fd23519-ef40-4c84-9407-2626d0c0d792"
	oldD063Drake     = "534eb5bd-1eb0-4a12-8e98-e964495aa7e9"
	oldD063Duplicant = "8bdaa661-861b-4f91-83ea-467e34e11cc3"
	oldD063Dismantle = "5f4d0a43-ff5b-4f75-9144-a218ec352489"
	oldD063Skimmer   = "45657f7f-9760-41f9-bcf7-9fbd2bbdb918"
	oldD063Ogre      = "97b37822-b030-4792-bcd7-c84499f51b18"
)

func TestOldD063CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD063Overseer: "Arcbound Overseer", oldD063Glaive: "Auriok Glaivemaster", oldD063Sled: "Auriok Siege Sled",
		oldD063CarryAway: "Carry Away", oldD063Egg: "Chimeric Egg", oldD063Drake: "Chromescale Drake",
		oldD063Duplicant: "Death-Mask Duplicant", oldD063Dismantle: "Dismantle", oldD063Skimmer: "Drill-Skimmer",
		oldD063Ogre: "Drooling Ogre",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestOldD063ArcboundOverseerCountersEveryModularCreatureYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	overseer := effectstest.EnterFromHand(t, g, me.ID, "Arcbound Overseer", "Artifact Creature — Golem", oldD063Overseer)
	if n := effectstest.CountersOn(g, overseer, game.CounterPlusOne); n != 6 {
		t.Fatalf("the Overseer entered with %d counters, want 6 (modular 6)", n)
	}
	plain := effectstest.B12Push(g, me.ID, "Bear", "Creature — Bear", "", 2, 2)
	workerID := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: workerID, Name: "Arcbound Worker", TypeLine: "Artifact Creature — Construct",
		Keywords: []string{"modular 1"}, Owner: me.ID, Controller: me.ID})
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, workerID); err != nil {
		t.Fatalf("enter the worker: %v", err)
	}
	theirs := effectstest.B12Push(g, opp.ID, "Their Bear", "Creature — Bear", "", 2, 2)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, overseer, game.CounterPlusOne); n < 7 {
		t.Errorf("the Overseer has %d counters after my upkeep, want at least 7", n)
	}
	if n := effectstest.CountersOn(g, workerID, game.CounterPlusOne); n != 2 {
		t.Errorf("the modular worker has %d counters, want 2 (modular 1, then the upkeep)", n)
	}
	for _, id := range []uuid.UUID{plain, theirs} {
		if n := effectstest.CountersOn(g, id, game.CounterPlusOne); n != 0 {
			t.Errorf("a creature without modular got %d counters", n)
		}
	}
}

func TestOldD063GlaivemasterIsBiggerAndFirstStrikesOnlyWhileEquipped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	glaive := effectstest.B12Push(g, me.ID, "Auriok Glaivemaster", "Creature — Human Soldier", oldD063Glaive, 1, 1)
	eq := effectstest.B12Push(g, me.ID, "Sword", "Artifact — Equipment", "", 0, 0)
	if p, tough := effectstest.PtOf(t, g, glaive); p != 1 || tough != 1 || effectstest.HasEffectiveKeyword(t, g, glaive, "first strike") {
		t.Fatalf("unequipped Glaivemaster is %d/%d", p, tough)
	}
	g.WithWriteLock(func() {
		if err := g.AttachForEffect(eq, game.TargetRef{Kind: game.TargetCard, ID: glaive}); err != nil {
			t.Errorf("attach: %v", err)
		}
	})
	if p, tough := effectstest.PtOf(t, g, glaive); p != 2 || tough != 2 {
		t.Errorf("equipped Glaivemaster is %d/%d, want 2/2", p, tough)
	}
	if !effectstest.HasEffectiveKeyword(t, g, glaive, "first strike") {
		t.Error("equipped Glaivemaster lacks first strike")
	}
}

func TestOldD063DrillSkimmerHasShroudOnlyWithAnotherArtifactCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	sk := effectstest.B12Push(g, me.ID, "Drill-Skimmer", "Artifact Creature — Thopter", oldD063Skimmer, 2, 1)
	if effectstest.HasEffectiveKeyword(t, g, sk, "shroud") {
		t.Fatal("the lone Skimmer has shroud")
	}
	effectstest.B12Push(g, me.ID, "Plain Artifact", "Artifact", "", 0, 0)
	if effectstest.HasEffectiveKeyword(t, g, sk, "shroud") {
		t.Fatal("a noncreature artifact gave the Skimmer shroud")
	}
	other := effectstest.B12Push(g, me.ID, "Golem", "Artifact Creature — Golem", "", 3, 3)
	if !effectstest.HasEffectiveKeyword(t, g, sk, "shroud") {
		t.Error("the Skimmer has no shroud beside another artifact creature")
	}
	_ = other
}

func TestOldD063DroolingOgreChangesHandsWhenAnyoneCastsAnArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ogre := effectstest.B12Push(g, me.ID, "Drooling Ogre", "Creature — Ogre", oldD063Ogre, 3, 3)
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Trinket", "Artifact", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.FindBattlefieldCardByID(g, ogre); c == nil || c.Controller != me.ID {
		t.Fatalf("my own artifact spell moved the Ogre: %+v", c)
	}
	id := oldB071Hand(opp, game.Card{Name: "Their Trinket", TypeLine: "Artifact", ManaCost: "{0}", Keywords: []string{"flash"}})
	if err := g.CastSpell(opp.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("opponent cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.FindBattlefieldCardByID(g, ogre); c == nil || c.Controller != opp.ID {
		t.Errorf("the Ogre did not change hands: %+v", c)
	}
}

func TestOldD063ChimericEggCountsNonartifactSpellsAndAnimates(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	egg := effectstest.B12Push(g, me.ID, "Chimeric Egg", "Artifact", oldD063Egg, 0, 0)
	effectstest.AdvanceToMain(t, g)
	for i := 0; i < 3; i++ {
		id := oldB071Hand(opp, game.Card{Name: "Their Spell", TypeLine: "Instant", ManaCost: "{0}"})
		if err := g.CastSpell(opp.ID, id, game.CastSpellParams{}); err != nil {
			t.Fatalf("opponent cast: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	id := oldB071Hand(opp, game.Card{Name: "Their Artifact", TypeLine: "Artifact", ManaCost: "{0}", Keywords: []string{"flash"}})
	if err := g.CastSpell(opp.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("opponent cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, egg, "charge"); n != 3 {
		t.Fatalf("the Egg has %d charge counters, want 3 (the artifact spell does not count)", n)
	}
	if err := g.ActivateCatalogAbility(me.ID, egg, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("animate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, egg, "charge"); n != 0 {
		t.Errorf("%d charge counters left, want 0", n)
	}
	if p, tough := effectstest.PtOf(t, g, egg); p != 6 || tough != 6 {
		t.Errorf("the Egg is %d/%d, want 6/6", p, tough)
	}
	if !effectstest.HasEffectiveKeyword(t, g, egg, "trample") {
		t.Error("the Egg lacks trample")
	}
}

func TestOldD063ChromescaleDrakeTakesTheArtifactsAndBinsTheRest(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	rest1 := effectstest.SeedLibraryTop(me, "Island", "Basic Land — Island", "")
	art := effectstest.SeedLibraryTop(me, "Trinket", "Artifact", "{1}")
	rest2 := effectstest.SeedLibraryTop(me, "Bear", "Creature — Bear", "{1}{G}")
	deeper := effectstest.SeedLibraryTop(me, "Deeper Artifact", "Artifact", "{1}")
	_ = deeper
	// only the top three are revealed: Deeper Artifact, Bear and Trinket
	effectstest.EnterFromHand(t, g, me.ID, "Chromescale Drake", "Creature — Drake", oldD063Drake)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(art) {
		t.Error("the revealed artifact did not reach the hand")
	}
	if !me.Graveyard.Contains(rest2) {
		t.Error("the revealed creature did not reach the graveyard")
	}
	if me.Graveyard.Contains(rest1) || me.Hand.Contains(rest1) {
		t.Error("the fourth card was touched")
	}
}

func TestOldD063ChromescaleDrakeCostsOneLessPerArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for i := 0; i < 3; i++ {
		effectstest.B12Push(g, me.ID, "Trinket", "Artifact", "", 0, 0)
	}
	effectstest.AdvanceToMain(t, g)
	id := oldB071Hand(me, game.Card{Name: "Chromescale Drake", TypeLine: "Creature — Drake", ManaCost: "{6}{U}{U}{U}", OracleID: oldD063Drake, Power: 3, Toughness: 4})
	effectstest.FloatMana(t, g, me, "{U}{U}{U}{C}{C}{C}")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("a Drake with three artifacts out is not castable for six mana: %v", err)
	}
}

func TestOldD063DismantleDestroysAndMovesTheCountersToAnArtifactYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	target := effectstest.B12Push(g, opp.ID, "Their Relic", "Artifact", "", 0, 0)
	mine := effectstest.B12Push(g, me.ID, "My Relic", "Artifact", "", 0, 0)
	g.WithWriteLock(func() {
		_ = g.AddCounterForEffect(target, "charge", 2)
		_ = g.AddCounterForEffect(target, game.CounterPlusOne, 1)
	})
	id := oldB071Hand(me, game.Card{Name: "Dismantle", TypeLine: "Sorcery", ManaCost: "{2}{R}", OracleID: oldD063Dismantle})
	effectstest.FloatMana(t, g, me, "{R}{R}{R}")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(target)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(target) {
		t.Error("the artifact survived")
	}
	c := effectstest.LatestOptionPickFor(g, me.ID)
	if c == nil {
		t.Fatalf("no counter-kind question: %+v", g.PendingChoices)
	}
	if err := g.ResolveOptionPick(c.ID, me.ID, 1); err != nil {
		t.Fatalf("ResolveOptionPick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, mine, "charge"); n != 3 {
		t.Errorf("my artifact has %d charge counters, want 3 (that many: all the counters it had)", n)
	}
}

func TestOldD063DismantleWithoutCountersJustDestroys(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	target := effectstest.B12Push(g, opp.ID, "Their Relic", "Artifact", "", 0, 0)
	effectstest.B12Push(g, me.ID, "My Relic", "Artifact", "", 0, 0)
	id := oldB071Hand(me, game.Card{Name: "Dismantle", TypeLine: "Sorcery", ManaCost: "{2}{R}", OracleID: oldD063Dismantle})
	effectstest.FloatMana(t, g, me, "{R}{R}{R}")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(target)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(target) {
		t.Error("the artifact survived")
	}
	if c := effectstest.LatestOptionPickFor(g, me.ID); c != nil {
		t.Errorf("asked about counters there were none of: %+v", c)
	}
}

func TestOldD063CarryAwayUnattachesAndTakesTheEquipment(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	host := effectstest.B12Push(g, opp.ID, "Their Bear", "Creature — Bear", "", 2, 2)
	sword := effectstest.B12Push(g, opp.ID, "Their Sword", "Artifact — Equipment", "", 0, 0)
	g.WithWriteLock(func() {
		if err := g.AttachForEffect(sword, game.TargetRef{Kind: game.TargetCard, ID: host}); err != nil {
			t.Errorf("attach: %v", err)
		}
	})
	effectstest.AdvanceToMain(t, g)
	id := oldB071Hand(me, game.Card{Name: "Carry Away", TypeLine: "Enchantment — Aura", ManaCost: "{U}{U}", OracleID: oldD063CarryAway})
	effectstest.FloatMana(t, g, me, "{U}{U}")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(sword)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.FindBattlefieldCardByID(g, sword)
	if c == nil {
		t.Fatal("the Equipment left the battlefield")
	}
	if c.Controller != me.ID {
		t.Error("I do not control the enchanted Equipment")
	}
	if c.AttachedTo.ID != uuid.Nil {
		t.Errorf("the Equipment is still attached to %v", c.AttachedTo.ID)
	}
	// a creature that is not Equipment is not a legal target
	if err := g.CastSpell(me.ID, oldB071Hand(me, game.Card{Name: "Carry Away", TypeLine: "Enchantment — Aura", ManaCost: "{U}{U}", OracleID: oldD063CarryAway}),
		game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(host)}); err == nil {
		t.Error("Carry Away enchanted a creature")
	}
}

func TestOldD063DeathMaskDuplicantTakesKeywordsFromTheCardsItExiled(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	dup := effectstest.B12Push(g, me.ID, "Death-Mask Duplicant", "Artifact Creature — Shapeshifter", oldD063Duplicant, 5, 5)
	flier := oldB071Grave(me, game.Card{Name: "Flier", TypeLine: "Creature — Bird", Keywords: []string{"flying", "swampwalk", "protection from red"}})
	plain := oldB071Grave(me, game.Card{Name: "Plain Bear", TypeLine: "Creature — Bear"})
	if effectstest.HasEffectiveKeyword(t, g, dup, "flying") {
		t.Fatal("the Duplicant has flying before exiling anything")
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.AddPool(t, g, me.ID, "{C}")
	if err := g.ActivateCatalogAbility(me.ID, dup, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(plain)}); err != nil {
		t.Fatalf("exile the vanilla card: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasEffectiveKeyword(t, g, dup, "flying") {
		t.Error("a vanilla exiled card gave flying")
	}
	effectstest.AddPool(t, g, me.ID, "{C}")
	if err := g.ActivateCatalogAbility(me.ID, dup, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(flier)}); err != nil {
		t.Fatalf("exile the flier: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, kw := range []string{"flying", "swampwalk", "protection from red"} {
		if !effectstest.HasEffectiveKeyword(t, g, dup, kw) {
			t.Errorf("the Duplicant lacks %s", kw)
		}
	}
	if effectstest.HasEffectiveKeyword(t, g, dup, "trample") {
		t.Error("the Duplicant has trample nobody printed")
	}
}

func TestOldD063AuriokSiegeSledMakesAnArtifactCreatureBlockOrNotBlock(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	sled := effectstest.B12Push(g, me.ID, "Auriok Siege Sled", "Artifact Creature — Juggernaut", oldD063Sled, 3, 5)
	golem := effectstest.B12Push(g, opp.ID, "Golem", "Artifact Creature — Golem", "", 2, 2)
	bear := effectstest.B12Push(g, opp.ID, "Bear", "Creature — Bear", "", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.AddPool(t, g, me.ID, "{C}")
	if err := g.ActivateCatalogAbility(me.ID, sled, 1, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Fatal("targeted a nonartifact creature")
	}
	if err := g.ActivateCatalogAbility(me.ID, sled, 1, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(golem)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AttackIntoBlocks(t, g, opp.ID, sled)
	if err := g.DeclareBlocker(golem, sled); err == nil {
		t.Error("the Golem blocked the Sled after it was told it can't")
	}
	if err := g.DeclareBlocker(bear, sled); err != nil {
		t.Errorf("an unrelated Bear could not block: %v", err)
	}
}
