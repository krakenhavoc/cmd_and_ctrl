package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b893_cards_test.go — Arabian Nights, played from the real catalog entries
// (S82 OLD batch 893, #5641).

const (
	b893ErgRaidersOracle = "7feba745-7d27-4225-bc9d-9b7a8692872d"
	b893OgressOracle     = "a57d4a9d-4ac5-4a68-adb9-a73754034d7c"
	b893AbuJafarOracle   = "a2404d88-0621-49ae-9908-052c23a96ac6"
	b893JihadOracle      = "b18b9869-8490-4875-a5bb-484c3299f2c5"
	b893SandalsOracle    = "ff77074f-48ef-4c01-8ede-4e9be3e483f4"
	b893GhoulOracle      = "cb558dda-0c05-426d-aedc-bc07cc54db76"
	b893CycloneOracle    = "fc9e82b2-f148-431b-9312-97b7101cffe4"
	b893MountainOracle   = "5c28fc22-7da6-4f15-b02b-6ff10981466c"
	b893AladdinOracle    = "9a410f83-ed92-4b55-834a-c7cec8f5d1e2"
	b893BottleOracle     = "f32d19d6-8ac1-4744-b2c2-5c9d4cd0da70"
)

func TestS82OldB893CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		b893ErgRaidersOracle: "Erg Raiders",
		b893OgressOracle:     "Hasran Ogress",
		b893AbuJafarOracle:   "Abu Ja'far",
		b893JihadOracle:      "Jihad",
		b893SandalsOracle:    "Sandals of Abdallah",
		b893GhoulOracle:      "Khabál Ghoul",
		b893CycloneOracle:    "Cyclone",
		b893MountainOracle:   "Magnetic Mountain",
		b893AladdinOracle:    "Aladdin",
		b893BottleOracle:     "Bottle of Suleiman",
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

func TestHasranOgressHurtsItsControllerUnlessTheyPay(t *testing.T) {
	for _, pay := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		ogress := effectstest.PushCatalogPermanent(g, me.ID, "Hasran Ogress", "Creature — Ogre", b893OgressOracle, false)
		life := me.Life
		effectstest.Pr7bAttack(t, g, opp.ID, ogress)
		if pay {
			effectstest.FloatForTest(g, me, "CC")
		}
		effectstest.AnswerPayUnless(t, g, me.ID, pay)
		effectstest.PassPriorityAroundTable(t, g)
		want := life
		if !pay {
			want = life - 3
		}
		if me.Life != want {
			t.Errorf("pay=%v: life %d, want %d", pay, me.Life, want)
		}
	}
}

func TestErgRaidersHurtsItsControllerAtEndStepOnlyIfItDidNotAttack(t *testing.T) {
	// Idle on the board since the last turn: 2 damage.
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Erg Raiders", "Creature — Human Warrior", b893ErgRaidersOracle, false)
	life := me.Life
	effectstest.AdvanceToEndStepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-2 {
		t.Errorf("an idle Raiders: life %d -> %d, want 2 damage", life, me.Life)
	}

	// It attacked: nothing.
	g = effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	raiders := effectstest.PushCatalogPermanent(g, me.ID, "Erg Raiders", "Creature — Human Warrior", b893ErgRaidersOracle, false)
	life = me.Life
	effectstest.Pr7bAttack(t, g, opp.ID, raiders)
	effectstest.AdvanceToEndStepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life {
		t.Errorf("an attacking Raiders: life %d -> %d, want no damage", life, me.Life)
	}

	// It came under my control this turn: nothing.
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Erg Raiders", "Creature — Human Warrior", b893ErgRaidersOracle, true)
	life = me.Life
	effectstest.AdvanceToEndStepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life {
		t.Errorf("a new Raiders: life %d -> %d, want no damage", life, me.Life)
	}

	// It is not "your end step" when an opponent's turn ends.
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[0]
	effectstest.AdvanceToMainOf(t, g, 1)
	effectstest.PushCatalogPermanent(g, me.ID, "Erg Raiders", "Creature — Human Warrior", b893ErgRaidersOracle, false)
	life = me.Life
	effectstest.AdvanceToEndStepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life {
		t.Errorf("on an opponent's end step: life %d -> %d, want no damage", life, me.Life)
	}
}

