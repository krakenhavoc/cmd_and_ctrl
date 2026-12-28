package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	dfcCopierMoonmist = "2c306e87-e3c8-4066-9be5-570e2f2d6bad"
	dfcCopierVanguard = "b3b9a87d-cb95-435c-90b6-037406cab32e"
)

var dfcCopierOutlaw = effectstest.IwCard{Oracle: "cf518f59-f083-42a0-9953-fac2757bf804", Front: "Kruin Outlaw", FrontType: "Creature — Human Rogue Werewolf", Cost: "{1}{R}{R}",
	FrontText: "First strike\n" + effectstest.IwFrontText, Fp: "2", Ft: "2",
	Back: "Terror of Kruin Pass", BackText: "Double strike\nWerewolves you control have menace. (A creature with menace can't be blocked except by two or more creatures.)\n" + effectstest.IwBackText, Bp: "3", Bt: "3",
	Colors: []string{"R"}, Keywords: []string{"First strike", "Double strike"}}

// CR 712.9's own example: "A player casts Cytoshape, causing a Kruin Outlaw
// (the front face of a double-faced card) to become a copy of Elite Vanguard
// (a 2/1 Human Soldier creature) until end of turn. The player then casts
// Moonmist, which reads, in part, "Transform all Humans." Because the copy
// of Elite Vanguard is a double-faced card, it will transform. The resulting
// permanent will have its back face up, but it will still be a copy of Elite
// Vanguard that turn."
//
// Controls: Moonmist alone turns the Outlaw over, and Cytoshape alone leaves
// it a Kruin Outlaw after cleanup. Both together must leave Terror of Kruin
// Pass after cleanup.
func TestADoubleFacedCreatureThatIsACopyStillTransforms(t *testing.T) {
	for _, tc := range []struct {
		name                string
		cytoshape, moonmist bool
		want                string
	}{
		{"Moonmist alone (control)", false, true, "Terror of Kruin Pass"},
		{"Cytoshape alone (control)", true, false, "Kruin Outlaw"},
		{"Cytoshape, then Moonmist", true, true, "Terror of Kruin Pass"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			outlaw := effectstest.IwPut(t, g, dfcCopierOutlaw, me)
			vanguard := effectstest.B12Push(g, me.ID, "Elite Vanguard", "Creature — Human Soldier", dfcCopierVanguard, 2, 1)
			if tc.cytoshape {
				effectstest.CastCatalogSpell(t, g, "Cytoshape", "Instant", effectstest.OracleCytoshape, effectstest.CardRefs(outlaw))
				effectstest.DcAnswerChooseCards(t, g, vanguard)
				effectstest.PassPriorityAroundTable(t, g)
			}
			if tc.moonmist {
				effectstest.CastCatalogSpell(t, g, "Moonmist", "Instant", dfcCopierMoonmist, nil)
				effectstest.PassPriorityAroundTable(t, g)
			}
			if tc.cytoshape {
				if c := effectstest.DcCard(t, g, outlaw); c.Name != "Elite Vanguard" || c.Effective().Power != 2 {
					t.Errorf("this turn it is %q with power %d, want still a copy of Elite Vanguard", c.Name, c.Effective().Power)
				}
			}
			effectstest.DcCleanup(g)
			if c := effectstest.DcCard(t, g, outlaw); c.Name != tc.want {
				t.Errorf("after cleanup it is %q, want %q (CR 712.9)", c.Name, tc.want)
			}
		})
	}
}

// dfcCopierBecome makes `id` a copy of `of` until end of turn, or for good.
func dfcCopierBecome(t *testing.T, g *game.Game, id, of uuid.UUID, forGood bool) {
	t.Helper()
	g.WithWriteLock(func() {
		d := g.UntilEndOfTurnDuration()
		if forGood {
			d = game.IndefiniteDuration()
		}
		v, ok := g.CopiableValuesForEffect(of)
		if !ok || !g.BecomeCopyForEffect(of, of, []uuid.UUID{id}, v, d, "test copy") {
			t.Fatal("setup: it did not become a copy")
		}
	})
}

func dfcCopierWantName(t *testing.T, g *game.Game, id uuid.UUID, when, want string) {
	t.Helper()
	if c := effectstest.DcCard(t, g, id); c.Name != want {
		t.Errorf("%s it is %q, want %q", when, c.Name, want)
	}
}

func dfcCopierTransforms(g *game.Game, id uuid.UUID) int {
	n := 0
	for _, ev := range g.Events {
		if ev.Kind == game.EventTransform && ev.CardID == id {
			n++
		}
	}
	return n
}

