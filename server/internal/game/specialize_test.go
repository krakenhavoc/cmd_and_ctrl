package game

import (
	"encoding/json"
	"slices"
	"sync"
	"testing"

	"github.com/google/uuid"
)

// specialize_test.go — S7-07 (#6479): a card perpetually becomes the
// specialized card of a color (specialize.go), and "exile it instead"
// linked to its source for "a creature card exiled with this creature".

const (
	specializeTestParent = "00000000-5707-4000-8000-000000000000"
)

var registerSpecializeTestFamily = sync.OnceFunc(func() {
	forms := map[string]Card{}
	for i, color := range []string{"W", "U", "B", "R", "G"} {
		colors := []string{"U"}
		if color != "U" {
			colors = []string{color, "U"}
		}
		forms[color] = Card{
			OracleID:  "00000000-5707-4000-8000-00000000000" + string(rune('1'+i)),
			Name:      "Test Specialized " + color,
			TypeLine:  "Legendary Creature — Halfling Rogue",
			ManaCost:  "{3}{U}{" + color + "}",
			Colors:    colors,
			Power:     4,
			Toughness: 4,
		}
	}
	RegisterSpecializeFamily(specializeTestParent, forms)
})

func pushSpecializeTestCard(t *testing.T, g *Game, owner uuid.UUID) uuid.UUID {
	t.Helper()
	registerSpecializeTestFamily()
	id := pushScopedTestCreature(g, owner, 3, 3)
	g.WithWriteLock(func() {
		z, pos := g.locateCardLocked(id)
		c := &z.Cards[pos]
		c.OracleID = specializeTestParent
		c.Name = "Test Specialize Card"
		c.TypeLine = "Legendary Creature — Halfling Rogue"
		c.ManaCost = "{3}{U}"
		c.Colors = []string{"U"}
		c.effective = nil
		g.layerVersion.Add(1)
	})
	return id
}

func specializeForTest(t *testing.T, g *Game, id uuid.UUID, color string) bool {
	t.Helper()
	var ok bool
	g.WithWriteLock(func() { ok = g.SpecializeForEffect(id, color) })
	return ok
}

// Specializing makes the card the specialized card of the color — name,
// oracle ID, cost, colors, power and toughness — while it stays the same
// object: its counters, damage, tapped status and perpetual changes stay.
// It cannot specialize again, it is announced once, and it is the
// specialized card in the graveyard and in a hand afterwards.
func TestSpecializeBecomesTheSpecializedCardAndStaysTheSameObject(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	id := pushSpecializeTestCard(t, g, me.ID)
	perpetuallyForTest(t, g, id, ModifyPTMod(1, 0))
	g.WithWriteLock(func() {
		z, pos := g.locateCardLocked(id)
		z.Cards[pos].Tapped = true
		z.Cards[pos].DamageMarked = 1
		z.Cards[pos].Counters = map[string]int{"+1/+1": 1}
	})
	epoch := lookupForTest(t, g, id).ObjectEpoch
	before := eventsOfKind(g, EventSpecialize)

	if !specializeForTest(t, g, id, "R") {
		t.Fatal("the card did not specialize")
	}
	c := lookupForTest(t, g, id)
	if c.Name != "Test Specialized R" || c.OracleID != "00000000-5707-4000-8000-000000000004" || c.ManaCost != "{3}{U}{R}" {
		t.Fatalf("specialized into %q (%s, %s), want Test Specialized R", c.Name, c.OracleID, c.ManaCost)
	}
	if !slices.Equal(c.EffectiveColors(), []string{"R", "U"}) {
		t.Errorf("colors %v, want [R U]", c.EffectiveColors())
	}
	if p, tt := c.CurrentPower(), c.CurrentToughness(); p != 6 || tt != 5 {
		t.Errorf("P/T %d/%d, want 6/5 (4/4, +1/+1 counter, perpetual +1/+0)", p, tt)
	}
	if !c.Tapped || c.DamageMarked != 1 || c.ObjectEpoch != epoch {
		t.Errorf("tapped %v damage %d epoch %d→%d: specializing made a new object", c.Tapped, c.DamageMarked, epoch, c.ObjectEpoch)
	}
	if !c.Specialized() || c.SpecializedFrom.Name != "Test Specialize Card" {
		t.Errorf("SpecializedFrom = %+v, want the card's own values", c.SpecializedFrom)
	}
	if got := eventsOfKind(g, EventSpecialize) - before; got != 1 {
		t.Errorf("%d specialize events, want 1", got)
	}
	if specializeForTest(t, g, id, "G") {
		t.Error("a specialized card specialized again")
	}

	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(id); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	if c := lookupForTest(t, g, id); c.Name != "Test Specialized R" || c.CurrentPower() != 5 {
		t.Errorf("in the graveyard: %q %d power, want Test Specialized R with 5 (4 printed, +1 perpetual)", c.Name, c.CurrentPower())
	}
	g.WithWriteLock(func() {
		if _, err := MoveCard(me.Graveyard, me.Hand, id); err != nil {
			t.Fatalf("move: %v", err)
		}
	})
	if c := lookupForTest(t, g, id); c.Name != "Test Specialized R" || !c.Specialized() {
		t.Errorf("in a hand: %q specialized %v, want the specialized card", c.Name, c.Specialized())
	}
}

