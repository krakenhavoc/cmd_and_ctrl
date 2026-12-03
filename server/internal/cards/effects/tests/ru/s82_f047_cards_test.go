package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_f047_cards_test.go — gap7 batch f047 (#6479).

const (
	f047IncomingOracle = "35caa378-440d-41a1-8ce4-174bfb7c16ac"
	f047FlockOracle    = "d3bb9cfe-08ec-4c32-846a-2c16b9675e97"
	f047FowlOracle     = "2ef4dfcf-7a53-49bc-aa19-f2796ebac3ae"
	f047ClamOracle     = "0b1fc8da-5fff-40a1-924e-5875c7b948a1"
	f047MineOracle     = "dc9da00f-7624-4926-8d75-fd945f1b8a29"
	f047GerryOracle    = "15232fee-094f-4a6b-9511-c8e2e7a8c520"
	f047HeiferOracle   = "7ccaf9cc-84c3-4617-ae8a-236c5fe5d2dc"
	f047FreeOracle     = "ee0f8b3d-5c40-43e0-9ed7-9963831a1013"
	f047MirrorOracle   = "f0ba392b-fd12-441c-a68b-a53dffe27f7f"
)

func TestF047IncomingEachPlayerPutsMatchingCardsOntoTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	mine := effectstest.SeedLibraryTop(me, "My Elf", "Creature — Elf", "{G}")
	myBolt := effectstest.SeedLibraryTop(me, "My Bolt", "Instant", "{R}")
	theirs := effectstest.SeedLibraryTop(opp, "Their Rock", "Artifact", "{1}")
	effectstest.FloatForTest(g, me, "CCCCGGGG")
	spell := f047CastSorcery(t, g, me, "Incoming!", "{4}{G}{G}{G}{G}", f047IncomingOracle)
	_ = spell
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.TakeSearchPrompts(t, g)
	if !g.Battlefield.Contains(mine) || !g.Battlefield.Contains(theirs) {
		t.Errorf("my Elf on the battlefield = %v, their Rock = %v; want both", g.Battlefield.Contains(mine), g.Battlefield.Contains(theirs))
	}
	if g.Battlefield.Contains(myBolt) {
		t.Error("an instant was put onto the battlefield")
	}
}

func f047CastSorcery(t *testing.T, g *game.Game, me *game.Player, name, cost, oracle string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Sorcery", ManaCost: cost, OracleID: oracle, Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	return id
}

func TestF047FlockOfRabidSheepMakesASheepPerWonFlip(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "CCGG")
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Flock of Rabid Sheep", TypeLine: "Sorcery", ManaCost: "{X}{G}{G}", OracleID: f047FlockOracle, Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, XValue: 2}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	ask := effectstest.LatestChoiceOfKind(g, game.PendingChoiceCoinCall)
	if ask == nil || ask.CoinCount != 2 {
		t.Fatalf("coin call = %+v, want one for two coins", ask)
	}
	before := len(effectstest.RandomEvents(g, game.EventFlipCoin))
	if err := g.ResolveCoinCall(ask.ID, me.ID, "heads"); err != nil {
		t.Fatal(err)
	}
	wins := 0
	for _, e := range effectstest.RandomEvents(g, game.EventFlipCoin)[before:] {
		if e.Won {
			wins++
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.B43TokensNamed(g, me.ID, "Rabid Sheep"); n != wins {
		t.Errorf("%d Rabid Sheep, want %d (one per flip won)", n, wins)
	}
}

func TestF047FowlPlayMakesA1by1BirdWithNoAbilities(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	victim := effectstest.B12Push(g, me.ID, "Dragon", "Creature — Dragon", "", 5, 5)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == victim {
				g.Battlefield.Cards[i].Keywords = []string{"flying"}
			}
		}
	})
	effectstest.FloatForTest(g, me, "CCU")
	aura := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: aura, Name: "Fowl Play", TypeLine: "Enchantment — Aura", ManaCost: "{2}{U}", OracleID: f047FowlOracle, Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, aura, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: victim}}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePower(t, g, victim), effectstest.EffectiveToughness(t, g, victim); p != 1 || tough != 1 {
		t.Errorf("the creature is %d/%d, want 1/1", p, tough)
	}
	lc := effectstest.LayeredCard(t, g, victim)
	if effectstest.EffectiveHasKeyword(&lc, "flying") {
		t.Error("the creature kept flying")
	}
	if lc.HasSubtype("Dragon") || !lc.HasSubtype("Bird") {
		t.Errorf("the creature's subtypes are not just Bird: %q", lc.TypeLine)
	}
}