func TestKhabalGhoulGrowsByTheCreaturesThatDiedAtEachEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	ghoul := effectstest.PushCatalogPermanent(g, me.ID, "Khabál Ghoul", "Creature — Zombie", b893GhoulOracle, false)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	bear2 := effectstest.B12Creature(g, me.ID, "Bear 2", "Creature — Bear", 2, 2)
	effectstest.KillCreature(t, g, opp.ID, bear)
	effectstest.KillCreature(t, g, me.ID, bear2)
	effectstest.AdvanceToEndStepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, ghoul); p != 3 || tough != 3 {
		t.Errorf("the Ghoul is %d/%d after two creatures died, want 3/3", p, tough)
	}
}

func TestKhabalGhoulPutsNothingOnWhenNothingDied(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ghoul := effectstest.PushCatalogPermanent(g, me.ID, "Khabál Ghoul", "Creature — Zombie", b893GhoulOracle, false)
	effectstest.AdvanceToEndStepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, ghoul); c.Counters[game.CounterPlusOne] != 0 {
		t.Errorf("the Ghoul has %d counters, want none", c.Counters[game.CounterPlusOne])
	}
}

func TestAbuJafarDestroysTheCreaturesItWasBlocking(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	// A 2/2 attacks into Abu Ja'far (0/1), which blocks, dies and takes it along.
	bear := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	jafar := effectstest.PushCatalogPermanent(g, opp.ID, "Abu Ja'far", "Creature — Human", b893AbuJafarOracle, false)
	other := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Bystander", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	effectstest.Pr7bAttack(t, g, opp.ID, bear)
	effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{jafar: bear})
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(jafar) {
		t.Fatal("Abu Ja'far survived 2 damage")
	}
	if g.Battlefield.Contains(bear) {
		t.Error("the creature Abu Ja'far was blocking is still on the battlefield")
	}
	if !g.Battlefield.Contains(other) {
		t.Error("a creature that was not in combat was destroyed")
	}
}

func TestAbuJafarDestroysTheCreaturesBlockingIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	jafar := effectstest.PushCatalogPermanent(g, me.ID, "Abu Ja'far", "Creature — Human", b893AbuJafarOracle, false)
	blocker := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Wall", TypeLine: "Creature — Wall", Power: 1, Toughness: 4})
	effectstest.Pr7bAttack(t, g, opp.ID, jafar)
	effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{blocker: jafar})
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(jafar) {
		t.Fatal("Abu Ja'far survived 1 damage")
	}
	if g.Battlefield.Contains(blocker) {
		t.Error("the creature blocking Abu Ja'far is still on the battlefield")
	}
}