// Unspecializing puts the card's own values back; it may specialize
// again afterwards, into another color.
func TestUnspecializeRestoresTheCard(t *testing.T) {
	g := newActiveGame(t)
	id := pushSpecializeTestCard(t, g, g.Seats[0].ID)
	var ok bool
	g.WithWriteLock(func() { ok = g.UnspecializeForEffect(id) })
	if ok {
		t.Fatal("a card that never specialized unspecialized")
	}
	if !specializeForTest(t, g, id, "W") {
		t.Fatal("no specialize")
	}
	before := eventsOfKind(g, EventUnspecialize)
	g.WithWriteLock(func() { ok = g.UnspecializeForEffect(id) })
	c := lookupForTest(t, g, id)
	if !ok || c.Name != "Test Specialize Card" || c.OracleID != specializeTestParent || c.Specialized() || c.CurrentPower() != 3 {
		t.Fatalf("unspecialized into %q (%s) power %d specialized %v, want the 3/3 card back", c.Name, c.OracleID, c.CurrentPower(), c.Specialized())
	}
	if eventsOfKind(g, EventUnspecialize)-before != 1 {
		t.Error("no unspecialize event")
	}
	if !specializeForTest(t, g, id, "B") || lookupForTest(t, g, id).Name != "Test Specialized B" {
		t.Error("the card did not specialize again after unspecializing")
	}
}

// A card with no family, a copy and a face-down permanent do not
// specialize, and a color that is not one of the five does nothing.
func TestSpecializeRefusals(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	plain := pushScopedTestCreature(g, me.ID, 2, 2)
	if specializeForTest(t, g, plain, "R") {
		t.Error("a card with no specialize family specialized")
	}
	id := pushSpecializeTestCard(t, g, me.ID)
	if specializeForTest(t, g, id, "C") {
		t.Error("specialized by colorless")
	}
	g.WithWriteLock(func() {
		z, pos := g.locateCardLocked(id)
		own := printedValuesOf(z.Cards[pos])
		z.Cards[pos].PrintedSelf = &own
	})
	if specializeForTest(t, g, id, "R") {
		t.Error("a copy specialized")
	}
	g.WithWriteLock(func() {
		z, pos := g.locateCardLocked(id)
		z.Cards[pos].PrintedSelf = nil
		z.Cards[pos].FaceDown = true
	})
	if specializeForTest(t, g, id, "R") {
		t.Error("a face-down permanent specialized")
	}
}