func TestF047ClambassadorsGivesAPermanentToThePlayerItDamaged(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	clam := effectstest.B12Push(g, me.ID, "Clambassadors", "Creature — Clamfolk", f047ClamOracle, 4, 4)
	rock := effectstest.B12Permanent(g, me.ID, "Rock", "Artifact")
	effectstest.DealCombatDamageToPlayer(g, clam, opp.ID, 4)
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.PendingChoices) == 0 {
		t.Fatal("I was not asked to choose")
	}
	pick := g.PendingChoices[0]
	if err := g.ResolveOwnPermanents(pick.ID, me.ID, []uuid.UUID{rock}); err != nil {
		t.Fatalf("choose: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, rock); c.Controller != opp.ID {
		t.Errorf("Rock is controlled by %v, want the damaged player", c.Controller)
	}
}

func TestF047MineMineMineTakesTheLibrariesAndGivesThemBack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	myLib, oppLib := me.Library.Size(), opp.Library.Size()
	myHand, oppHand := me.Hand.Size(), opp.Hand.Size()
	if myLib == 0 {
		t.Fatal("the test table has no library")
	}
	effectstest.FloatForTest(g, me, "CCCCGG")
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Mine, Mine, Mine!", TypeLine: "Enchantment", ManaCost: "{4}{G}{G}", OracleID: f047MineOracle, Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Library.Size() != 0 || opp.Library.Size() != 0 || me.Hand.Size() != myHand+myLib || opp.Hand.Size() != oppHand+oppLib {
		t.Fatalf("libraries %d/%d hands %d/%d, want empty libraries and the libraries in hand", me.Library.Size(), opp.Library.Size(), me.Hand.Size(), opp.Hand.Size())
	}
	// Drawing from an empty library loses nobody the game.
	g.WithWriteLock(func() { _ = g.DrawNForEffect(opp.ID, 1) })
	g.RunStateChecksForTest()
	if opp.Eliminated {
		t.Error("the opponent lost for drawing from an empty library")
	}
	// A second spell in a turn is refused.
	effectstest.FloatForTest(g, me, "CC")
	bear := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: bear, Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("a second spell was cast this turn")
	}
	// It leaves: hands and graveyards go back into the libraries.
	effectstest.B14Kill(g, id)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 0 || opp.Hand.Size() != 0 || me.Library.Size() == 0 {
		t.Errorf("hands %d/%d library %d, want hands shuffled into libraries", me.Hand.Size(), opp.Hand.Size(), me.Library.Size())
	}
}

func TestF047GerrymanderingRedealsEachPlayersLandsAtRandom(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	var all []uuid.UUID
	for i, n := range []string{"A", "B", "C"} {
		_ = i
		all = append(all, effectstest.B12Permanent(g, me.ID, "Mine "+n, "Basic Land — Forest"))
	}
	for _, n := range []string{"X", "Y"} {
		all = append(all, effectstest.B12Permanent(g, opp.ID, "Theirs "+n, "Basic Land — Island"))
	}
	effectstest.FloatForTest(g, me, "CCG")
	f047CastSorcery(t, g, me, "Gerrymandering", "{2}{G}", f047GerryOracle)
	effectstest.PassPriorityAroundTable(t, g)
	mine, theirs := 0, 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if !c.IsLand() {
				continue
			}
			switch c.Controller {
			case me.ID:
				mine++
			case opp.ID:
				theirs++
			}
		}
	})
	if mine != 3 || theirs != 2 {
		t.Errorf("I control %d lands and the opponent %d, want 3 and 2", mine, theirs)
	}
	_ = all
}

