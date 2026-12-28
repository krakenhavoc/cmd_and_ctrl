package testsav

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 707.8: a copy of a double-faced permanent takes the face that is up.
// CR 712.9: only a permanent represented by a double-faced card or token can
// transform. CR 712.8e: a copy of a back face has mana value 0. A copy built
// from game.OwnPrintedValues or PermanentInfo.Copiable keeps both faces.

const (
	singleFacedDimirDoppelganger = "1916f120-4418-404a-aed5-b95ebf60d3a3"
	singleFacedCemeteryPuca      = "7e93ea61-bc16-4d22-a5e5-e6ba0f7ae14f"
)

var (
	singleFacedOutlaw = effectstest.IwCard{Oracle: "cf518f59-f083-42a0-9953-fac2757bf804", Front: "Kruin Outlaw", FrontType: "Creature — Human Rogue Werewolf", Cost: "{1}{R}{R}",
		FrontText: "First strike\n" + effectstest.IwFrontText, Fp: "2", Ft: "2",
		Back: "Terror of Kruin Pass", BackText: "Double strike\nWerewolves you control have menace. (A creature with menace can't be blocked except by two or more creatures.)\n" + effectstest.IwBackText, Bp: "3", Bt: "3",
		Colors: []string{"R"}, Keywords: []string{"First strike", "Double strike"}}
)

// Control, passes today: Mirage Mirror reads the permanent through
// CopiableValuesForEffect, which keeps the face that is up only.
func TestMirageMirrorAsADoubleFacedCreatureCannotTransform(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mirror := effectstest.DcSeed(g, me.ID, "Mirage Mirror", "Artifact", effectstest.OracleMirageMirror, 0, 0)
	outlaw := effectstest.IwPut(t, g, singleFacedOutlaw, opp)
	effectstest.DcMana(t, g, me.ID, "{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, mirror, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(outlaw)}); err != nil {
		t.Fatalf("activate Mirage Mirror: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.DcCard(t, g, mirror); c.Name != "Kruin Outlaw" {
		t.Fatalf("setup: the Mirror is %q", c.Name)
	}
	effectstest.WantCopyCannotTransform(t, g, mirror, "Mirage Mirror")
}

// OwnPrintedValues: Dimir Doppelganger copies Huntmaster of the Fells out of
// a graveyard. Moonmist ("Transform all Humans") must do nothing to it.
func TestDimirDoppelgangerAsADoubleFacedCardCannotTransform(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	doppel := effectstest.DcSeed(g, me.ID, "Dimir Doppelganger", "Creature — Shapeshifter", singleFacedDimirDoppelganger, 0, 2)
	hunt := effectstest.ImportToHand(effectstest.HuntmasterCard.Row(), opp)
	card, ok := effectstest.CardInZone(opp.Hand, hunt)
	if !ok {
		t.Fatal("setup: no Huntmaster")
	}
	opp.Hand.Remove(hunt)
	opp.Graveyard.PushTop(card)

	effectstest.DcMana(t, g, me.ID, "{C}{U}{B}")
	if err := g.ActivateCatalogAbility(me.ID, doppel, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(hunt)}); err != nil {
		t.Fatalf("activate Dimir Doppelganger: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.DcCard(t, g, doppel); c.Name != "Huntmaster of the Fells" {
		t.Fatalf("setup: the Doppelganger is %q", c.Name)
	}
	effectstest.WantCopyCannotTransform(t, g, doppel, "Dimir Doppelganger")
}

// PermanentInfo.Copiable: Cemetery Puca copies a werewolf that died with its
// back face up. It is Terror of Kruin Pass, mana value 0, and can't turn over.
func TestCemeteryPucaAsADeadBackFaceIsSingleFacedWithManaValueZero(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	puca := effectstest.B12Push(g, me.ID, "Cemetery Puca", "Creature — Shapeshifter", singleFacedCemeteryPuca, 1, 2)
	terror := effectstest.IwPutBack(t, g, singleFacedOutlaw, opp)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(terror) })
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.FillPoolColored(me, "R", 1)
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.DcCard(t, g, puca)
	if c.Name != "Terror of Kruin Pass" {
		t.Fatalf("setup: the Puca is %q", c.Name)
	}
	if mv := c.ManaValue(); mv != 0 {
		t.Errorf("a copy of a back face has mana value %d, want 0 (CR 712.8e)", mv)
	}
	effectstest.WantCopyCannotTransform(t, g, puca, "Cemetery Puca")
}

// The same record used for an ENTRY copy: a creature that enters as a copy
// under Mystic Reflection turns over for good.
func TestMysticReflectionOnADoubleFacedCreatureMakesASingleFacedCopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	outlaw := effectstest.IwPut(t, g, singleFacedOutlaw, me)
	effectstest.CastCatalogSpell(t, g, "Mystic Reflection", "Instant", effectstest.CopyMysticReflectionOracle, effectstest.CardRefs(outlaw))
	effectstest.PassPriorityAroundTable(t, g)
	bear := effectstest.CastCatalogSpell(t, g, "Grizzly Bears", "Creature — Bear", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.DcCard(t, g, bear); c.Name != "Kruin Outlaw" {
		t.Fatalf("setup: the Bears entered as %q", c.Name)
	}
	effectstest.WantCopyCannotTransform(t, g, bear, "Mystic Reflection")
}
