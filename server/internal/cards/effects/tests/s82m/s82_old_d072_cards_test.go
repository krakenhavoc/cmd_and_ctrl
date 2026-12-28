package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 OLD gap batch d072 (Dissension, #5598): each test plays the real catalog
// entry and asserts what its text says.

const (
	d072Isperia  = "7aa39b85-6646-4365-99c3-9de31ab0594f"
	d072Poppet   = "4beec1a6-a9c6-471f-b6fa-c754a42ad227"
	d072Kindle   = "6562f141-7f57-4218-b873-f2fc0211e124"
	d072Lyzolda  = "0d80caeb-d2c2-4d0a-b903-dea170fee2cf"
	d072Might    = "4fda9b70-8da5-4292-b05a-0a0e5a2ad809"
	d072Momir    = "6202d1cf-5359-4783-846d-7f35460e42b4"
	d072Muse     = "f7dcb605-c48e-4e21-86e2-0d0bd4bd2ec7"
	d072Nettling = "93d575b3-0fff-4fc6-85c6-3a8a9d672d6f"
	d072Glee     = "a7243fd7-e30f-4b7a-a1e8-ca16366b6c49"
)

// --- Might of the Nephilim --------------------------------------------------

func TestD072MightOfTheNephilimPumpsTwoPerColor(t *testing.T) {
	for _, tc := range []struct {
		name   string
		colors []string
		bonus  int
	}{{"colorless", nil, 0}, {"mono", []string{"G"}, 2}, {"gold", []string{"G", "U"}, 4}} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me := g.Seats[g.Turn.ActiveSeat]
			host := effectstest.B31Push(g, me.ID, "Host", "Creature — Test", "", "", 2, 2, tc.colors...)
			effectstest.FloatForTest(g, me, "CG")
			id := effectstest.HandCardOf(g, me, "Might of the Nephilim", "Instant", "{1}{G}", d072Might)
			if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(host)}); err != nil {
				t.Fatalf("cast: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if got := effectstest.EffectivePower(t, g, host); got != 2+tc.bonus {
				t.Errorf("power %d, want %d", got, 2+tc.bonus)
			}
			if got := effectstest.EffectiveToughness(t, g, host); got != 2+tc.bonus {
				t.Errorf("toughness %d, want %d", got, 2+tc.bonus)
			}
			effectstest.RunCleanup(t, g)
			effectstest.DiscardIfOwed(t, g)
			if got := effectstest.EffectivePower(t, g, host); got != 2 {
				t.Errorf("after the turn power %d, want 2", got)
			}
		})
	}
}

// --- Nihilistic Glee --------------------------------------------------------

func TestD072NihilisticGleeDrainsForADiscard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	glee := effectstest.B12Push(g, me.ID, "Nihilistic Glee", "Enchantment", d072Glee, 0, 0)
	pitch := effectstest.HandCardForTest(me, "Pitch", "Instant", "")
	life, oppLife := me.Life, opp.Life
	effectstest.FloatForTest(g, me, "CCB")
	effectstest.B16Activate(t, g, me.ID, glee, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}, DiscardIDs: []uuid.UUID{pitch}})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != oppLife-1 || me.Life != life+1 {
		t.Errorf("life me %d opp %d, want %d and %d", me.Life, opp.Life, life+1, oppLife-1)
	}
	if !me.Graveyard.Contains(pitch) {
		t.Error("the card was not discarded")
	}
}

func TestD072NihilisticGleeHellbentDrawNeedsAnEmptyHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	glee := effectstest.B12Push(g, me.ID, "Nihilistic Glee", "Enchantment", d072Glee, 0, 0)
	effectstest.StockLibraryFor(g, me, 5)
	me.Hand.Cards = nil
	keep := effectstest.HandCardForTest(me, "Keep", "Instant", "")
	effectstest.FloatForTest(g, me, "C")
	if err := g.ActivateCatalogAbility(me.ID, glee, 1, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("the hellbent row activated with a card in hand")
	}
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	_ = keep
	life := me.Life
	if err := g.ActivateCatalogAbility(me.ID, glee, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("hellbent activation: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 1 {
		t.Errorf("hand %d, want 1 drawn card", me.Hand.Size())
	}
	if me.Life != life-2 {
		t.Errorf("life %d, want %d (2 paid)", me.Life, life-2)
	}
}

