package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap53_faces_test.go — tap53 (#8345). A held card is castable as
// any face its layout lets it be cast as, and the held-cards judge weighed
// only its front: Mind Stone's {1} tapped the only Island beside a held
// Fire // Ice, an adventure's blue half or a modal DFC's blue back face,
// where a Mountain pays the same and keeps every face castable.

// facesFireIce is a split card whose halves need red and blue.
func facesFireIce(owner uuid.UUID) Card {
	return splitFixture(owner,
		Face{Name: "Fire", TypeLine: "Instant", ManaCost: "{1}{R}", Colors: []string{"R"}, OracleText: "Fire text."},
		Face{Name: "Ice", TypeLine: "Instant", ManaCost: "{1}{U}", Colors: []string{"U"}, OracleText: "Ice text."})
}

// facesTwoFaced is a two-faced card of `layout`: a green creature front
// the lands can't pay for, and a blue `{U}` face of `backType`.
func facesTwoFaced(owner uuid.UUID, layout, oracle, backType string) Card {
	c := Card{
		InstanceID: uuid.New(), OracleID: oracle, Owner: owner, Controller: owner, Layout: layout,
		Faces: []Face{
			{Name: "Big Front", TypeLine: "Creature — Giant", ManaCost: "{4}{G}{G}", Colors: []string{"G"}, Power: 5, Toughness: 5},
			{Name: "Blue Back", TypeLine: backType, ManaCost: "{U}", Colors: []string{"U"}},
		},
	}
	c.SetFace(0)
	return c
}

// facesPrototype is a prototype card: {7} printed, a {U} inset.
func facesPrototype(owner uuid.UUID) Card {
	c := Card{
		InstanceID: uuid.New(), OracleID: "cccccccc-dddd-eeee-ffff-000000834504", Owner: owner, Controller: owner, Layout: LayoutPrototype,
		Faces: []Face{
			{Name: "Construct", TypeLine: "Artifact Creature — Construct", ManaCost: "{7}", Power: 6, Toughness: 6},
			{Name: "Construct", TypeLine: "Artifact Creature — Construct", ManaCost: "{U}", Colors: []string{"U"}, Power: 1, Toughness: 1},
		},
	}
	c.SetFace(0)
	return c
}

// facesMindStone pays Mind Stone's {1} from Island, Mountain, Mountain
// (board order puts the Island first) beside `held`, and reports whether
// the Island was tapped.
func facesMindStone(t *testing.T, held func(owner uuid.UUID) Card) bool {
	t.Helper()
	g, p := heldTable(t)
	island := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", "")
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	if held != nil {
		c := held(p.ID)
		g.WithWriteLock(func() { p.Hand.PushTop(c) })
	}
	stone := pushHandSpell(p, "Mind Stone", "Artifact", "{1}")
	castHeld(t, g, p, stone)
	return tappedForTest(g, island)
}

func TestAutoTapKeepsTheIslandForEachFaceOfAHeldCard(t *testing.T) {
	for name, held := range map[string]func(uuid.UUID) Card{
		"Fire // Ice, the right half": facesFireIce,
		"an adventure's instant half": func(o uuid.UUID) Card {
			return facesTwoFaced(o, LayoutAdventure, "cccccccc-dddd-eeee-ffff-000000834501", "Instant — Adventure")
		},
		"a modal DFC's instant back face": func(o uuid.UUID) Card {
			return facesTwoFaced(o, LayoutModalDFC, "cccccccc-dddd-eeee-ffff-000000834502", "Instant")
		},
		"a prototype's inset cost": facesPrototype,
	} {
		t.Run(name, func(t *testing.T) {
			if facesMindStone(t, held) {
				t.Errorf("Mind Stone tapped the only Island; a Mountain pays the same and keeps the blue face castable")
			}
		})
	}
}

// The guards: a held blue card with one face keeps the Island for the
// {U}, and a land back face is not weighed as a held spell.
//
// tap63 (#8560): with nothing held the generic recruit now keeps the
// Island too, as the only source of its colour, so tapping can no longer
// tell whether a face was weighed. The land back face is checked on the
// held judge's list instead.
func TestAutoTapFacesGuards(t *testing.T) {
	if facesMindStone(t, nil) {
		t.Errorf("with nothing held, the only Island paid a {1} two Mountains pay (#8560)")
	}
	plainBlue := func(o uuid.UUID) Card {
		c := NewCard("Opt", o)
		c.TypeLine, c.ManaCost = "Instant", "{U}"
		return c
	}
	if facesMindStone(t, plainBlue) {
		t.Errorf("a held {U} instant lost its Island")
	}
	// A modal DFC whose back face is a land is played, not cast: its
	// back face's colour is no reason to keep a source.
	landBack := func(o uuid.UUID) Card {
		c := facesTwoFaced(o, LayoutModalDFC, "cccccccc-dddd-eeee-ffff-000000834503", "Land")
		c.Faces[1].ManaCost = ""
		c.SetFace(0)
		return c
	}
	// The control: a modal DFC's instant back face is on the list.
	if n := facesHeldAlts(t, func(o uuid.UUID) Card {
		return facesTwoFaced(o, LayoutModalDFC, "cccccccc-dddd-eeee-ffff-000000834502", "Instant")
	}); n == 0 {
		t.Errorf("a modal DFC's instant back face is not weighed: the check below proves nothing")
	}
	if n := facesHeldAlts(t, landBack); n != 0 {
		t.Errorf("a land back face was weighed as a held spell (%d other faces)", n)
	}
}

// facesHeldAlts is how many other faces the held judge weighs for `held`
// in hand.
func facesHeldAlts(t *testing.T, held func(owner uuid.UUID) Card) int {
	t.Helper()
	g, p := heldTable(t)
	c := held(p.ID)
	g.WithWriteLock(func() { p.Hand.PushTop(c) })
	n := 0
	g.ReadSnapshot(func() {
		for _, h := range heldCardsFor(g, p.ID, uuid.Nil) {
			if h.card == c.InstanceID {
				n += len(h.alts)
			}
		}
	})
	return n
}

// On an opponent's turn an adventure creature without flash can't be
// cast, so the card used to be dropped from the judge entirely; its
// instant half can be, and keeps the Island.
func TestAutoTapKeepsTheIslandForAHeldAdventuresInstantHalfOnAnOpponentsTurn(t *testing.T) {
	g, p := heldTimingBoard(t, false)
	withHeldCatalog(t)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", "")
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	adv := facesTwoFaced(p.ID, LayoutAdventure, "cccccccc-dddd-eeee-ffff-000000834501", "Instant — Adventure")
	adv.Faces[0].ManaCost = "{1}{U}"
	adv.SetFace(0)
	g.WithWriteLock(func() { p.Hand.PushTop(adv) })
	got := paidLands(t, g, p, "Instant", "{1}")
	if got["Island"] {
		t.Errorf("an instant's {1} on an opponent's turn tapped the Island; the held adventure's {U} half needs it")
	}
}
