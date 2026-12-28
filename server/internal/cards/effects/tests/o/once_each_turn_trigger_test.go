package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "This ability triggers only once each turn" is counted when it triggers, for
// the one permanent it is an ability of.

// triggersOf is how many times an ability of src has gone on the stack.
func triggersOf(g *game.Game, src uuid.UUID) int {
	n := 0
	for _, ev := range g.EventsThisTurn() {
		if ev.Kind == game.EventTrigger && ev.Source == src {
			n++
		}
	}
	return n
}

// A permanent that dies along with the creatures its ability watches sees all
// of them go (CR 603.10a), and is one permanent the whole time: it triggers
// once, whichever of them the table moves first.
func TestTriggersOnlyOnceEachTurnWhenTheSourceDiesWithTheRest(t *testing.T) {
	for _, c := range []struct{ name, typeLine, oracle string }{
		{"Meatsqueak, Hoard Lord", "Legendary Creature — Squirrel", "57994ace-3dd6-407f-b465-c70b552bd466"},
		{"Joel, Resolute Survivor", "Legendary Creature — Human", "64611260-c9f7-4375-b67a-f88fee6d3bff"},
		{"Terrors of the Track", "Creature — Horror", "6894bbfd-69c0-47d5-80f1-c194ed567b34"},
		{"Tokka & Rahzar, Unsupervised", "Legendary Creature — Mutant", "8d857d79-bdb2-4ca3-abd6-7db8f6b3bcfa"},
		{"Sefris of the Hidden Ways", "Legendary Creature — Human", "9b21e056-57e7-4e39-b2b4-2fdf8719d0d2"},
		{"Part in Friendship", "Enchantment Creature — Spirit", "e1a9c467-2d64-4e11-adf3-7333c923b187"},
		{"Spiteful Banditry", "Enchantment Creature — Spirit", "fde2653f-5270-4b8f-9642-0835dbb076c2"},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			effectstest.AdvanceToMain(t, g)
			around := func() {
				for _, p := range []*game.Player{me, opp} {
					effectstest.B12Push(g, p.ID, "Bear", "Creature — Bear", "", 2, 2)
					effectstest.B12Push(g, p.ID, "Goat", "Token Creature — Goat", "", 1, 1)
				}
			}
			around()
			src := effectstest.B12Push(g, me.ID, c.name, c.typeLine, c.oracle, 2, 2)
			around()
			wrath := uuid.New()
			me.Hand.PushTop(game.Card{InstanceID: wrath, Name: "Day of Judgment", TypeLine: "Sorcery", OracleID: "d057289d-5e28-43d5-8ff3-4a1bc723477d", Owner: me.ID, Controller: me.ID})
			if err := g.CastSpell(me.ID, wrath, game.CastSpellParams{}); err != nil {
				t.Fatalf("cast: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if g.Battlefield.Contains(src) {
				t.Fatal("it did not die")
			}
			if n := triggersOf(g, src); n != 1 {
				t.Errorf("it triggered %d times, want 1", n)
			}
		})
	}
}

