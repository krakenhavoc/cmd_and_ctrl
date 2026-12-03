package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f052_cards_test.go — S82 gap batch f052 (#6479). Every test plays the
// real catalog entry through the engine.

const (
	f052Myrsphere = "d058d075-9b5e-4ff5-b95f-cc8ab315d90d"
	f052Cleave    = "dd310fa1-02e0-4c39-a1ae-7bb0ed42bc1e"
	f052Tulip     = "4055732b-b1c9-407c-b04c-d73951a77ac4"
	f052Twistling = "4cebc0c8-6f89-4b04-8875-2ae3e0667a7c"
	f052Vampire   = "734b7c3d-3736-4288-b49c-a72a96e256e8"
	f052Bob       = "2fc5369d-3a7e-4103-9513-26f6b13ae300"
)

func TestF052EveryCardIsRegisteredFull(t *testing.T) {
	for id, name := range map[string]string{
		f052Myrsphere: "Battle Myrsphere", f052Cleave: "Believe in the Cleave", f052Tulip: "Black Tulip",
		f052Twistling: "Blended Twistling", f052Vampire: "Bloodspatter Vampire", f052Bob: "Bob the Claymore",
	} {
		spec, ok := effects.Lookup(id)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestF052BattleMyrsphereRevealsUntilABattleAndBottomsTheRest(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	battle := uuid.New()
	// Top of library first: two plain cards, then the battle.
	me.Library.PushTop(game.Card{InstanceID: battle, Name: "Test Siege", TypeLine: "Battle — Siege", StartingDefense: 5, Owner: me.ID, Controller: me.ID})
	var above []uuid.UUID
	for _, n := range []string{"Above One", "Above Two"} {
		id := uuid.New()
		above = append(above, id)
		me.Library.PushTop(game.Card{InstanceID: id, Name: n, TypeLine: "Land", Owner: me.ID, Controller: me.ID})
	}
	sphere := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: sphere, Name: "Battle Myrsphere", TypeLine: "Artifact Creature — Phyrexian Myr", ManaCost: "{7}", OracleID: f052Myrsphere, Power: 4, Toughness: 7, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, sphere, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.OnBattlefieldByID(g, battle) {
		t.Fatal("the battle did not enter")
	}
	for _, id := range above {
		if !me.Library.Contains(id) {
			t.Error("a revealed card is not back in the library")
		}
	}
	if c, _ := me.Library.Bottom(); c.InstanceID != above[0] && c.InstanceID != above[1] {
		t.Error("the revealed cards were not put on the bottom")
	}
}

func TestF052BelieveInTheCleaveCostsLessPerAttackerAndGrantsDoubleStrikeAndTrample(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	a := effectstest.B12Creature(g, me.ID, "A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "B", "Creature — Bear", 2, 2)
	spell := effectstest.HandCardFull(me, "Believe in the Cleave", "Instant", "{3}{R}", f052Cleave, []string{"R"})
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.FloatForTest(g, me, "CR")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(a)}); err == nil {
		t.Fatal("cast for {1}{R} with no attackers")
	}
	effectstest.AttackIntoBlocks(t, g, opp.ID, a, b)
	effectstest.FloatForTest(g, me, "CR")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(a)}); err != nil {
		t.Fatalf("cast for {1}{R} with two attackers: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, a); p != 3 || tough != 3 {
		t.Errorf("A is %d/%d, want 3/3", p, tough)
	}
	for _, kw := range []string{"double strike", "trample"} {
		if !effectstest.P1g2HasKeyword(g, a, kw) {
			t.Errorf("A has no %s", kw)
		}
	}
}

func TestF052BlackTulipNeedsTheSixthTurnThenMakesThreeOfOneColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	tulip := effectstest.PushCatalogPermanent(g, me.ID, "Black Tulip", "Artifact", f052Tulip, false)
	g.WithWriteLock(func() { me.TurnsBegun = 5 })
	if err := g.ActivateManaAbility(me.ID, tulip, 0, game.ManaAbilityParams{Colors: []string{"G"}}); err == nil {
		t.Fatal("activated before the sixth turn")
	}
	g.WithWriteLock(func() { me.TurnsBegun = 6 })
	if err := g.ActivateManaAbility(me.ID, tulip, 0, game.ManaAbilityParams{Colors: []string{"G"}}); err != nil {
		t.Fatalf("activate on the sixth turn: %v", err)
	}
	if got := me.ManaPool.CountColor("G"); got != 3 {
		t.Errorf("%d {G}, want 3", got)
	}
	if !g.Exile.Contains(tulip) {
		t.Error("the Tulip was not exiled")
	}
}