// Transformed twice under the copy it is front face up again (CR 701.27a),
// and it was a transformed permanent only in between (CR 701.27g). A restore
// in between keeps the face the card is on.
func TestADoubleFacedCopyTransformedTwiceIsFrontFaceUp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	outlaw := effectstest.IwPut(t, g, dfcCopierOutlaw, me)
	vanguard := effectstest.B12Push(g, me.ID, "Elite Vanguard", "Creature — Human Soldier", dfcCopierVanguard, 2, 1)
	dfcCopierBecome(t, g, outlaw, vanguard, false)
	for i, transformed := range []bool{true, false, true} {
		effectstest.IwTransform(t, g, outlaw)
		dfcCopierWantName(t, g, outlaw, "under the copy", "Elite Vanguard")
		if got := effects.TransformedPermanent(effectstest.DcCard(t, g, outlaw)); got != transformed {
			t.Errorf("after %d transforms it is a transformed permanent: %v, want %v", i+1, got, transformed)
		}
		if n := dfcCopierTransforms(g, outlaw); n != i+1 {
			t.Errorf("%d transform events, want %d", n, i+1)
		}
		g = effectstest.RestoreRoundTrip(t, g, true)
	}
	effectstest.IwTransform(t, g, outlaw)
	effectstest.DcCleanup(g)
	dfcCopierWantName(t, g, outlaw, "after an even number of transforms", "Kruin Outlaw")
}

// A copy on top of a copy. The card entered as an Ogre (Mystic Reflection,
// an entry copy) and is an Elite Vanguard until end of turn: it transforms,
// the entry copy is what the turn ends on, and the card that leaves is front
// face up (CR 712.8a). Two duration copies end one after the other.
func TestADoubleFacedCopyUnderTwoCopiesTransforms(t *testing.T) {
	t.Run("on an entry copy", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		ogre := effectstest.SeedCopyableCreature(g, me.ID, "Ogre", "Creature — Ogre", 5, 5)
		vanguard := effectstest.B12Push(g, me.ID, "Elite Vanguard", "Creature — Human Soldier", dfcCopierVanguard, 2, 1)
		effectstest.CastCatalogSpell(t, g, "Mystic Reflection", "Instant", effectstest.CopyMysticReflectionOracle, effectstest.CardRefs(ogre))
		effectstest.PassPriorityAroundTable(t, g)
		outlaw := effectstest.ImportToHand(dfcCopierOutlaw.Row(), me)
		effectstest.DcMana(t, g, me.ID, "{R}{R}{R}")
		if err := g.CastSpell(me.ID, outlaw, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast Kruin Outlaw: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		dfcCopierWantName(t, g, outlaw, "setup: having entered", "Ogre")
		dfcCopierBecome(t, g, outlaw, vanguard, false)
		effectstest.IwTransform(t, g, outlaw)
		dfcCopierWantName(t, g, outlaw, "under both copies", "Elite Vanguard")
		if !effects.TransformedPermanent(effectstest.DcCard(t, g, outlaw)) {
			t.Error("the card under both copies did not turn over")
		}
		effectstest.DcCleanup(g)
		dfcCopierWantName(t, g, outlaw, "after cleanup", "Ogre")
		if !effects.TransformedPermanent(effectstest.DcCard(t, g, outlaw)) {
			t.Error("the end of the turn's copy turned the card back over")
		}
		g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(outlaw) })
		c, ok := effectstest.CardInZone(me.Graveyard, outlaw)
		if !ok || c.Name != "Kruin Outlaw" || c.ActiveFace != 0 {
			t.Errorf("in the graveyard it is %q face %d, want Kruin Outlaw front face up (CR 712.8a)", c.Name, c.ActiveFace)
		}
	})
	t.Run("on a lasting copy", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		ogre := effectstest.SeedCopyableCreature(g, me.ID, "Ogre", "Creature — Ogre", 5, 5)
		vanguard := effectstest.B12Push(g, me.ID, "Elite Vanguard", "Creature — Human Soldier", dfcCopierVanguard, 2, 1)
		outlaw := effectstest.IwPut(t, g, dfcCopierOutlaw, me)
		dfcCopierBecome(t, g, outlaw, ogre, true)
		effectstest.IwTransform(t, g, outlaw)
		dfcCopierBecome(t, g, outlaw, vanguard, false)
		effectstest.DcCleanup(g)
		dfcCopierWantName(t, g, outlaw, "after cleanup", "Ogre")
		if !effects.TransformedPermanent(effectstest.DcCard(t, g, outlaw)) {
			t.Error("the card is no longer back face up")
		}
	})
}

// Control: a Clone of a double-faced creature is not double-faced (CR
// 712.9's other example), also once a second copy is on it.
func TestACloneOfADoubleFacedCreatureStillCannotTransform(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	outlaw := effectstest.IwPut(t, g, dfcCopierOutlaw, me)
	clone := effectstest.CastCatalogSpell(t, g, "Clone", "Creature — Shapeshifter", effectstest.OracleClone, nil)
	effectstest.ResolveWithCopyChoice(t, g, outlaw)
	dfcCopierWantName(t, g, clone, "setup:", "Kruin Outlaw")
	effectstest.WantCopyCannotTransform(t, g, clone, "Clone")
	dfcCopierBecome(t, g, clone, outlaw, false)
	effectstest.WantCopyCannotTransform(t, g, clone, "Clone under a second copy")
}