// A trigger with nothing to target is removed (CR 603.3d), but it did trigger:
// the ability does not trigger again this turn, and it does next turn or as a
// new object (CR 400.7).
func TestTriggersOnlyOnceEachTurnCountsARemovedTrigger(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { g.Battlefield.Cards = nil })
	src := effectstest.B12Push(g, me.ID, "Nanoform Sentinel", "Artifact Creature — Robot", "07155470-c5ab-41ae-ade3-bdc06d357379", 3, 3)
	taps := func() bool {
		g.WithWriteLock(func() { _ = g.UntapTargetForEffect(src) })
		g.BeginEventBatchForTest()
		g.WithWriteLock(func() { _ = g.TapTargetForEffect(src) })
		g.RunStateChecksForTest()
		asked := effectstest.LatestChoiceOfKind(g, game.PendingChoicePickTarget)
		if asked == nil {
			return false
		}
		if err := g.ResolvePickTarget(asked.ID, asked.Chooser, game.TargetRef{Kind: game.TargetCard, ID: asked.PickTargetCards[0]}); err != nil {
			t.Fatalf("ResolvePickTarget: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		return true
	}
	if taps() {
		t.Fatal("it found a target with nothing else on the battlefield")
	}
	effectstest.B12Push(g, me.ID, "Rock", "Artifact", "", 0, 0)
	if taps() {
		t.Error("it triggered twice in one turn")
	}
	snap := effectstest.RestoreThroughJSON(t, g)
	g = snap
	me, opp = g.Seats[0], g.Seats[1]
	if taps() {
		t.Error("the restored table forgot that it triggered")
	}
	g.WithWriteLock(func() {
		g.GainControlForEffect(uuid.New(), src, opp.ID, game.IndefiniteDuration(), "test — take it")
	})
	if taps() {
		t.Error("the same permanent's ability triggered again for a new controller")
	}
	effectstest.BounceAndReturnForTest(t, g, src, me.ID)
	if !taps() {
		t.Error("the new object did not trigger")
	}
	effectstest.AdvanceToMainOf(t, g, 1)
	if !taps() {
		t.Error("it did not trigger on the next player's turn")
	}
}

// Rinoa's record is made in the answer to a pick, which carries the ability:
// a Rinoa that left and came back does not let the old one's second instance
// return a second attacker.
func TestOnceEachTurnInstructionRinoaReturnsBetweenInstances(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SqActive(g)
	effectstest.AdvanceToMain(t, g)
	rinoa := effectstest.PushCatalogPermanent(g, me.ID, "Rinoa, Angel Wing", "Legendary Creature — Human Rebel Warlock", effectstest.SqRinoaOracle, false)
	a := effectstest.PushVanillaCreature(g, me.ID, "Bear A", 2, 2)
	b := effectstest.PushVanillaCreature(g, me.ID, "Bear B", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, a, b)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{a, b} {
		g.BeginEventBatchForTest()
		g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(id) })
		g.RunStateChecksForTest()
	}
	for i := 0; i < 40 && effectstest.LatestChooseCards(g, me.ID) == nil; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass: %v", err)
		}
	}
	g = effectstest.RestoreThroughJSON(t, g)
	p := effectstest.LatestChooseCards(g, me.ID)
	if p == nil {
		t.Fatal("no return offered")
	}
	first := p.ChooseCards[0]
	effectstest.SqAnswerCards(t, g, me.ID, first)
	effectstest.BounceAndReturnForTest(t, g, rinoa, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.LatestChooseCards(g, me.ID); p != nil {
		t.Error("the old Rinoa's second instance offered a second return")
	}
}

// "Activate only once each turn" is an activation instruction on the permanent
// (CR 602.5b): it stays used under a new controller, and a permanent that left
// and came back is a new object (CR 400.7).
func TestThreeTreeMascotActivatesOnceEachTurnAsOneObject(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	mascot := effectstest.PushCatalogPermanent(g, me.ID, "Three Tree Mascot", "Artifact Creature — Shapeshifter", effectstest.B40ThreeTreeMascotOracle, false)
	effectstest.B06AddMana(me, "C", "C", "C")
	effectstest.B06AddMana(opp, "C", "C", "C")
	effectstest.B40TapForMana(t, g, me.ID, mascot, 0, "U")
	refused := func(p *game.Player, why string) {
		t.Helper()
		if err := g.ActivateManaAbility(p.ID, mascot, 0, game.ManaAbilityParams{}); err == nil {
			t.Errorf("%s: a second activation this turn", why)
		}
	}
	refused(me, "the same controller")
	effectstest.BounceAndReturnForTest(t, g, mascot, me.ID)
	effectstest.B40TapForMana(t, g, me.ID, mascot, 0, "U")
	refused(me, "the new object, used")
	g.WithWriteLock(func() {
		g.GainControlForEffect(uuid.New(), mascot, opp.ID, game.IndefiniteDuration(), "test — take it")
	})
	refused(opp, "a new controller")
}
