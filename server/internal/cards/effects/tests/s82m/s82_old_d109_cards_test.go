package testss82m

import (
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d109_cards_test.go — Champions of Kamigawa, gap batch d109 (#5603).
// Each test plays the real catalog entry and asserts what its text says.

const (
	d109ZuberaOracle   = "3d2e9712-d546-40ac-a5ea-2dd7b7d9e0c1"
	d109GaleOracle     = "337b0807-94cb-48d0-b752-61fbd05560e4"
	d109KabutoOracle   = "cf17889e-9201-4af7-bc2a-9539b04fea15"
	d109AdeptOracle    = "684b2026-1589-4f59-bd72-5795fae44c1c"
	d109GuardOracle    = "712ec339-ffa8-43bb-a826-a7b0f0120b1f"
	d109OniOracle      = "73af8406-4447-41b2-9cec-1b471759f09c"
	d109KotoOracle     = "f7944c30-d226-4cb9-931d-6e9f2fe5cb42"
	d109HanaKamiOracle = "7ac433a7-c107-46de-b36b-d7419c9ec565"
)

func TestD109EveryCardIsRegisteredFull(t *testing.T) {
	for id, name := range map[string]string{
		d109ZuberaOracle: "Floating-Dream Zubera", d109GaleOracle: "Gale Force", d109KabutoOracle: "General's Kabuto",
		d109AdeptOracle: "Graceful Adept", d109GuardOracle: "Guardian of Solitude", d109OniOracle: "Gutwrencher Oni",
		d109KotoOracle: "Hair-Strung Koto", d109HanaKamiOracle: "Hana Kami",
	} {
		spec, ok := effects.Lookup(id)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s registration: %+v", name, spec)
		}
	}
}

func TestD109GaleForceHitsOnlyCreaturesWithFlying(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bird := effectstest.IceB1Push(g, opp.ID, "Big Bird", "Creature — Bird", "", 2, 5, "flying")
	small := effectstest.IceB1Push(g, me.ID, "Small Bird", "Creature — Bird", "", 1, 1, "flying")
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "CCCCG")
	id := effectstest.HandCardOf(g, me, "Gale Force", "Sorcery", "{4}{G}", d109GaleOracle)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if g.Battlefield.Contains(bird) || g.Battlefield.Contains(small) {
		t.Error("a flying creature survived 5 damage")
	}
	if !g.Battlefield.Contains(bear) || effectstest.B12Card(t, g, bear).DamageMarked != 0 {
		t.Error("a creature without flying was hit")
	}
}

func TestD109HanaKamiReturnsAnArcaneCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	kami := effectstest.B12Push(g, me.ID, "Hana Kami", "Creature — Spirit", d109HanaKamiOracle, 1, 1)
	arcane := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: arcane, Name: "Arcane Thing", TypeLine: "Instant — Arcane", Owner: me.ID, Controller: me.ID})
	plain := effectstest.AdGraveyardCreature(me, "Plain Bear")
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "CG")
	if err := effectstest.ActivateOn(t, g, me.ID, kami, 0, plain); err == nil {
		t.Fatal("a non-Arcane card was a legal target")
	}
	if err := effectstest.ActivateOn(t, g, me.ID, kami, 0, arcane); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(kami) {
		t.Error("the Kami was not sacrificed")
	}
	if !me.Hand.Contains(arcane) {
		t.Error("the Arcane card did not return to hand")
	}
}

func TestD109FloatingDreamZuberaDrawsPerZuberaThatDied(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	zub := effectstest.B12Push(g, me.ID, "Floating-Dream Zubera", "Creature — Zubera Spirit", d109ZuberaOracle, 1, 2)
	other := effectstest.B12Creature(g, opp.ID, "Other Zubera", "Creature — Zubera Spirit", 1, 1)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.SeedLibrary(me, "A", "B", "C")
	effectstest.KillCreature(t, g, opp.ID, other)
	effectstest.KillCreature(t, g, opp.ID, bear)
	hand := me.Hand.Size()
	effectstest.KillCreature(t, g, me.ID, zub)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != hand+2 {
		t.Errorf("hand %d → %d, want +2 (two Zuberas died, the Bear did not count)", hand, got)
	}
}