// --- Lyzolda ----------------------------------------------------------------

func TestD072LyzoldaRedDamagesBlackDraws(t *testing.T) {
	for _, tc := range []struct {
		name         string
		colors       []string
		damage, draw bool
	}{
		{"red", []string{"R"}, true, false},
		{"black", []string{"B"}, false, true},
		{"red and black", []string{"B", "R"}, true, true},
		{"green", []string{"G"}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me := g.Seats[g.Turn.ActiveSeat]
			opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			lyz := effectstest.B12Push(g, me.ID, "Lyzolda, the Blood Witch", "Legendary Creature — Human Cleric", d072Lyzolda, 3, 1)
			fodder := effectstest.B31Push(g, me.ID, "Fodder", "Creature — Test", "", "{1}", 1, 1, tc.colors...)
			effectstest.StockLibraryFor(g, me, 5)
			hand, oppLife := me.Hand.Size(), opp.Life
			effectstest.FloatForTest(g, me, "CC")
			effectstest.B16Activate(t, g, me.ID, lyz, 0, game.ActivateAbilityParams{
				SacrificeIDs: []uuid.UUID{fodder}, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}})
			effectstest.PassPriorityAroundTable(t, g)
			if got := oppLife - opp.Life; (got == 2) != tc.damage || (got != 0 && got != 2) {
				t.Errorf("damage %d, want damage=%v", got, tc.damage)
			}
			if got := me.Hand.Size() - hand; (got == 1) != tc.draw {
				t.Errorf("drew %d, want draw=%v", got, tc.draw)
			}
			if g.Battlefield.Contains(fodder) {
				t.Error("the creature was not sacrificed")
			}
		})
	}
}

// --- Nettling Curse ---------------------------------------------------------

func TestD072NettlingCurseCostsThreeLifeForEachAttack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	atk := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := effectstest.PushVanillaCreature(g, atk.ID, "Bear", 2, 2)
	curse := effectstest.B12Push(g, opp.ID, "Nettling Curse", "Enchantment — Aura", d072Nettling, 0, 0)
	g.WithWriteLock(func() {
		if c := effectstest.FindBattlefieldCardForTest(g, curse); c != nil {
			c.AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: bear}
		}
	})
	life := atk.Life
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if atk.Life != life-3 {
		t.Errorf("the enchanted creature's controller has %d life, want %d", atk.Life, life-3)
	}
}

func TestD072NettlingCurseForcesTheEnchantedCreatureToAttack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	atk := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := effectstest.PushVanillaCreature(g, atk.ID, "Bear", 2, 2)
	curse := effectstest.B12Push(g, opp.ID, "Nettling Curse", "Enchantment — Aura", d072Nettling, 0, 0)
	g.WithWriteLock(func() {
		if c := effectstest.FindBattlefieldCardForTest(g, curse); c != nil {
			c.AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: bear}
		}
	})
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, opp, "CR")
	if err := g.ActivateCatalogAbility(opp.ID, curse, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	// Declaring no attackers is refused: the creature must attack if able.
	if _, err := g.DeclareAttackers(nil); err == nil {
		t.Error("the enchanted creature was allowed to skip the attack")
	}
}

// --- Jagged Poppet ----------------------------------------------------------

func TestD072JaggedPoppetDiscardsThatManyWhenDamaged(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	poppet := effectstest.B12Push(g, me.ID, "Jagged Poppet", "Creature — Ogre Warrior", d072Poppet, 3, 4)
	me.Hand.Cards = nil
	a := effectstest.HandCardForTest(me, "A", "Instant", "")
	b := effectstest.HandCardForTest(me, "B", "Instant", "")
	effectstest.HandCardForTest(me, "C", "Instant", "")
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(uuid.Nil, poppet, 2) })
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, me.ID, a, b)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 1 || !me.Graveyard.Contains(a) || !me.Graveyard.Contains(b) {
		t.Errorf("hand %d: want exactly the two chosen cards discarded", me.Hand.Size())
	}
}

