package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ons_gap_d049_cards_test.go — Onslaught, GAP5 batch d049 (#5610, S82).

const (
	d049BiologistOracle     = "fe378f26-5c80-4548-8127-10724ac0c452"
	d049ChronologistOracle  = "e1c6e606-c4e4-4067-8cb9-46753785dfeb"
	d049EntrancerOracle     = "d0bf59a2-347c-4c3e-85cf-b27a2af77192"
	d049ReplicatorOracle    = "f526ce8a-27f5-4785-aed3-944b080c9c1a"
	d049ShapeshifterOracle  = "49f292ab-0533-436b-a309-8bc795b66e5c"
	d049ReanimatorOracle    = "de7f1725-833c-4784-94b1-7a33e36aec94"
	d049RummagingOracle     = "99002f0c-762b-4714-afe3-5b011350aefd"
	d049RunWildOracle       = "91d69d6a-3832-4d20-a02b-1e83c08ac723"
	d049SageAvenOracle      = "f57c6bfb-8dd4-429d-8ced-65145e2f7adb"
	d049EntrancerStealLabel = "Riptide Entrancer"
)

func TestD049CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d049BiologistOracle:    "Riptide Biologist",
		d049ChronologistOracle: "Riptide Chronologist",
		d049EntrancerOracle:    "Riptide Entrancer",
		d049ReplicatorOracle:   "Riptide Replicator",
		d049ShapeshifterOracle: "Riptide Shapeshifter",
		d049ReanimatorOracle:   "Rotlung Reanimator",
		d049RummagingOracle:    "Rummaging Wizard",
		d049RunWildOracle:      "Run Wild",
		d049RiskyMoveOracle:    "Risky Move",
		d049SageAvenOracle:     "Sage Aven",
	} {
		def, ok := effects.Lookup(oracle)
		if !ok || def.Name != name || def.Completeness != effects.CompletenessFull || len(def.Caveats) != 0 {
			t.Errorf("%s: %+v, %v", name, def, ok)
		}
	}
}

func TestD049MorphCostsAreThePrintedOnes(t *testing.T) {
	for _, tc := range []struct{ name, oracle, faceUp string }{
		{"Riptide Biologist", d049BiologistOracle, "{2}{U}"},
		{"Riptide Entrancer", d049EntrancerOracle, "{U}{U}"},
	} {
		ac := game.AlternativeCostByKey(tc.oracle, "morph")
		if ac == nil || ac.FaceDown == nil || ac.ManaCost != effects.MorphCastCost || ac.FaceDown.FaceUpCost != tc.faceUp {
			t.Errorf("%s morph = %+v", tc.name, ac)
		}
	}
}

func TestD049RiptideBiologistHasProtectionFromBeasts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.B12Push(g, me.ID, "Riptide Biologist", "Creature — Human Wizard", d049BiologistOracle, 1, 2)
	c := effectstest.LayeredCard(t, g, id)
	if !game.HasKeyword(&c, "protection from Beasts") {
		t.Fatalf("keywords = %v", c.Keywords)
	}
}

func TestD049SageAvenLooksAtTheTopFour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.SeedLibrary(me, "A", "B", "C", "D", "E")
	effectstest.CastCatalogSpell(t, g, "Sage Aven", "Creature — Bird Wizard", d049SageAvenOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LookAtTopChoiceFor(g, me.ID)
	if c == nil || len(c.ScryCards) != 4 {
		t.Fatalf("look-at prompt = %+v, want four cards", c)
	}
	reordered := []uuid.UUID{c.ScryCards[3], c.ScryCards[0], c.ScryCards[1], c.ScryCards[2]}
	if err := g.ResolveLookAtTop(c.ID, me.ID, reordered); err != nil {
		t.Fatalf("ResolveLookAtTop: %v", err)
	}
	if got := effectstest.LibraryTopNames(me, 2); got[0] != "D" || got[1] != "A" {
		t.Errorf("library top is %v, want D then A", got)
	}
}

func TestD049RummagingWizardSurveilsOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.SeedLibrary(me, "A", "B", "C")
	wiz := effectstest.B12Push(g, me.ID, "Rummaging Wizard", "Creature — Human Wizard", d049RummagingOracle, 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, wiz, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated with no mana")
	}
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{U}{C}{C}"); err != nil {
		t.Fatal(err)
	}
	if err := g.ActivateCatalogAbility(me.ID, wiz, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.EoeQZSurveil(t, g, me.ID, 1)
	if err := g.ResolveSurveil(c.ID, me.ID, c.ScryCards, nil); err != nil {
		t.Fatalf("ResolveSurveil: %v", err)
	}
	if !me.Graveyard.Contains(c.ScryCards[0]) {
		t.Error("the surveilled card did not reach the graveyard")
	}
}

func TestD049RotlungReanimatorMakesAZombieWhenAnyClericDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	rot := effectstest.B12Push(g, me.ID, "Rotlung Reanimator", "Creature — Zombie Cleric", d049ReanimatorOracle, 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Cleric", "Creature — Human Cleric", 1, 1)
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	kill := func(id uuid.UUID) {
		g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(id) })
		effectstest.PassPriorityAroundTable(t, g)
		g.RunStateChecksForTest()
	}
	kill(bear)
	if n, _ := effectstest.B14Tokens(g, me.ID, "Zombie"); n != 0 {
		t.Fatalf("a Bear dying made %d Zombies", n)
	}
	kill(theirs)
	n, z := effectstest.B14Tokens(g, me.ID, "Zombie")
	if n != 1 || z.Power != 2 || z.Toughness != 2 {
		t.Fatalf("an opposing Cleric dying: %d Zombies, %+v", n, z)
	}
	kill(rot)
	if n, _ := effectstest.B14Tokens(g, me.ID, "Zombie"); n != 2 {
		t.Fatalf("the Reanimator's own death: %d Zombies, want 2", n)
	}
}

func TestD049RiptideChronologistUntapsEveryCreatureOfTheChosenType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	chron := effectstest.B12Push(g, me.ID, "Riptide Chronologist", "Creature — Human Wizard", d049ChronologistOracle, 1, 3)
	ownElf := effectstest.B12Creature(g, me.ID, "Own Elf", "Creature — Elf", 1, 1)
	theirElf := effectstest.B12Creature(g, opp.ID, "Their Elf", "Creature — Elf", 1, 1)
	ogre := effectstest.B12Creature(g, opp.ID, "Their Ogre", "Creature — Ogre", 1, 1)
	effectstest.TapForTest(t, g, ownElf, theirElf, ogre)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{U}"); err != nil {
		t.Fatal(err)
	}
	if err := g.ActivateCatalogAbility(me.ID, chron, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if effectstest.FindBattlefieldCardForTest(g, chron) != nil {
		t.Fatal("the Chronologist was not sacrificed as a cost")
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerCreatureType(t, g, me.ID, "Elf")
	if c := effectstest.FindBattlefieldCardForTest(g, ownElf); c == nil || c.Tapped {
		t.Error("our Elf stayed tapped")
	}
	if c := effectstest.FindBattlefieldCardForTest(g, theirElf); c == nil || c.Tapped {
		t.Error("their Elf stayed tapped")
	}
	if c := effectstest.FindBattlefieldCardForTest(g, ogre); c == nil || !c.Tapped {
		t.Error("the Ogre untapped")
	}
}

func TestD049RiptideEntrancerMaySacrificeToStealTheirCreature(t *testing.T) {
	for _, yes := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		other := g.Seats[2]
		ent := effectstest.B12Push(g, me.ID, d049EntrancerStealLabel, "Creature — Human Wizard", d049EntrancerOracle, 1, 1)
		victim := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 4, 4)
		elsewhere := effectstest.B12Creature(g, other.ID, "Elsewhere", "Creature — Ogre", 4, 4)
		effectstest.BrAttack(t, g, ent)
		effectstest.AdvanceTo(t, g, game.StepCombatDamage)
		effectstest.B04WaitForPick(t, g, me.ID)
		p := effectstest.LatestPickTarget(g, me.ID)
		if p == nil || effectstest.HasID(p.PickTargetCards, elsewhere) || !effectstest.HasID(p.PickTargetCards, victim) {
			t.Fatalf("pick offered %+v: only the damaged player's creatures", p)
		}
		effectstest.PickCard(t, g, me.ID, victim)
		effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, yes)
		effectstest.PassPriorityAroundTable(t, g)
		g.RunStateChecksForTest()
		v := effectstest.FindBattlefieldCardForTest(g, victim)
		if v == nil {
			t.Fatalf("yes=%v: the victim left the battlefield", yes)
		}
		if stolen := v.Controller == me.ID; stolen != yes {
			t.Errorf("yes=%v: stolen=%v", yes, stolen)
		}
		if (effectstest.FindBattlefieldCardForTest(g, ent) == nil) != yes {
			t.Errorf("yes=%v: the Entrancer's presence is wrong", yes)
		}
		if e := effectstest.FindBattlefieldCardForTest(g, elsewhere); e == nil || e.Controller != other.ID {
			t.Error("another player's creature was touched")
		}
	}
}