func TestD109FloatingDreamZuberaAloneDrawsOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	zub := effectstest.B12Push(g, me.ID, "Floating-Dream Zubera", "Creature — Zubera Spirit", d109ZuberaOracle, 1, 2)
	effectstest.SeedLibrary(me, "A", "B")
	hand := me.Hand.Size()
	effectstest.KillCreature(t, g, me.ID, zub)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand %d → %d, want +1", hand, got)
	}
}

func TestD109GracefulAdeptHasNoMaximumHandSize(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	spec, _ := effects.Lookup(d109AdeptOracle)
	if !spec.NoMaxHandSize {
		t.Fatal("Graceful Adept does not declare NoMaxHandSize")
	}
	effectstest.B12Push(g, me.ID, "Graceful Adept", "Creature — Human Wizard", d109AdeptOracle, 1, 3)
	effectstest.D2dSetHand(me, 10)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.DcCleanup(g)
	if got := me.Hand.Size(); got != 10 {
		t.Errorf("hand is %d after cleanup, want 10 (no maximum)", got)
	}
}

func TestD109GuardianOfSolitudeGivesFlyingOnASpiritOrArcaneSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Guardian of Solitude", "Creature — Spirit", d109GuardOracle, 1, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Plain Bear", "Creature — Bear", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasKeywordOnBattlefield(t, g, bear, "flying") {
		t.Fatal("a Bear spell triggered Guardian of Solitude")
	}
	effectstest.CastCatalogSpell(t, g, "An Arcane Spell", "Instant — Arcane", "", nil)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "flying") {
		t.Error("the target creature did not gain flying")
	}
	effectstest.DcCleanup(g)
	if effectstest.HasKeywordOnBattlefield(t, g, bear, "flying") {
		t.Error("flying outlived the turn")
	}
}

func TestD109GutwrencherOniMakesYouDiscardUnlessYouControlAnOgre(t *testing.T) {
	for _, ogre := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.B12Push(g, me.ID, "Gutwrencher Oni", "Creature — Demon Spirit", d109OniOracle, 5, 4)
		if ogre {
			effectstest.B12Creature(g, me.ID, "An Ogre", "Creature — Ogre", 3, 3)
		}
		effectstest.WalkToUpkeepOfSeat0(t, g)
		effectstest.D2dSetHand(me, 2)
		effectstest.PassPriorityAroundTable(t, g)
		want := 1
		if ogre {
			want = 0
		}
		if n := effectstest.DiscardOwed(g, me.ID); n != want {
			t.Errorf("ogre=%v: owes %d discards, want %d", ogre, n, want)
		}
	}
}

func TestD109HairStrungKotoTapsACreatureToMill(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	koto := effectstest.B12Push(g, me.ID, "Hair-Strung Koto", "Artifact", d109KotoOracle, 0, 0)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.SeedLibrary(opp, "One", "Two", "Three")
	effectstest.AdvanceToMain(t, g)
	library := opp.Library.Size()
	effectstest.B16Activate(t, g, me.ID, koto, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
		TapIDs:  []uuid.UUID{bear},
	})
	if got := opp.Library.Size(); got != library-1 {
		t.Errorf("library %d → %d, want -1", library, got)
	}
	if !effectstest.B16Tapped(t, g, bear) {
		t.Error("the creature was not tapped to pay")
	}
	if effectstest.B16Tapped(t, g, koto) {
		t.Error("the Koto itself was tapped")
	}
}

func TestD109KabutoGivesShroudAndPreventsCombatDamageToTheCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 5, 5)
	blocker := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Bear", 2, 2)
	kabuto := effectstest.B12Push(g, opp.ID, "General's Kabuto", "Artifact — Equipment", d109KabutoOracle, 0, 0)
	effectstest.AttachForTest(t, g, kabuto, blocker)
	if !effectstest.HasKeywordOnBattlefield(t, g, blocker, "shroud") {
		t.Fatal("equipped creature lacks shroud")
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(blocker, attacker); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if !g.Battlefield.Contains(blocker) {
		t.Error("the equipped blocker died to combat damage")
	}
	if c := effectstest.B12Card(t, g, attacker); !g.Battlefield.Contains(attacker) || c.DamageMarked != 2 {
		t.Errorf("the equipped blocker's own damage must not be prevented: attacker has %d damage marked", c.DamageMarked)
	}
}