func TestD072JaggedPoppetHellbentCombatDamageMakesThemDiscard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	poppet := effectstest.B12Push(g, me.ID, "Jagged Poppet", "Creature — Ogre Warrior", d072Poppet, 3, 4)
	me.Hand.Cards = nil
	opp.Hand.Cards = nil
	var cards []uuid.UUID
	for _, n := range []string{"A", "B", "C", "D", "E"} {
		cards = append(cards, effectstest.HandCardForTest(opp, n, "Instant", ""))
	}
	effectstest.AttackWith(t, g, opp.ID, poppet)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, opp.ID, cards[:3]...)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Size() != 2 {
		t.Errorf("opponent hand %d, want 2 (three discarded for 3 damage)", opp.Hand.Size())
	}
}

func TestD072JaggedPoppetNoHellbentWithACardInHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	poppet := effectstest.B12Push(g, me.ID, "Jagged Poppet", "Creature — Ogre Warrior", d072Poppet, 3, 4)
	me.Hand.Cards = nil
	effectstest.HandCardForTest(me, "Held", "Instant", "")
	opp.Hand.Cards = nil
	effectstest.HandCardForTest(opp, "A", "Instant", "")
	effectstest.AttackWith(t, g, opp.ID, poppet)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.DiscardChoiceFor(g, opp.ID) != nil || opp.Hand.Size() != 1 {
		t.Error("the hellbent trigger worked with a card in hand")
	}
}

// --- Kindle the Carnage -----------------------------------------------------

func TestD072KindleTheCarnageDamagesEachCreatureForTheDiscardedManaValueAndMayRepeat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	small := effectstest.B12Creature(g, opp.ID, "Small", "Creature — Test", 2, 2)
	big := effectstest.B12Creature(g, opp.ID, "Big", "Creature — Test", 5, 5)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Test", 1, 1)
	me.Hand.Cards = nil
	two := effectstest.HandCardOf(g, me, "Two", "Sorcery", "{1}{R}", "")
	effectstest.FloatForTest(g, me, "CRR")
	id := effectstest.HandCardOf(g, me, "Kindle the Carnage", "Sorcery", "{1}{R}{R}", d072Kindle)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(two) {
		t.Fatal("the random discard did not happen")
	}
	// The offer to repeat comes after the damage; declining ends the loop.
	effectstest.AnswerConfirmFor(t, g, me, false)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if g.Battlefield.Contains(small) || g.Battlefield.Contains(mine) {
		t.Error("a creature with toughness at most 2 survived 2 damage")
	}
	if !g.Battlefield.Contains(big) {
		t.Error("the 5/5 died to 2 damage")
	}
}

func TestD072KindleTheCarnageRepeatsWhileYouSayYes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	big := effectstest.B12Creature(g, opp.ID, "Big", "Creature — Test", 5, 5)
	me.Hand.Cards = nil
	a := effectstest.HandCardOf(g, me, "Two", "Sorcery", "{1}{R}", "")
	b := effectstest.HandCardOf(g, me, "Three", "Sorcery", "{2}{R}", "")
	effectstest.FloatForTest(g, me, "CRR")
	id := effectstest.HandCardOf(g, me, "Kindle the Carnage", "Sorcery", "{1}{R}{R}", d072Kindle)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerConfirmFor(t, g, me, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(a) || !me.Graveyard.Contains(b) {
		t.Fatal("the second pass did not discard the other card")
	}
	if me.Hand.Size() != 0 {
		t.Errorf("hand %d, want 0", me.Hand.Size())
	}
	effectstest.AnswerConfirmFor(t, g, me, false)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if g.Battlefield.Contains(big) {
		t.Error("the 5/5 survived 2 plus 3 damage")
	}
}

// --- Momir Vig --------------------------------------------------------------

func TestD072MomirVigBlueCreatureRevealsAndTakesACreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "Momir Vig, Simic Visionary", "Legendary Creature — Elf Wizard", d072Momir, 2, 2)
	top := effectstest.SeedLibraryTop(me, "Top Bear", "Creature — Bear", "")
	hand := me.Hand.Size()
	effectstest.DftABCast(t, g, me, game.Card{Name: "Blue Guy", TypeLine: "Creature — Wizard", Colors: []string{"U"}, Power: 1, Toughness: 1})
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(top) {
		t.Error("the revealed creature card was not put into hand")
	}
	_ = hand
	// A non-creature top card stays.
	nc := effectstest.SeedLibraryTop(me, "Top Spell", "Sorcery", "")
	effectstest.DftABCast(t, g, me, game.Card{Name: "Blue Guy 2", TypeLine: "Creature — Wizard", Colors: []string{"U"}, Power: 1, Toughness: 1})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Contains(nc) {
		t.Error("a noncreature card was put into hand")
	}
}

