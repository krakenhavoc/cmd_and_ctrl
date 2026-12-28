package testsav

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 608.2h: an effect that needs information from an object that has left
// the zone it was expected in, or that the effect itself moved to a hidden
// zone, uses the object's last known information. With CR 707.2 that is
// what the permanent WAS copying, and a token still has values once it has
// ceased to exist. effects.BecomeCopy.OfObject names the permanent for that;
// Of alone reads the card where it is now.

const (
	departedCopyMass     = "5e719329-612e-4ad5-ac95-6eb5328738ab"
	departedCopyFlood    = "677bd655-b240-4862-912c-29209fb295e1"
	departedCopySarkhan  = "bbcae463-ba05-4cfe-9c25-13f2e64698c7"
	departedCopyRenegade = "08528c5e-9a01-42a4-a00b-c1ec5eaae64d"
	departedCopyAbsorb   = "4489f362-9b7e-4dc0-a459-a990a487454e"
	departedCopyInfinite = "5bbcfb73-cccc-47b0-81ae-17eb7c33ff5e"
)

func departedCopyDestroy(t *testing.T, g *game.Game, id uuid.UUID) {
	t.Helper()
	var err error
	g.WithWriteLock(func() { err = g.DestroyPermanentForEffect(id) })
	if err != nil {
		t.Fatalf("destroy: %v", err)
	}
	if g.Battlefield.Contains(id) {
		t.Fatal("setup: the permanent is still on the battlefield")
	}
	g.RunStateChecksForTest()
}

// A Bear that Permeating Mass turned into a copy of itself damages an Ogre.
// Control (dies=false): the Ogre becomes a Permeating Mass. With the Bear
// dead before the trigger resolves (dies=true) the answer is the same: "this
// creature" was a Permeating Mass, not the Bear card in the graveyard.
func TestPermeatingMassCopyThatDiedStillSpreadsPermeatingMass(t *testing.T) {
	for _, dies := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		mass := effectstest.B12Push(g, me.ID, "Permeating Mass", "Creature — Spirit", departedCopyMass, 1, 3)
		bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
		ogre := effectstest.B12Creature(g, me.ID, "Ogre", "Creature — Ogre", 4, 9)
		effectstest.DealCombatDamage(g, me.ID, mass, bear)
		effectstest.PassPriorityAroundTable(t, g)
		if c := effectstest.DcCard(t, g, bear); c.Name != "Permeating Mass" {
			t.Fatalf("setup: the Bear is %q, want a Permeating Mass copy", c.Name)
		}

		effectstest.DealCombatDamage(g, opp.ID, bear, ogre)
		if dies {
			departedCopyDestroy(t, g, bear)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if c := effectstest.DcCard(t, g, ogre); c.Name != "Permeating Mass" {
			t.Errorf("source died=%v: the Ogre is %q, want Permeating Mass (CR 608.2h, 707.2)", dies, c.Name)
		}
	}
}

// The same for The Flood of Mars: a creature that is a copy of it attacks
// and leaves with its trigger on the stack.
func TestFloodOfMarsCopyThatLeftStillSpreadsTheFlood(t *testing.T) {
	for _, dies := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		flood := effectstest.B12Push(g, me.ID, "The Flood of Mars", "Creature — Alien Zombie Horror", departedCopyFlood, 3, 3)
		mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		foe := effectstest.B12Creature(g, opp.ID, "Foe", "Creature — Ogre", 4, 4)
		// The copy the Flood's own trigger makes: no duration, no exceptions.
		g.WithWriteLock(func() {
			v, ok := g.CopiableValuesForEffect(flood)
			if !ok || !g.BecomeCopyForEffect(flood, flood, []uuid.UUID{mine}, v, game.IndefiniteDuration(), "flood copy") {
				t.Fatal("setup: the Bear did not become a copy")
			}
		})
		effectstest.StdB42Attack(t, g, opp.ID, mine)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.PickTriggerTarget(t, g, me.ID, foe)
		if dies {
			departedCopyDestroy(t, g, mine)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if c := effectstest.DcCard(t, g, foe); c.Name != "The Flood of Mars" {
			t.Errorf("source died=%v: the target is %q, want The Flood of Mars (CR 608.2h, 707.2)", dies, c.Name)
		}
	}
}

// A Dragon token enters and is destroyed with Sarkhan's trigger waiting.
// Sarkhan may still become a copy of it.
func TestSarkhanSoulAflameCopiesADragonTokenThatDied(t *testing.T) {
	for _, dies := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		sarkhan := effectstest.B12Push(g, me.ID, "Sarkhan, Soul Aflame", "Legendary Creature — Human Shaman", departedCopySarkhan, 2, 4)
		g.WithWriteLock(func() {
			_ = g.CreateTokenForEffect(me.ID, effects.TokenCard("5/5 red Dragon with flying"), 1)
		})
		dragon := effectstest.BattlefieldIDNamed(g, me.ID, "Dragon")
		if dragon == uuid.Nil {
			t.Fatal("setup: no Dragon token")
		}
		if dies {
			departedCopyDestroy(t, g, dragon)
		}
		effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
		effectstest.PassPriorityAroundTable(t, g)
		c := effectstest.DcCard(t, g, sarkhan)
		if !c.HasSubtype("Dragon") || c.Effective().Power != 5 || c.Name != "Sarkhan, Soul Aflame" {
			t.Errorf("token died=%v: Sarkhan is %q %q with power %d, want a 5/5 Dragon named Sarkhan (CR 608.2h)",
				dies, c.Name, c.TypeLine, c.Effective().Power)
		}
	}
}