// A double-faced TOKEN is the same (CR 712.9: "double-faced tokens and
// double-faced cards"): an Incubator that is a copy of Elite Vanguard turns
// over and is the Phyrexian afterwards.
func TestADoubleFacedTokenThatIsACopyTransforms(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	vanguard := effectstest.B12Push(g, me.ID, "Elite Vanguard", "Creature — Human Soldier", dfcCopierVanguard, 2, 1)
	token := effectstest.MakeIncubator(t, g, me.ID, 2)
	dfcCopierBecome(t, g, token, vanguard, false)
	effectstest.IwTransform(t, g, token)
	dfcCopierWantName(t, g, token, "under the copy", "Elite Vanguard")
	effectstest.DcCleanup(g)
	c := effectstest.DcCard(t, g, token)
	if !c.HasSubtype("Phyrexian") || !c.IsCreature() || !c.IsToken() || c.ActiveFace != 1 {
		t.Errorf("after cleanup it is %q %q, want the Phyrexian token", c.Name, c.TypeLine)
	}
}

// CR 712.16: a double-faced permanent can't be turned face down, whatever it
// is a copy of. A Clone that is a copy of one can.
func TestADoubleFacedCopyCannotBeTurnedFaceDown(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	outlaw := effectstest.IwPut(t, g, dfcCopierOutlaw, me)
	vanguard := effectstest.B12Push(g, me.ID, "Elite Vanguard", "Creature — Human Soldier", dfcCopierVanguard, 2, 1)
	clone := effectstest.CastCatalogSpell(t, g, "Clone", "Creature — Shapeshifter", effectstest.OracleClone, nil)
	effectstest.ResolveWithCopyChoice(t, g, outlaw)
	dfcCopierBecome(t, g, outlaw, vanguard, false)
	var turned []uuid.UUID
	g.WithWriteLock(func() { turned = g.TurnFaceDownForEffect(vanguard, outlaw, clone) })
	if len(turned) != 1 || turned[0] != clone {
		t.Errorf("turned face down: %v, want the Clone %v alone (not %v)", turned, clone, outlaw)
	}
	dfcCopierWantName(t, g, outlaw, "still", "Elite Vanguard")
}

// CR 701.27e: a permanent that is a copy of Huntmaster of the Fells and
// transforms has transformed into Huntmaster of the Fells.
func TestADoubleFacedCopyTransformsIntoWhatItCopies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	hunt := effectstest.IwPut(t, g, effectstest.HuntmasterCard, g.Seats[1])
	outlaw := effectstest.IwPut(t, g, dfcCopierOutlaw, me)
	dfcCopierBecome(t, g, outlaw, hunt, false)
	for i := 1; i <= 2; i++ {
		life := me.Life
		effectstest.IwTransform(t, g, outlaw)
		g.RunStateChecksForTest()
		effectstest.PassPriorityAroundTable(t, g)
		if me.Life != life+2 {
			t.Errorf("transform %d gained %d life, want 2", i, me.Life-life)
		}
	}
}

// CR 702.145c: a double-faced permanent that is a copy of a creature with
// daybound turns over as it becomes night, once: it is back face up then and
// still has daybound, so neither night nor the next day turns it again (CR
// 702.145f needs nightbound). A single-faced copy never turns.
func TestADoubleFacedCopyOfADayboundCreatureTurnsOverOnceAtNight(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	villager := effectstest.ImportToHand(effectstest.FearfulVillagerRow(), me)
	card, _ := effectstest.CardInZone(me.Hand, villager)
	me.Hand.Remove(villager)
	effectstest.PushBattlefieldCardWithTimestamp(g, card)
	outlaw := effectstest.IwPut(t, g, dfcCopierOutlaw, me)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { g.BecomeDayForEffect() })
	dfcCopierBecome(t, g, outlaw, villager, false)
	dfcCopierBecome(t, g, bear, villager, false)
	// An instruction does nothing to a permanent with daybound (702.145b).
	effectstest.IwTransform(t, g, outlaw)
	if n := dfcCopierTransforms(g, outlaw); n != 0 {
		t.Fatalf("an instruction transformed a permanent with daybound %d times", n)
	}
	for i, turn := range []func(){g.BecomeNightForEffect, g.BecomeDayForEffect} {
		g.WithWriteLock(turn)
		g.RunStateChecksForTest()
		if n := dfcCopierTransforms(g, outlaw); n != 1 {
			t.Errorf("change %d: the double-faced copy has transformed %d times, want 1", i+1, n)
		}
	}
	if n := dfcCopierTransforms(g, bear); n != 0 {
		t.Errorf("the single-faced copy transformed %d times", n)
	}
	effectstest.DcCleanup(g)
	dfcCopierWantName(t, g, outlaw, "after cleanup", "Terror of Kruin Pass")
}