func TestD049RiptideReplicatorMakesAnXXTokenOfTheChosenColorAndType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	rep := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Riptide Replicator", TypeLine: "Artifact", OracleID: d049ReplicatorOracle,
		Owner: me.ID, Controller: me.ID,
	})
	g.WithWriteLock(func() {
		g.QueueColorChoiceForEffect(me.ID, rep, "Riptide Replicator", nil, game.ColorForBenefit)
	})
	effectstest.AnswerColor(t, g, me.ID, "G")
	var choice uuid.UUID
	g.WithWriteLock(func() { choice = g.QueueCreatureTypeChoiceForEffect(me.ID, rep, "Riptide Replicator") })
	if err := g.ResolveCreatureTypeChoice(choice, me.ID, "Elf"); err != nil {
		t.Fatal(err)
	}
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(rep, game.CounterCharge, 3); err != nil {
			t.Fatal(err)
		}
	})
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{C}{C}{C}{C}"); err != nil {
		t.Fatal(err)
	}
	if err := g.ActivateCatalogAbility(me.ID, rep, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	n, tok := effectstest.B14Tokens(g, me.ID, "Elf")
	if n != 1 || tok.Power != 3 || tok.Toughness != 3 || len(tok.Colors) != 1 || tok.Colors[0] != "G" || !tok.HasSubtype("Elf") {
		t.Fatalf("token: %d, %+v", n, tok)
	}
}

func TestD049RiptideShapeshifterFindsACreatureOfTheChosenType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	shape := effectstest.B12Push(g, me.ID, "Riptide Shapeshifter", "Creature — Shapeshifter", d049ShapeshifterOracle, 3, 3)
	effectstest.SeedLibrary(me, "Filler A", "Filler B")
	elf := effectstest.SeedLibraryTop(me, "Library Elf", "Creature — Elf", "{G}")
	ogre := effectstest.SeedLibraryTop(me, "Library Ogre", "Creature — Ogre", "{2}")
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{U}{U}{C}{C}"); err != nil {
		t.Fatal(err)
	}
	if err := g.ActivateCatalogAbility(me.ID, shape, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerCreatureType(t, g, me.ID, "Elf")
	if effectstest.FindBattlefieldCardForTest(g, elf) == nil {
		t.Fatal("the Elf did not enter")
	}
	if effectstest.FindBattlefieldCardForTest(g, ogre) != nil || !me.Library.Contains(ogre) {
		t.Fatal("the revealed Ogre should be shuffled back into the library")
	}
}