// The color a discarded card specializes by: its colors, a colorless
// land's color identity, and nothing for a colorless nonland card.
func TestSpecializeColorsOfTheDiscardedCard(t *testing.T) {
	for _, tc := range []struct {
		name string
		card Card
		want []string
	}{
		{"mono", Card{Name: "Shock", TypeLine: "Instant", ManaCost: "{R}", Colors: []string{"R"}}, []string{"R"}},
		{"multi", Card{Name: "Abrupt Decay", TypeLine: "Instant", ManaCost: "{B}{G}", Colors: []string{"G", "B"}}, []string{"B", "G"}},
		{"forest", Card{Name: "Forest", TypeLine: "Basic Land — Forest", ColorIdentity: []string{"G"}}, []string{"G"}},
		{"dual", Card{Name: "Hallowed Fountain", TypeLine: "Land — Plains Island", ColorIdentity: []string{"U", "W"}}, []string{"W", "U"}},
		{"artifact", Card{Name: "Sol Ring", TypeLine: "Artifact", ManaCost: "{1}", ColorIdentity: []string{}}, nil},
		{"wastes", Card{Name: "Wastes", TypeLine: "Basic Land"}, nil},
	} {
		if got := SpecializeColorsOf(tc.card); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}

// A specialized card survives a snapshot round trip, SpecializedFrom
// included, so it can still unspecialize after a restore.
func TestSpecializedCardSurvivesASnapshot(t *testing.T) {
	g := newActiveGame(t)
	id := pushSpecializeTestCard(t, g, g.Seats[0].ID)
	if !specializeForTest(t, g, id, "G") {
		t.Fatal("no specialize")
	}
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var snap GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	restored, err := snap.RestoreStrict()
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	c := lookupForTest(t, restored, id)
	if c.Name != "Test Specialized G" || c.SpecializedFrom == nil || c.SpecializedFrom.OracleID != specializeTestParent {
		t.Fatalf("restored %q from %+v, want the specialized card with its own values", c.Name, c.SpecializedFrom)
	}
	var ok bool
	restored.WithWriteLock(func() { ok = restored.UnspecializeForEffect(id) })
	if !ok || lookupForTest(t, restored, id).Name != "Test Specialize Card" {
		t.Error("the restored card did not unspecialize")
	}

	clone := g.Clone()
	g.WithWriteLock(func() { g.UnspecializeForEffect(id) })
	if c := lookupForTest(t, clone, id); c.SpecializedFrom == nil || c.Name != "Test Specialized G" {
		t.Error("an undo clone shared the card's SpecializedFrom with the live game")
	}
}

// "If the creature you don't control would die this turn, exile it
// instead", linked: the card lands in exile "exiled with" the source
// object (CR 607.2a), and a source that left and came back is not that
// object.
func TestExileIfItWouldDieLinkedLinksTheCardToItsSource(t *testing.T) {
	g := newActiveGame(t)
	me, them := g.Seats[0], g.Seats[1]
	gut := pushScopedTestCreature(g, me.ID, 4, 3)
	victim := pushScopedTestCreature(g, them.ID, 2, 2)
	var src ObjectRef
	g.WithWriteLock(func() {
		src = ObjectRef{ID: gut, Epoch: lookupCardEpoch(g, gut)}
		if !g.ExileIfItWouldDieThisTurnLinkedForEffect(src, victim, me.ID, "Gut — exile it instead") {
			t.Fatal("nothing registered")
		}
	})
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(victim); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	var linked []*Card
	g.WithWriteLock(func() { linked = g.ExiledWithForEffect(PermissionCardRef(src)) })
	if len(linked) != 1 || linked[0].InstanceID != victim {
		t.Fatalf("exiled with Gut: %d cards, want the destroyed creature", len(linked))
	}
	if c := lookupForTest(t, g, victim); c.Owner != them.ID {
		t.Errorf("owner %v", c.Owner)
	}
}

// exileLinked on any kind but exileIfWouldDie is refused.
func TestExileLinkedOnlyOnExileIfWouldDie(t *testing.T) {
	if p := exileLinkedModProblem(Mod{Kind: ModExileInsteadOfLeaving, ExileLinked: true}); p == "" {
		t.Error("exileLinked on exileInsteadOfLeaving passed")
	}
	if p := exileLinkedModProblem(Mod{Kind: ModExileIfWouldDie, ExileLinked: true}); p != "" {
		t.Errorf("exileLinked on exileIfWouldDie refused: %s", p)
	}
}

func lookupCardEpoch(g *Game, id uuid.UUID) int {
	c, _ := g.LookupCardForEffect(id)
	return c.ObjectEpoch
}
