package game

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
)

// sleeved_transformed_test.go — the engine half of Plant a Sapling's
// "shuffle this spell into its owner's library transformed"
// (sleeved_transformed.go): the card rests on its back face in every zone,
// and is cast as its back face only. The card itself is pinned against its
// real catalog entry in the effects tests.

// sleevedFixture is Plant a Sapling // Fully-Grown Treefolk's shape: a {G}
// sorcery front and a {G} creature back.
func sleevedFixture(owner uuid.UUID) Card {
	c := Card{
		InstanceID: uuid.New(),
		OracleID:   "5ee7ed00-0000-4000-8000-000000000001",
		Owner:      owner,
		Controller: owner,
		Layout:     LayoutTransform,
		Faces: []Face{
			{Name: "Fixture Sapling", TypeLine: "Sorcery", ManaCost: "{G}", Colors: []string{"G"}},
			{Name: "Fixture Treefolk", TypeLine: "Creature — Treefolk", ManaCost: "{G}", Colors: []string{"G"}, Power: 2, Toughness: 2},
		},
	}
	c.SetFace(0)
	return c
}

func sleevedIn(z *Zone, id uuid.UUID) (Card, bool) {
	for _, c := range z.Cards {
		if c.InstanceID == id {
			return c, true
		}
	}
	return Card{}, false
}

func TestSleevedTransformedRestsOnItsBackFaceAndCastsOnlyIt(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	advanceTo(t, g, StepPrecombatMain)
	c := sleevedFixture(me.ID)
	me.Library.PushTop(c)

	// Not a transform card in a library: refused.
	plain := Card{InstanceID: uuid.New(), Name: "Plain", TypeLine: "Sorcery", Owner: me.ID}
	me.Library.PushTop(plain)
	g.mu.Lock()
	refused := g.SleeveTransformedInLibraryForEffect(plain.InstanceID)
	missing := g.SleeveTransformedInLibraryForEffect(uuid.New())
	done := g.SleeveTransformedInLibraryForEffect(c.InstanceID)
	g.mu.Unlock()
	if refused || missing || !done {
		t.Fatalf("sleeve: plain %v, missing %v, fixture %v", refused, missing, done)
	}
	lib, _ := sleevedIn(me.Library, c.InstanceID)
	if lib.ActiveFace != 1 || lib.Name != "Fixture Treefolk" || !lib.SleevedTransformed {
		t.Fatalf("in the library: face %d, %q", lib.ActiveFace, lib.Name)
	}

	// CR 712.8a's front-face reset does not apply to it: drawn, it is
	// still back face up, and it offers the back face alone.
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneLibrary, Owner: me.ID}, ZoneRef{Kind: ZoneHand, Owner: me.ID}, c.InstanceID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	hand, ok := sleevedIn(me.Hand, c.InstanceID)
	if !ok || hand.ActiveFace != 1 {
		t.Fatalf("in hand: face %d", hand.ActiveFace)
	}
	if got := hand.CastableFaces(); len(got) != 1 || got[0] != 1 {
		t.Fatalf("castable faces %v, want [1]", got)
	}
	if faceCastable(hand, 0) {
		t.Fatal("the front face is castable")
	}
	if f, ok := faceForCastLocked(hand, 0, nil, me.ID, ""); !ok || f != 1 {
		t.Fatalf("an unset face casts face %d (%v), want the back", f, ok)
	}
	if _, ok := faceForCastLocked(hand, 2, nil, me.ID, ""); ok {
		t.Fatal("a face the card does not have was cast")
	}
	if got := asCardInZone(hand); got.ActiveFace != 1 {
		t.Fatalf("as a card in a zone it shows face %d", got.ActiveFace)
	}

	// The cast: the back face on the stack, and the permanent.
	sleevedPoolGreen(g, me)
	if err := g.CastSpell(me.ID, c.InstanceID, CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if s := stackCardForTest(t, g, c.InstanceID); s.ActiveFace != 1 || !s.IsCreature() {
		t.Fatalf("on the stack: face %d", s.ActiveFace)
	}
	passUntilStackEmpty(t, g)
	bf, ok := sleevedIn(g.Battlefield, c.InstanceID)
	if !ok || bf.ActiveFace != 1 {
		t.Fatalf("on the battlefield: %v, face %d", ok, bf.ActiveFace)
	}
	// Every later zone keeps it back face up.
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneBattlefield}, ZoneRef{Kind: ZoneGraveyard, Owner: me.ID}, c.InstanceID); err != nil {
		t.Fatalf("to the graveyard: %v", err)
	}
	if gy, _ := sleevedIn(me.Graveyard, c.InstanceID); gy.ActiveFace != 1 {
		t.Fatalf("in the graveyard: face %d", gy.ActiveFace)
	}
}

// Without the mark, nothing changes: the back face of a transform card is
// never cast from a hand (CR 712.11), and a move resets it to the front
// (CR 712.8a).
func TestUnsleevedTransformCardIsUntouched(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	advanceTo(t, g, StepPrecombatMain)
	c := sleevedFixture(me.ID)
	me.Hand.PushTop(c)
	if got := c.CastableFaces(); len(got) != 1 || got[0] != 0 {
		t.Fatalf("castable faces %v, want [0]", got)
	}
	sleevedPoolGreen(g, me)
	if err := g.CastSpell(me.ID, c.InstanceID, CastSpellParams{Face: 1, Strict: true}); !errors.Is(err, ErrInvalidFace) {
		t.Fatalf("cast the back face: %v, want ErrInvalidFace", err)
	}
	back := c
	back.SetFace(1)
	if got := asCardInZone(back); got.ActiveFace != 0 {
		t.Fatalf("an unsleeved card shows face %d in a zone", got.ActiveFace)
	}
}

// The mark is saved with the game (additive snapshot field).
func TestSleevedTransformedSurvivesASnapshot(t *testing.T) {
	c := sleevedFixture(uuid.New())
	c.SleevedTransformed = true
	c.SetFace(1)
	b, err := json.Marshal(snapshotCard(c, nil))
	if err != nil {
		t.Fatal(err)
	}
	var s cardSnapshot
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	if got := restoreCard(&s); !got.SleevedTransformed || got.ActiveFace != 1 {
		t.Fatalf("restored: sleeved %v, face %d", got.SleevedTransformed, got.ActiveFace)
	}
}

func sleevedPoolGreen(g *Game, p *Player) {
	g.WithWriteLock(func() { p.ManaPool.AddMana(ManaToken{Color: "G"}) })
}
