package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// precon_single_cards_test.go: faults found reading the precon decks
// against printed text, one card or one small cause each.

// CR 608.2h: a token that has gone is copied as it last existed.
func TestADestroyedTokenStillMakesACopyOfItself(t *testing.T) {
	for _, token := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		bear := effectstest.SeedBear(g, me.ID)
		typeLine := effectstest.EquipTypeLine
		if token {
			typeLine = "Token " + typeLine
		}
		axe := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Bloodforged Battle-Axe",
			TypeLine: typeLine, OracleID: effectstest.BloodforgedBattleAxeOracle, Owner: me.ID, Controller: me.ID})
		effectstest.EquipTo(t, g, me.ID, axe, bear)
		effectstest.DealCombatDamageToPlayer(g, bear, opp.ID, 4)
		if effectstest.StackFullyEmpty(g) {
			t.Fatal("setup: the Axe did not trigger")
		}
		preconDestroy(t, g, axe)
		effectstest.PassPriorityAroundTable(t, g)
		if n := effectstest.B43TokensNamed(g, me.ID, "Bloodforged Battle-Axe"); n != 1 {
			t.Errorf("Axe is a token %v, destroyed with its trigger on the stack: %d new Axes, want 1", token, n)
		}
	}
}

// A Treasure has no card behind it, but the catalog knows its abilities, so
// one that has gone can still be copied whole.
func TestADestroyedTreasureCanStillBeCopied(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	treasure := effectstest.PushTreasure(g, me)
	preconDestroy(t, g, treasure)
	g.WithWriteLock(func() {
		if _, ok := g.LookupCardForEffect(treasure); ok {
			t.Fatal("setup: the Treasure still exists")
		}
		src, ok := g.TokenCopySourceForEffect(treasure)
		if !ok || src.Name != "Treasure" || src.TokenKey != effects.TreasureToken().TokenKey {
			t.Errorf("the source to copy is %q (found %v), want the Treasure with its own key", src.Name, ok)
		}
	})
}

// A copy was never cast (CR 707.10), so the original is another spell.
func TestACopyOfLockAndLoadCountsTheOriginal(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	before := me.Hand.Size()
	id := effectstest.CastCatalogSpell(t, g, "Lock and Load", "Sorcery", effectstest.OracleNamed(t, "Lock and Load"), nil)
	g.WithWriteLock(func() {
		if err := g.CopySpellForEffect(id, me.ID, false, nil); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	// The copy draws 2 and the original 1.
	if got := me.Hand.Size() - before; got != 3 {
		t.Errorf("the copy and the original drew %d, want 3", got)
	}
}

// CR 113.7a: the cast trigger is independent of the spell, X included.
func TestGluttonousHellkiteCounteredStillAsksForXCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	a := effectstest.PushVanillaCreature(g, opp.ID, "Fodder A", 1, 1)
	b := effectstest.PushVanillaCreature(g, opp.ID, "Fodder B", 1, 1)
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Gluttonous Hellkite", TypeLine: "Creature — Dragon",
		OracleID: effectstest.OracleNamed(t, "Gluttonous Hellkite"), ManaCost: "{X}{X}{B}{R}{G}", Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID})
	effectstest.FloatForTest(g, me, "CCCCBRG")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{XValue: 2}); err != nil {
		t.Fatal(err)
	}
	effectstest.CounterNow(t, g, id)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(a) || g.Battlefield.Contains(b) {
		t.Error("the countered Hellkite's trigger left the opponent's two creatures alone")
	}
}

// "From your hand or library" is wider than discarded or milled.
func TestDesertWarfareReturnsASurveilledDesert(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	src := effectstest.PushCatalogPermanent(g, me.ID, "Desert Warfare", "Enchantment", effectstest.OracleNamed(t, "Desert Warfare"), false)
	desert := effectstest.SeedLibraryTop(me, "Test Desert", "Land — Desert", "")
	g.WithWriteLock(func() { g.SurveilKeyedForEffect(me.ID, src, 1, game.KeyedTail{}) })
	effectstest.RfmaAnswerSurveil(t, g, me, desert)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(desert) {
		t.Fatal("setup: the Desert is not in the graveyard")
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(desert) {
		t.Error("the surveilled Desert did not come back at the end step")
	}
}

// "You may cast that card" is no permission to play a land (CR 305.1).
func TestEmryDoesNotLetYouPlayAnArtifactLand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	emry := effectstest.PushCatalogPermanent(g, me.ID, "Emry, Lurker of the Loch", "Legendary Creature — Merfolk Wizard", effectstest.OracleNamed(t, "Emry, Lurker of the Loch"), false)
	land := effectstest.PushGraveyardPermanent(me, "Seat of the Synod", "Artifact Land", "")
	if err := g.ActivateCatalogAbility(me.ID, emry, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: land}}}); err != nil {
		t.Fatalf("an artifact land is an artifact card: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.CastSpell(me.ID, land, game.CastSpellParams{FromZone: "graveyard"}); err == nil {
		t.Error("the land was played from the graveyard")
	}
}