func TestD049RunWildGrantsTrampleAndRegeneration(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Run Wild", "Instant", d049RunWildOracle, effectstest.CardTarget(bear))
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LayeredCard(t, g, bear)
	if !game.HasKeyword(&c, "trample") {
		t.Fatalf("no trample: %v", c.Keywords)
	}
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{G}"); err != nil {
		t.Fatal(err)
	}
	if err := g.ActivateCatalogAbility(me.ID, bear, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("regeneration: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(bear) })
	if !g.Battlefield.Contains(bear) {
		t.Error("the regenerated Bear was destroyed")
	}
}

const d049RiskyMoveOracle = "1a4c03ab-519a-4840-893a-769dfc5cf161"

// Gaining control of Risky Move from another player asks for a creature and
// an opponent, then a coin call; a lost flip hands that creature to that
// opponent (CR 613.1b). Both outcomes are seen over fresh tables.
func TestD049RiskyMoveFlipsForTheChosenCreature(t *testing.T) {
	sawKeep, sawLose := false, false
	for i := 0; i < 80 && !(sawKeep && sawLose); i++ {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		move := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Risky Move", TypeLine: "Enchantment", OracleID: d049RiskyMoveOracle,
			Owner: opp.ID, Controller: opp.ID,
		})
		mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
		spare := effectstest.B12Creature(g, me.ID, "Spare", "Creature — Bear", 2, 2)
		g.WithWriteLock(func() {
			g.GainControlForEffect(uuid.Nil, move, me.ID, game.IndefiniteDuration(), "test: gain control of Risky Move")
		})
		g.RunStateChecksForTest()
		effectstest.PassPriorityAroundTable(t, g)
		pick := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID)
		if pick == nil {
			t.Fatal("no creature choice after gaining control of Risky Move")
		}
		if err := g.ResolveOwnPermanents(pick.ID, me.ID, []uuid.UUID{mine}); err != nil {
			t.Fatal(err)
		}
		effectstest.AnswerChoosePlayer(t, g, me.ID, opp)
		ask := effectstest.LatestChoiceOfKind(g, game.PendingChoiceCoinCall)
		if ask == nil {
			t.Fatal("no coin call was asked")
		}
		flips := len(effectstest.RandomEvents(g, game.EventFlipCoin))
		if err := g.ResolveCoinCall(ask.ID, me.ID, "heads"); err != nil {
			t.Fatalf("ResolveCoinCall: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		evs := effectstest.RandomEvents(g, game.EventFlipCoin)
		if len(evs) != flips+1 {
			t.Fatalf("%d coins flipped, want 1", len(evs)-flips)
		}
		won := evs[len(evs)-1].Won
		m := effectstest.FindBattlefieldCardForTest(g, mine)
		s := effectstest.FindBattlefieldCardForTest(g, spare)
		if m == nil || s == nil || s.Controller != me.ID {
			t.Fatal("a creature other than the chosen one moved")
		}
		if won {
			sawKeep = true
			if m.Controller != me.ID {
				t.Fatal("won the flip but lost the creature")
			}
		} else {
			sawLose = true
			if m.Controller != opp.ID {
				t.Fatal("lost the flip but kept the creature")
			}
		}
	}
	if !sawKeep || !sawLose {
		t.Fatalf("outcomes seen: keep=%v lose=%v", sawKeep, sawLose)
	}
}

// At the beginning of each player's upkeep, that player gains control of
// Risky Move: it passes to whoever's turn comes next (not only to its
// controller), and that hand-off is a control change from another player.
func TestD049RiskyMovePassesToTheNextPlayerAtTheirUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	start := g.Seats[g.Turn.ActiveSeat]
	move := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Risky Move", TypeLine: "Enchantment", OracleID: d049RiskyMoveOracle,
		Owner: start.ID, Controller: start.ID,
	})
	for i := 0; i < 60; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		g.RunStateChecksForTest()
		if g.Turn.Step == game.StepUpkeep && g.Seats[g.Turn.ActiveSeat].ID != start.ID {
			break
		}
	}
	active := g.Seats[g.Turn.ActiveSeat].ID
	if active == start.ID {
		t.Skip("never reached another player's upkeep")
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if c := effectstest.LayeredCard(t, g, move); c.Controller != active {
		t.Fatalf("Risky Move is controlled by %v, want the active player %v", c.Controller, active)
	}
}
