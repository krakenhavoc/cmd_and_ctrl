package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 712.8a, 718.4: off the battlefield and the stack a double-faced card has
// only its front face's characteristics and a prototype card only its normal
// ones, also when the permanent had become a copy of something.

func copyA7Hulking(t *testing.T, owner uuid.UUID) game.Card {
	return effectstest.PrototypeCard(t, owner, "b2b09dc3-8239-4f3b-91d2-e7cbbdc062f7", "Hulking Metamorph",
		"Artifact Creature — Shapeshifter", "{9}", 7, 7,
		"Prototype {2}{U}{U} — 3/3"+effectstest.ProtoReminder+"\nYou may have this creature enter as a copy of an artifact or creature you control, except it's an artifact creature in addition to its other types, and its power and toughness are equal to this creature's power and toughness.")
}

// copyA7DieAsPrototype casts Hulking Metamorph prototyped, answers its copy
// question with pick (uuid.Nil declines), kills it and returns the card in the
// graveyard.
func copyA7DieAsPrototype(t *testing.T, copyBears bool) game.Card {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bears := effectstest.SeedCopyableCreature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	c := copyA7Hulking(t, me.ID)
	me.Hand.PushTop(c)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	me.ManaPool = nil
	effectstest.FloatMana(t, g, me, effectstest.ProtoManaFor(t, "{2}{U}{U}"))
	if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{Strict: true, Face: game.PrototypeFace}); err != nil {
		t.Fatalf("cast Hulking Metamorph prototyped: %v", err)
	}
	pick := uuid.Nil
	want := "Hulking Metamorph"
	if copyBears {
		pick, want = bears, "Grizzly Bears"
	}
	effectstest.ResolveWithCopyChoice(t, g, pick)
	if got := effectstest.CopyBattlefieldCard(t, g, c.InstanceID); got.Name != want {
		t.Fatalf("entered as %q, want %q", got.Name, want)
	}
	effectstest.KillCreature(t, g, me.ID, c.InstanceID)
	dead, ok := effectstest.GraveyardCard(me, c.InstanceID)
	if !ok {
		t.Fatal("the Metamorph is not in its owner's graveyard")
	}
	return dead
}

func copyA7WantNormal(t *testing.T, c game.Card) {
	t.Helper()
	if c.Name != "Hulking Metamorph" || c.ManaCost != "{9}" || c.Power != 7 || c.Toughness != 7 || c.ActiveFace != 0 {
		t.Errorf("graveyard card is %q %s %d/%d (face %d), want Hulking Metamorph {9} 7/7 (face 0)",
			c.Name, c.ManaCost, c.Power, c.Toughness, c.ActiveFace)
	}
}

// Control: the copy declined, the reset works.
func TestCopyA7APrototypedMetamorphThatCopiedNothingIsNormalInTheGraveyard(t *testing.T) {
	copyA7WantNormal(t, copyA7DieAsPrototype(t, false))
}

func TestCopyA7APrototypedMetamorphThatWasACopyIsNormalInTheGraveyard(t *testing.T) {
	copyA7WantNormal(t, copyA7DieAsPrototype(t, true))
}

// copyA7DieTransformed puts a transformed double-faced creature on the
// battlefield, optionally makes it a copy of a Bear, kills it, and returns the
// card in the graveyard.
func copyA7DieTransformed(t *testing.T, becomeCopy bool) game.Card {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bears := effectstest.SeedCopyableCreature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	c := game.Card{
		InstanceID: uuid.New(), OracleID: "oracle-copy-a7-dfc", Layout: game.LayoutTransform, Owner: me.ID, Controller: me.ID,
		Faces: []game.Face{
			{Name: "Front Villager", TypeLine: "Creature — Human", ManaCost: "{1}{G}", Power: 1, Toughness: 1},
			{Name: "Back Beast", TypeLine: "Creature — Werewolf", Power: 5, Toughness: 5},
		},
	}
	c.SettleImported()
	c.SetFace(1)
	id := effectstest.PushBattlefieldCardWithTimestamp(g, c)
	if becomeCopy {
		g.WithWriteLock(func() {
			v, ok := g.CopiableValuesForEffect(bears)
			if !ok || !g.BecomeCopyForEffect(id, bears, []uuid.UUID{id}, v, game.IndefiniteDuration(), "copy-a7") {
				t.Fatal("the copy effect did not begin")
			}
		})
		if got := effectstest.DcCard(t, g, id); got.Name != "Grizzly Bears" {
			t.Fatalf("became %q, want Grizzly Bears", got.Name)
		}
	}
	effectstest.KillCreature(t, g, me.ID, id)
	dead, ok := effectstest.GraveyardCard(me, id)
	if !ok {
		t.Fatal("the card is not in its owner's graveyard")
	}
	return dead
}

func TestCopyA7ATransformedCardIsItsFrontFaceInTheGraveyard(t *testing.T) {
	for _, tc := range []struct {
		name string
		copy bool
	}{{"control: not a copy", false}, {"was a copy", true}} {
		t.Run(tc.name, func(t *testing.T) {
			if c := copyA7DieTransformed(t, tc.copy); c.Name != "Front Villager" || c.Power != 1 || c.ActiveFace != 0 {
				t.Errorf("graveyard card is %q %d/%d (face %d), want the front face, Front Villager 1/1", c.Name, c.Power, c.Toughness, c.ActiveFace)
			}
		})
	}
}