func TestF047HungryHungryHeiferIsSacrificedUnlessACounterComesOff(t *testing.T) {
	for _, remove := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		heifer := effectstest.B12Push(g, me.ID, "Hungry Hungry Heifer", "Creature — Cow", f047HeiferOracle, 3, 3)
		bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		effectstest.AddCountersForTest(g, bear, game.CounterPlusOne, 2)
		effectstest.EndTurn(t, g)
		for i := 0; i < len(g.Seats)-1; i++ {
			effectstest.EndTurn(t, g)
		}
		effectstest.AdvanceToUpkeepOf(t, g, 0)
		effectstest.PassPriorityAroundTable(t, g)
		c := effectstest.LatestChoiceOfKind(g, game.PendingChoiceChooseCards)
		if c == nil {
			t.Fatalf("remove=%v: no prompt", remove)
		}
		var picks []uuid.UUID
		if remove {
			picks = []uuid.UUID{bear}
		}
		if err := g.ResolveChooseCards(c.ID, me.ID, picks); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		_, alive := effectstest.BattlefieldCard(g, heifer)
		if alive != remove {
			t.Errorf("remove=%v: Heifer alive = %v", remove, alive)
		}
		if remove && effectstest.PlusOneCounters(g, bear) != 1 {
			t.Errorf("the Bear has %d counters, want 1", effectstest.PlusOneCounters(g, bear))
		}
	}
}

func TestF047FreeForAllExilesCreaturesFaceDownDealsThemBackAtUpkeepAndBinsTheRest(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	a := effectstest.B12Creature(g, me.ID, "Bear A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, opp.ID, "Bear B", "Creature — Bear", 2, 2)
	c := effectstest.B12Creature(g, opp.ID, "Bear C", "Creature — Bear", 2, 2)
	effectstest.FloatForTest(g, me, "CCCU")
	ench := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: ench, Name: "Free-for-All", TypeLine: "Enchantment", ManaCost: "{3}{U}", OracleID: f047FreeOracle, Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, ench, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{a, b, c} {
		if effectstest.B12ZoneOf(g, id) != game.ZoneExile {
			t.Fatalf("a creature is in %v, want exile", effectstest.B12ZoneOf(g, id))
		}
	}
	effectstest.EndTurn(t, g)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	back := 0
	g.ReadSnapshot(func() {
		for _, card := range g.Battlefield.Cards {
			if card.IsCreature() {
				back++
				if card.Controller != opp.ID {
					t.Errorf("%s came back under %v, want the player whose upkeep it is", card.Name, card.Controller)
				}
			}
		}
	})
	if back != 1 {
		t.Fatalf("%d creatures came back at the opponent's upkeep, want 1", back)
	}
	effectstest.B14Kill(g, ench)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(g.Exile.Cards); n != 0 {
		t.Errorf("%d cards are still in exile after the enchantment left", n)
	}
	if got := len(me.Graveyard.Cards) + len(opp.Graveyard.Cards); got != 3 {
		t.Errorf("%d cards in graveyards, want the two that stayed exiled and the enchantment", got)
	}
}

func TestF047MirrorMirrorExchangesEverythingAtTheNextEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	mirror := effectstest.B12Push(g, me.ID, "Mirror Mirror", "Artifact", f047MirrorOracle, 0, 0)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == mirror {
				g.Battlefield.Cards[i].TypeLine = "Artifact"
			}
		}
	})
	mine := effectstest.B12Permanent(g, me.ID, "Mine Rock", "Artifact")
	theirs := effectstest.B12Permanent(g, opp.ID, "Their Rock", "Artifact")
	g.WithWriteLock(func() { me.Life, opp.Life = 11, 33 })
	myHand, oppHand := me.Hand.Size(), opp.Hand.Size()
	g.WithWriteLock(func() { _, _ = opp.Hand.PopTop() })
	oppHand--
	effectstest.FloatForTest(g, me, "CCCCCCC")
	if err := g.ActivateCatalogAbility(me.ID, mirror, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != 11 {
		t.Fatal("life changed before the end step")
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != 33 || opp.Life != 11 {
		t.Errorf("life %d/%d, want 33/11", me.Life, opp.Life)
	}
	if c, _ := effectstest.BattlefieldCard(g, mine); c.Controller != opp.ID {
		t.Error("my Rock is not the opponent's")
	}
	if c, _ := effectstest.BattlefieldCard(g, theirs); c.Controller != me.ID {
		t.Error("their Rock is not mine")
	}
	if me.Hand.Size() != oppHand || opp.Hand.Size() != myHand {
		t.Errorf("hands %d/%d, want %d/%d", me.Hand.Size(), opp.Hand.Size(), oppHand, myHand)
	}
}