func TestBottleOfSuleimanMakesADjinnOnAWinAndHurtsOnALoss(t *testing.T) {
	won, lost := 0, 0
	for table := 0; table < 40 && (won == 0 || lost == 0); table++ {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		bottle := effectstest.PushCatalogPermanent(g, me.ID, "Bottle of Suleiman", "Artifact", b893BottleOracle, false)
		life := me.Life
		effectstest.FloatForTest(g, me, "C")
		if err := g.ActivateCatalogAbility(me.ID, bottle, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		if g.Battlefield.Contains(bottle) {
			t.Fatal("the Bottle was not sacrificed as a cost")
		}
		effectstest.PassPriorityAroundTable(t, g)
		ask := effectstest.LatestChoiceOfKind(g, game.PendingChoiceCoinCall)
		if ask == nil {
			t.Fatal("no coin call was asked")
		}
		if err := g.ResolveCoinCall(ask.ID, me.ID, "heads"); err != nil {
			t.Fatalf("ResolveCoinCall: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		evs := effectstest.RandomEvents(g, game.EventFlipCoin)
		if len(evs) != 1 {
			t.Fatalf("%d coins were flipped, want 1", len(evs))
		}
		djinn := effectstest.BattlefieldIDsNamed(g, "Djinn")
		if evs[0].Won {
			won++
			if len(djinn) != 1 {
				t.Fatalf("a won flip made %d Djinn, want 1", len(djinn))
			}
			if p, tough := effectstest.PtOf(t, g, djinn[0]); p != 5 || tough != 5 {
				t.Errorf("the Djinn is %d/%d, want 5/5", p, tough)
			}
			if !effectstest.HasAbility(effectstest.EffectiveAbilities(t, g, djinn[0]), "flying") {
				t.Error("the Djinn has no flying")
			}
			if me.Life != life {
				t.Errorf("a won flip cost %d life", life-me.Life)
			}
			continue
		}
		lost++
		if len(djinn) != 0 {
			t.Errorf("a lost flip made %d Djinn", len(djinn))
		}
		if me.Life != life-5 {
			t.Errorf("a lost flip: life %d -> %d, want 5 damage", life, me.Life)
		}
	}
	if won == 0 || lost == 0 {
		t.Fatalf("40 tables never showed both faces (won %d, lost %d)", won, lost)
	}
}

func TestAladdinTakesAnArtifactForAsLongAsItsControllerControlsAladdin(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	aladdin := effectstest.PushCatalogPermanent(g, me.ID, "Aladdin", "Creature — Human Rogue", b893AladdinOracle, false)
	rock := effectstest.B12Permanent(g, opp.ID, "Rock", "Artifact")
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.FloatForTest(g, me, "1RR")
	if err := g.ActivateCatalogAbility(me.ID, aladdin, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(bear)}); err == nil {
		t.Fatal("Aladdin targeted a nonartifact creature")
	}
	effectstest.FloatForTest(g, me, "1RR")
	effectstest.B16Activate(t, g, me.ID, aladdin, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(rock)})
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, rock); c.Controller != me.ID {
		t.Fatalf("the artifact is controlled by %v, want me", c.Controller)
	}
	effectstest.KillCreature(t, g, me.ID, aladdin)
	g.RunStateChecksForTest()
	if c, _ := effectstest.BattlefieldCard(g, rock); c.Controller != opp.ID {
		t.Errorf("the artifact is controlled by %v after Aladdin left, want the opponent", c.Controller)
	}
}

func TestSandalsOfAbdallahGrantIslandwalkAndDieWithTheCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	sandals := effectstest.PushCatalogPermanent(g, me.ID, "Sandals of Abdallah", "Artifact", b893SandalsOracle, false)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.FloatForTest(g, me, "CC")
	effectstest.B16Activate(t, g, me.ID, sandals, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasAbility(effectstest.EffectiveAbilities(t, g, bear), "islandwalk") {
		t.Fatal("the creature did not gain islandwalk")
	}
	if !g.Battlefield.Contains(sandals) {
		t.Fatal("the Sandals left before the creature died")
	}
	effectstest.KillCreature(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(sandals) {
		t.Error("the Sandals stayed after the creature died")
	}
}

func TestSandalsOfAbdallahStayWhenAnotherCreatureDiesOrTheTurnEnds(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	sandals := effectstest.PushCatalogPermanent(g, me.ID, "Sandals of Abdallah", "Artifact", b893SandalsOracle, false)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	other := effectstest.B12Creature(g, me.ID, "Other", "Creature — Bear", 2, 2)
	effectstest.FloatForTest(g, me, "CC")
	effectstest.B16Activate(t, g, me.ID, sandals, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.KillCreature(t, g, me.ID, other)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(sandals) {
		t.Fatal("the Sandals were destroyed by another creature's death")
	}
	effectstest.AdvancePastCleanupForTest(t, g)
	effectstest.KillCreature(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(sandals) {
		t.Error("the Sandals were destroyed by a death after the turn ended")
	}
}

// b893Chosen records Jihad's two choices on it, as entering would have.
func b893Chosen(g *game.Game, id uuid.UUID, color string, player uuid.UUID) {
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardByID(g, id)
		c.ChosenColor, c.ChosenPlayer = color, player
	})
	g.BumpLayerVersionForTest()
}

func TestJihadPumpsWhiteCreaturesWhileTheChosenPlayerControlsANontokenPermanentOfTheColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	jihad := effectstest.B12Push(g, me.ID, "Jihad", "Enchantment", b893JihadOracle, 0, 0)
	effectstest.AdvanceToMain(t, g)
	g.RunStateChecksForTest()
	if !g.Battlefield.Contains(jihad) {
		t.Fatal("Jihad was sacrificed before its choices were made")
	}
	// The chosen player controls only a token of the colour: it is sacrificed.
	b893Chosen(g, jihad, "R", opp.ID)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(jihad) {
		t.Fatal("Jihad stayed with the chosen player controlling no red permanent")
	}

	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	jihad = effectstest.B12Push(g, me.ID, "Jihad", "Enchantment", b893JihadOracle, 0, 0)
	white := effectstest.B16Creature(g, me.ID, "Knight", "Creature — Human Knight", 2, 2, "W")
	theirs := effectstest.B16Creature(g, opp.ID, "Soldier", "Creature — Human Soldier", 1, 1, "W")
	green := effectstest.B16Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2, "G")
	effectstest.B16Creature(g, opp.ID, "Goblin", "Creature — Goblin", 1, 1, "R")
	effectstest.AdvanceToMain(t, g)
	b893Chosen(g, jihad, "R", opp.ID)
	g.RunStateChecksForTest()
	for id, want := range map[uuid.UUID][2]int{white: {4, 3}, theirs: {3, 2}, green: {2, 2}} {
		if p, tough := effectstest.PtOf(t, g, id); p != want[0] || tough != want[1] {
			t.Errorf("a creature is %d/%d, want %d/%d", p, tough, want[0], want[1])
		}
	}
	if !g.Battlefield.Contains(jihad) {
		t.Fatal("Jihad left while the chosen player controlled a red permanent")
	}
}

func TestJihadIgnoresATokenOfTheChosenColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	jihad := effectstest.B12Push(g, me.ID, "Jihad", "Enchantment", b893JihadOracle, 0, 0)
	effectstest.AdvanceToMain(t, g)
	effectstest.B16Creature(g, opp.ID, "Goblin", "Token Creature — Goblin", 1, 1, "R")
	b893Chosen(g, jihad, "R", opp.ID)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(jihad) {
		t.Error("Jihad stayed with only a red token on the chosen player's side")
	}
}

func TestCycloneGrowsEachUpkeepAndBlowsOnlyWhenPaid(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	cyclone := effectstest.SeedEnchantment(g, b893CycloneOracle, "Cyclone", "Enchantment", me.ID)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 3, 3)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 1, 1)
	life, oppLife := me.Life, opp.Life
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, cyclone); c.Counters["wind"] != 1 {
		t.Fatalf("the Cyclone has %d wind counters, want 1", c.Counters["wind"])
	}
	effectstest.FloatForTest(g, me, "G")
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-1 || opp.Life != oppLife-1 {
		t.Errorf("life %d / %d, want 1 damage to each player", life-me.Life, oppLife-opp.Life)
	}
	if c, _ := effectstest.BattlefieldCard(g, mine); c.DamageMarked != 1 {
		t.Errorf("my creature has %d damage, want 1", c.DamageMarked)
	}
	if g.Battlefield.Contains(theirs) {
		t.Error("the 1/1 survived 1 damage")
	}
	if !g.Battlefield.Contains(cyclone) {
		t.Fatal("the Cyclone left after being paid for")
	}
}

func TestCycloneIsSacrificedWhenNotPaid(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	cyclone := effectstest.SeedEnchantment(g, b893CycloneOracle, "Cyclone", "Enchantment", me.ID)
	life, oppLife := me.Life, opp.Life
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(cyclone) {
		t.Error("the unpaid Cyclone stayed")
	}
	if me.Life != life || opp.Life != oppLife {
		t.Error("an unpaid Cyclone dealt damage")
	}
}

func TestMagneticMountainKeepsBlueCreaturesTappedUnlessTheirControllerPays(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.SeedEnchantment(g, b893MountainOracle, "Magnetic Mountain", "Enchantment", g.Seats[1].ID)
	blue := effectstest.B16Creature(g, me.ID, "Merfolk", "Creature — Merfolk", 1, 1, "U")
	green := effectstest.B16Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2, "G")
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardByID(g, blue).Tapped = true
		effectstest.FindBattlefieldCardByID(g, green).Tapped = true
	})
	// Seat 0's turn: the untap step ran before the creatures were tapped, so walk a full round.
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	if effectstest.B16Tapped(t, g, blue) != true {
		t.Error("the blue creature untapped during its controller's untap step")
	}
	if effectstest.B16Tapped(t, g, green) {
		t.Error("the green creature stayed tapped")
	}
}