// Renegade Doppelganger, the same shape.
func TestRenegadeDoppelgangerCopiesATokenThatDied(t *testing.T) {
	for _, dies := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		doppel := effectstest.B12Push(g, me.ID, "Renegade Doppelganger", "Creature — Shapeshifter", departedCopyRenegade, 0, 1)
		g.WithWriteLock(func() {
			_ = g.CreateTokenForEffect(me.ID, effects.TokenCard("3/3 green Beast"), 1)
		})
		beast := effectstest.BattlefieldIDNamed(g, me.ID, "Beast")
		if beast == uuid.Nil {
			t.Fatal("setup: no Beast token")
		}
		if dies {
			departedCopyDestroy(t, g, beast)
		}
		effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
		effectstest.PassPriorityAroundTable(t, g)
		if c := effectstest.DcCard(t, g, doppel); c.Name != "Beast" || c.Effective().Power != 3 {
			t.Errorf("token died=%v: the Doppelganger is %q with power %d, want Beast 3/3 (CR 608.2h)", dies, c.Name, c.Effective().Power)
		}
	}
}

// Infinite Reflection enters attached to a Clone of an Ogre, or to a token.
// "That creature" dies with the trigger waiting, and the Aura follows it. The
// Bear still becomes a copy of what the creature was.
func TestInfiniteReflectionCopiesTheCreatureThatDied(t *testing.T) {
	for _, tc := range []struct{ token, dies, auraOnly bool }{
		{false, false, false}, {false, true, false}, {false, false, true}, {true, true, false},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		var host uuid.UUID
		want := "Their Ogre"
		if tc.token {
			want = "Beast"
			g.WithWriteLock(func() {
				_ = g.CreateTokenForEffect(me.ID, effects.TokenCard("3/3 green Beast"), 1)
			})
			host = effectstest.BattlefieldIDNamed(g, me.ID, "Beast")
		} else {
			ogre := effectstest.SeedCopyableCreature(g, g.Seats[1].ID, "Their Ogre", "Creature — Ogre", 5, 5)
			host = effectstest.CastCatalogSpell(t, g, "Clone", "Creature — Shapeshifter", effectstest.OracleClone, nil)
			effectstest.ResolveWithCopyChoice(t, g, ogre)
		}
		if c := effectstest.DcCard(t, g, host); c.Name != want {
			t.Fatalf("setup: the host is %q", c.Name)
		}
		bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		aura := effectstest.CastCatalogSpell(t, g, "Infinite Reflection", effectstest.AuraTypeLine, departedCopyInfinite, effectstest.CardRefs(host))
		for i := 0; i < 8 && !g.Battlefield.Contains(aura); i++ {
			if err := g.PassPriority(); err != nil {
				t.Fatalf("PassPriority: %v", err)
			}
		}
		if c := effectstest.DcCard(t, g, bear); c.Name != "Bear" {
			t.Fatal("setup: the trigger has already resolved")
		}
		if tc.dies {
			departedCopyDestroy(t, g, host)
			if g.Battlefield.Contains(aura) {
				t.Fatal("setup: the Aura outlived its creature")
			}
		}
		if tc.auraOnly {
			departedCopyDestroy(t, g, aura)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if c := effectstest.DcCard(t, g, bear); c.Name != want {
			t.Errorf("%+v: the Bear is %q, want %q (CR 608.2h, 707.2)", tc, c.Name, want)
		}
	}
}

// Absorb Identity returns "target creature" to a hand, a hidden zone, and
// then copies "that creature". Control: a real Ogre. Fault: a Clone that is
// a copy of the Ogre is copied as the card Clone.
func TestAbsorbIdentityCopiesWhatTheReturnedCloneWas(t *testing.T) {
	for _, clone := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		mask := effectstest.B12Creature(g, me.ID, "Mask", "Creature — Shapeshifter", 1, 1)
		target := effectstest.SeedCopyableCreature(g, opp.ID, "Their Ogre", "Creature — Ogre", 5, 5)
		if clone {
			ogre := target
			target = effectstest.CastCatalogSpell(t, g, "Clone", "Creature — Shapeshifter", effectstest.OracleClone, nil)
			effectstest.ResolveWithCopyChoice(t, g, ogre)
			if c := effectstest.DcCard(t, g, target); c.Name != "Their Ogre" {
				t.Fatalf("setup: the Clone entered as %q", c.Name)
			}
		}
		effectstest.CastCatalogSpell(t, g, "Absorb Identity", "Instant", departedCopyAbsorb, effectstest.CardRefs(target))
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(target) {
			t.Fatal("setup: the target was not returned to hand")
		}
		c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceConfirm, me.ID)
		if c == nil {
			t.Fatal("setup: no may question")
		}
		if err := g.ResolveConfirm(c.ID, me.ID, true); err != nil {
			t.Fatalf("ResolveConfirm: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if m := effectstest.DcCard(t, g, mask); m.Name != "Their Ogre" || m.Effective().Power != 5 {
			t.Errorf("returned a Clone=%v: the Shapeshifter is %q with power %d, want Their Ogre 5/5 (CR 608.2h)", clone, m.Name, m.Effective().Power)
		}
	}
}