// The Spirit has the creature's power and toughness, not its printed ones.
func TestBrokenVisageMakesASpiritOfTheCurrentSize(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	attacker := effectstest.PushVanillaCreature(g, me.ID, "Attacker", 3, 4)
	if err := g.AddCounter(attacker, game.CounterPlusOne, 2); err != nil {
		t.Fatal(err)
	}
	effectstest.DeclareAttack(t, g, opp.ID, attacker)
	visage := game.Card{InstanceID: uuid.New(), Name: "Broken Visage", TypeLine: "Instant", OracleID: effectstest.OracleNamed(t, "Broken Visage"), Owner: me.ID, Controller: me.ID}
	g.WithWriteLock(func() { me.Hand.PushTop(visage) })
	if err := g.CastSpell(me.ID, visage.InstanceID, game.CastSpellParams{Targets: effectstest.CardRefs(attacker)}); err != nil {
		t.Fatalf("cast Broken Visage: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Spirit" {
			if c.CurrentPower() != 5 || c.CurrentToughness() != 6 {
				t.Errorf("the Spirit is %d/%d, want 5/6", c.CurrentPower(), c.CurrentToughness())
			}
			return
		}
	}
	t.Error("no Spirit")
}

func TestZarOjanenReadsCurrentToughness(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.DomainLands(g, me, opp, "Forest", "Island", "Swamp")
	zar := effectstest.PushCatalogPermanent(g, me.ID, "Zar Ojanen, Scion of Efrava", "Legendary Creature — Cat Warrior", effectstest.OracleNamed(t, "Zar Ojanen, Scion of Efrava"), false)
	grown := effectstest.PushVanillaCreature(g, me.ID, "Grown", 2, 2)
	small := effectstest.PushVanillaCreature(g, me.ID, "Small", 2, 2)
	if err := g.AddCounter(grown, game.CounterPlusOne, 4); err != nil {
		t.Fatal(err)
	}
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventTapCard, Actor: me.ID, CardID: zar}) })
	effectstest.PassPriorityAroundTable(t, g)
	if a, b := effectstest.CounterOn(g, grown, game.CounterPlusOne), effectstest.CounterOn(g, small, game.CounterPlusOne); a != 4 || b != 1 {
		t.Errorf("the 6/6 has %d counters and the 2/2 has %d, want 4 and 1", a, b)
	}
}

// The price is fixed as the card is revealed (CR 113.7a, CR 702.94a), also
// when it is the card's own mana cost less a reduction.
func TestAminatouLeavingAfterTheRevealKeepsTheCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[1]
	aminatou := effectstest.PushCatalogPermanent(g, me.ID, "Aminatou, Veil Piercer", "Legendary Creature — Human Wizard", effectstest.OracleNamed(t, "Aminatou, Veil Piercer"), false)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.RfmaAnswerSurveil(t, g, me)
	effectstest.PassPriorityAroundTable(t, g)
	ench := effectstest.PushMiracleOnTop(g, me, "Test Pillar", "Enchantment", "{4}{W}{W}", "")
	effectstest.AdvanceTo(t, g, game.StepDraw)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	preconDestroy(t, g, aminatou)
	effectstest.ResolveTopWithoutPassingHolder(t, g)
	cast := func() error {
		return g.CastSpell(me.ID, ench, game.CastSpellParams{Strict: true, AlternativeCost: game.AltCostKeyGrantedMiracle})
	}
	if err := cast(); err == nil {
		t.Fatal("the miracle cast was accepted for nothing")
	}
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{W}{W}"); err != nil {
		t.Fatal(err)
	}
	if err := cast(); err != nil {
		t.Errorf("the miracle cast for {W}{W} after Aminatou left: %v", err)
	}
}

// "It" is the Genestealer that attacked, not one that left and came back.
func TestPurestrainGenestealerFlickeredHasNoCounterToRemove(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	gen := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Purestrain Genestealer",
		TypeLine: "Creature — Tyranid", OracleID: effectstest.OracleNamed(t, "Purestrain Genestealer"), Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	effectstest.DeclareAttack(t, g, opp.ID, gen)
	effectstest.FlickerInResponse(t, g, gen)
	if err := g.AddCounter(gen, game.CounterPlusOne, 2); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.PendingChoices {
		if c != nil && c.Chooser == me.ID && c.Source == gen {
			t.Errorf("the old trigger offers to remove the new Genestealer's counter: %q", c.Reason)
		}
	}
}

// A player whose creatures can't be sacrificed can't, and so discards.
func TestPlaguecrafterMakesAProtectedPlayerDiscard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	effectstest.PushCatalogPermanent(g, opp.ID, "Sigarda, Host of Herons", "Legendary Creature — Angel", effectstest.OracleNamed(t, "Sigarda, Host of Herons"), false)
	effectstest.CastCatalogSpell(t, g, "Plaguecrafter", "Creature — Human Shaman", effectstest.B05PlaguecrafterOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.DiscardOwed(g, opp.ID); n != 1 {
		t.Errorf("Sigarda's controller must discard %d, want 1", n)
	}
}

// preconDestroy destroys a permanent with something of its on the stack, and
// lets a token that left cease to exist (CR 704.5d).
func preconDestroy(t *testing.T, g *game.Game, id uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(id); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	effectstest.SettleStateBasedActions(t, g)
}