func TestD072MomirVigGreenCreatureOffersATutorToTheTop(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "Momir Vig, Simic Visionary", "Legendary Creature — Elf Wizard", d072Momir, 2, 2)
	want := effectstest.SeedLibraryTop(me, "Wanted Wurm", "Creature — Wurm", "")
	effectstest.SeedLibraryTop(me, "Spell On Top", "Sorcery", "")
	effectstest.DftABCast(t, g, me, game.Card{Name: "Green Guy", TypeLine: "Creature — Elf", Colors: []string{"G"}, Power: 1, Toughness: 1})
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchByID(t, g, me.ID, want)
	effectstest.PassPriorityAroundTable(t, g)
	n := len(me.Library.Cards)
	if n == 0 || me.Library.Cards[n-1].InstanceID != want {
		t.Error("the chosen creature card is not on top of the library")
	}
}

// --- Isperia ----------------------------------------------------------------

func TestD072IsperiaFindsAFlyingCreatureWhenTheNamedCardIsRevealed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	isperia := effectstest.TypedCreature(g, me.ID, "Isperia the Inscrutable", "Legendary Creature — Sphinx", d072Isperia, 3, 6, "flying")
	opp.Hand.Cards = nil
	effectstest.HandCardOf(g, opp, "Island", "Basic Land — Island", "", "")
	flyer := effectstest.SeedLibraryTop(me, "Sky Whale", "Creature — Whale", "")
	g.WithWriteLock(func() {
		for i := range me.Library.Cards {
			if me.Library.Cards[i].InstanceID == flyer {
				me.Library.Cards[i].Keywords = []string{"flying"}
			}
		}
	})
	effectstest.AttackWith(t, g, opp.ID, isperia)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.ActNameFor(t, g, me.ID, "Island")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchByID(t, g, me.ID, flyer)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(flyer) {
		t.Error("the flying creature card was not put into hand")
	}
}

func TestD072IsperiaDoesNothingWhenTheNameIsNotInTheHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	isperia := effectstest.TypedCreature(g, me.ID, "Isperia the Inscrutable", "Legendary Creature — Sphinx", d072Isperia, 3, 6, "flying")
	opp.Hand.Cards = nil
	effectstest.HandCardOf(g, opp, "Island", "Basic Land — Island", "", "")
	effectstest.AttackWith(t, g, opp.ID, isperia)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.ActNameFor(t, g, me.ID, "Mountain")
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.SearchChoiceFor(g, me.ID) != nil {
		t.Error("a search was offered although the named card was not in the hand")
	}
}

// --- Muse Vessel ------------------------------------------------------------

func TestD072MuseVesselExilesACardAndLetsYouPlayItThisTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	vessel := effectstest.B12Push(g, me.ID, "Muse Vessel", "Artifact", d072Muse, 0, 0)
	opp.Hand.Cards = nil
	land := effectstest.HandCardOf(g, opp, "Their Forest", "Basic Land — Forest", "", "")
	effectstest.FloatForTest(g, me, "CCC")
	effectstest.B16Activate(t, g, me.ID, vessel, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, opp.ID, land)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(land) {
		t.Fatal("the card was not exiled")
	}
	effectstest.FloatForTest(g, me, "C")
	effectstest.B16Activate(t, g, me.ID, vessel, 1, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, land)
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.CastSpell(me.ID, land, game.CastSpellParams{FromZone: "exile"}); err != nil {
		t.Fatalf("playing the exiled land: %v", err)
	}
	if !g.Battlefield.Contains(land) {
		t.Error("the land did not enter")
	}
}

func TestD072MuseVesselFirstAbilityIsSorcerySpeed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	vessel := effectstest.B12Push(g, me.ID, "Muse Vessel", "Artifact", d072Muse, 0, 0)
	effectstest.AdvanceTo(t, g, game.StepUpkeep)
	effectstest.FloatForTest(g, me, "CCC")
	if err := g.ActivateCatalogAbility(me.ID, vessel, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err == nil {
		t.Error("activated outside a main phase")
	}
}