func TestF052BlendedTwistlingGrowsWithHybridSymbols(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	tw := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Blended Twistling", TypeLine: "Creature — Shapeshifter",
		ManaCost: "{2}{G/W}", OracleID: f052Twistling, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	if p, _ := effectstest.PtOf(t, g, tw); p != 3 {
		t.Fatalf("power alone = %d, want 3 (its own {G/W})", p)
	}
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Hybrid Pair", TypeLine: "Creature — Elf",
		ManaCost: "{W/U}{W/U}{2/B}{G/P}", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	if p, tough := effectstest.PtOf(t, g, tw); p != 6 || tough != 6 {
		t.Errorf("with 3 more hybrid symbols = %d/%d, want 6/6 (a Phyrexian symbol isn't hybrid)", p, tough)
	}
}

func TestF052BloodspatterVampireTurnsAnOpponentsClueIntoBlood(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Bloodspatter Vampire", "Creature — Vampire", f052Vampire, false)
	count := func(owner uuid.UUID, sub string) int {
		n := 0
		for _, p := range g.Battlefield.Cards {
			if p.Controller == owner && p.HasSubtype(sub) {
				n++
			}
		}
		return n
	}
	g.WithWriteLock(func() {
		if err := g.InvestigateForEffect(opp.ID, uuid.New(), 2); err != nil {
			t.Fatal(err)
		}
		if err := g.InvestigateForEffect(me.ID, uuid.New(), 1); err != nil {
			t.Fatal(err)
		}
	})
	if got := count(opp.ID, "Blood"); got != 2 {
		t.Errorf("opponent Blood = %d, want 2", got)
	}
	if got := count(opp.ID, "Clue"); got != 0 {
		t.Errorf("opponent Clues = %d, want 0", got)
	}
	if got := count(me.ID, "Clue"); got != 1 {
		t.Errorf("my Clues = %d, want 1", got)
	}
}

func TestF052BobTheClaymoreShrinksBlockersAndFindsAPraetor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	bob := effectstest.PushCatalogPermanent(g, me.ID, "Bob the Claymore", "Legendary Artifact — Equipment", f052Bob, false)
	atk := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 3, 3)
	blocker := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Bear", 2, 2)
	effectstest.AttachForTest(t, g, bob, atk)
	effectstest.AttackIntoBlocks(t, g, opp.ID, atk)
	if err := g.DeclareBlocker(blocker, atk); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.OnBattlefieldByID(g, blocker) {
		t.Error("the blocker survived -5/-5")
	}
}

func TestF052BattleMyrsphereTapsBattlesForPowerAndDamageToWhatItAttacks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	sphere := effectstest.PushCatalogPermanent(g, me.ID, "Battle Myrsphere", "Artifact Creature — Phyrexian Myr", f052Myrsphere, false)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == sphere {
				g.Battlefield.Cards[i].Power, g.Battlefield.Cards[i].Toughness = 4, 7
			}
		}
	})
	battle := uuid.New()
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: battle, Name: "Test Siege", TypeLine: "Battle — Siege",
		Owner: me.ID, Controller: me.ID, ProtectorPlayerID: opp.ID, Counters: map[string]int{game.CounterDefense: 5}})
	life := effectstest.LifeOf(g, opp.ID)
	effectstest.DeclareAttack(t, g, opp.ID, sphere)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, me.ID)
	if p == nil {
		t.Fatal("no battle prompt")
	}
	if err := g.ResolveChooseCards(p.ID, me.ID, []uuid.UUID{battle}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, opp.ID); got != life-1 {
		t.Errorf("defender life %d → %d, want -1 (X = 1)", life, got)
	}
	if pw, _ := effectstest.PtOf(t, g, sphere); pw != 5 {
		t.Errorf("power = %d, want 5", pw)
	}
	if c, ok := effectstest.CardOnBattlefield(g, battle); !ok || !c.Tapped {
		t.Error("the battle was not tapped")
	}
}

func TestF052BobTheClaymoreFindsAPraetorOnCombatDamageToAnOpponent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	bob := effectstest.PushCatalogPermanent(g, me.ID, "Bob the Claymore", "Legendary Artifact — Equipment", f052Bob, false)
	atk := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 3, 3)
	praetor := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Test Praetor", TypeLine: "Legendary Creature — Phyrexian Praetor"})
	effectstest.PushLibraryCardForTest(me, game.Card{Name: "Bear", TypeLine: "Creature — Bear"})
	effectstest.AttachForTest(t, g, bob, atk)
	effectstest.AttackIntoBlocks(t, g, opp.ID, atk)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatalf("no search prompt: %+v", g.PendingChoices)
	}
	if effectstest.SearchOptionNamed(g, c, "Bear") != uuid.Nil {
		t.Error("the search offered a non-Praetor")
	}
	if err := g.ResolveSearchLibrary(c.ID, me.ID, []uuid.UUID{praetor}); err != nil {
		t.Fatalf("ResolveSearchLibrary: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(praetor) {
		t.Error("the Praetor did not reach the hand")
	}
}
