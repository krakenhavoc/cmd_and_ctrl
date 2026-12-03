package game

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
)

// perpetual_test.go — S7-04 (#6479): perpetual changes beyond a keyword
// as data on the card, applied in their layers on the battlefield and
// folded onto the baseline in every other zone (perpetual.go).

func perpetuallyForTest(t *testing.T, g *Game, id uuid.UUID, mods ...Mod) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.PerpetuallyModifyForEffect(id, "test", mods...); err != nil {
			t.Fatalf("perpetual: %v", err)
		}
	})
}

func lookupForTest(t *testing.T, g *Game, id uuid.UUID) Card {
	t.Helper()
	var c Card
	var ok bool
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, ok = g.LookupCardForEffect(id)
	})
	if !ok {
		t.Fatalf("card %s not found", id)
	}
	return c
}

// "Perpetually gets -2/-0" is a layer 7c change: a later 7b "base
// power 4" does not erase it, and it stays with the card in the
// graveyard and in a hand.
func TestPerpetualPTChangeIsLayer7cAndFollowsTheCard(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	bear := pushScopedTestCreature(g, me.ID, 3, 3)
	perpetuallyForTest(t, g, bear, ModifyPTMod(-2, 0))
	if c := scopedEffectChar(t, g, bear); c.Power != 1 || c.Toughness != 3 {
		t.Fatalf("P/T = %d/%d, want 1/3", c.Power, c.Toughness)
	}
	registerScopedEffectForTest(t, g, bear, SetBasePTMods(4, 4), IndefiniteDuration())
	if c := scopedEffectChar(t, g, bear); c.Power != 2 || c.Toughness != 4 {
		t.Fatalf("after a later base 4/4: P/T = %d/%d, want 2/4 (7b then 7c)", c.Power, c.Toughness)
	}
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(bear); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	inYard := lookupForTest(t, g, bear)
	if p, tt := inYard.CurrentPower(), inYard.CurrentToughness(); p != 1 || tt != 3 {
		t.Errorf("in the graveyard: %d/%d, want 1/3 (the base 4/4 ended with the object, the -2/-0 did not)", p, tt)
	}
	g.WithWriteLock(func() {
		if _, err := MoveCard(me.Graveyard, me.Hand, bear); err != nil {
			t.Fatalf("move: %v", err)
		}
	})
	if p, _ := lookupForTest(t, g, bear).PerpetualPTDelta(); p != -2 {
		t.Errorf("perpetual delta in a hand = %d, want -2", p)
	}
	if c := lookupForTest(t, g, bear); c.CurrentPower() != 1 {
		t.Errorf("in a hand: power %d, want 1", c.CurrentPower())
	}
}

// Two perpetual changes add up, and a perpetual base power and
// toughness is 7b: a perpetual +1/+1 applies on top of it, whatever
// their order.
func TestPerpetualBasePTAndModifiersStack(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	bear := pushScopedTestCreature(g, me.ID, 2, 2)
	perpetuallyForTest(t, g, bear, ModifyPTMod(1, 1))
	perpetuallyForTest(t, g, bear, SetBasePTMods(5, 5)...)
	perpetuallyForTest(t, g, bear, ModifyPTMod(1, 1))
	if c := scopedEffectChar(t, g, bear); c.Power != 7 || c.Toughness != 7 {
		t.Fatalf("P/T = %d/%d, want 7/7", c.Power, c.Toughness)
	}
	g.WithWriteLock(func() {
		if _, err := MoveCard(g.Battlefield, me.Hand, bear); err != nil {
			t.Fatalf("move: %v", err)
		}
	})
	if c := lookupForTest(t, g, bear); c.CurrentPower() != 7 || c.CurrentToughness() != 7 {
		t.Errorf("in a hand: %d/%d, want 7/7", c.CurrentPower(), c.CurrentToughness())
	}
}

// A type or subtype a perpetual change added is part of the card in a hand
// too: a Forest that perpetually became a Treefolk creature is a creature
// card and a Treefolk card there (HasCardType, HasSubtype, S7-04).
func TestPerpetualTypesAreReadOffTheBattlefield(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	land := pushScopedTestCreature(g, me.ID, 0, 0)
	g.WithWriteLock(func() {
		if _, err := MoveCard(g.Battlefield, me.Hand, land); err != nil {
			t.Fatalf("move: %v", err)
		}
	})
	if c := lookupForTest(t, g, land); !c.IsCreature() || c.HasSubtype("Treefolk") {
		t.Fatalf("before the change: creature=%v treefolk=%v", c.IsCreature(), c.HasSubtype("Treefolk"))
	}
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == land {
				me.Hand.Cards[i].TypeLine = "Basic Land — Forest"
			}
		}
	})
	if c := lookupForTest(t, g, land); c.IsCreature() {
		t.Fatal("a Forest card is a creature card")
	}
	perpetuallyForTest(t, g, land, AddTypesMod("Creature"), AddSubtypesMod("Treefolk"))
	if c := lookupForTest(t, g, land); !c.IsCreature() || !c.IsLand() || !c.HasSubtype("Treefolk") || !c.HasSubtype("Forest") {
		t.Errorf("after: creature=%v land=%v treefolk=%v forest=%v", c.IsCreature(), c.IsLand(), c.HasSubtype("Treefolk"), c.HasSubtype("Forest"))
	}
}

// "Perpetually loses all abilities" is a CR 613.1f removal in layer 6
// at its timestamp: it takes the printed keywords and an earlier
// perpetual keyword, a keyword gained perpetually afterwards survives
// it, and off the battlefield the card has no abilities of its own.
func TestPerpetualAbilityLossAndLaterKeyword(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	bear := pushScopedTestCreature(g, me.ID, 2, 2)
	g.WithWriteLock(func() {
		if c, ok := g.battlefieldCardLocked(bear); ok {
			c.Keywords = []string{"flying"}
		}
		if err := g.GainKeywordPerpetuallyForEffect(bear, "lifelink"); err != nil {
			t.Fatalf("lifelink: %v", err)
		}
		g.layerVersion.Add(1)
	})
	if c := scopedEffectChar(t, g, bear); !hasAbility(c.Abilities, "flying") || !hasAbility(c.Abilities, "lifelink") {
		t.Fatalf("before: abilities %v", c.Abilities)
	}
	perpetuallyForTest(t, g, bear, LoseAllAbilitiesMod())
	c := scopedEffectChar(t, g, bear)
	if len(c.Abilities) != 0 || !c.AbilitiesRemoved {
		t.Fatalf("after the loss: abilities %v, removed %v", c.Abilities, c.AbilitiesRemoved)
	}
	g.WithWriteLock(func() {
		if err := g.GainKeywordPerpetuallyForEffect(bear, "haste"); err != nil {
			t.Fatalf("haste: %v", err)
		}
	})
	if c := scopedEffectChar(t, g, bear); !hasAbility(c.Abilities, "haste") || hasAbility(c.Abilities, "lifelink") {
		t.Fatalf("a later perpetual keyword: abilities %v, want haste only", c.Abilities)
	}
	g.WithWriteLock(func() {
		if _, err := MoveCard(g.Battlefield, me.Hand, bear); err != nil {
			t.Fatalf("move: %v", err)
		}
	})
	inHand := lookupForTest(t, g, bear)
	if !inHand.HasLostAllAbilities() {
		t.Error("in a hand the card has its abilities back")
	}
	if ab := inHand.Effective().Abilities; !hasAbility(ab, "haste") || hasAbility(ab, "flying") {
		t.Errorf("in a hand: abilities %v, want haste only", ab)
	}
	if CatalogAbilityKey(inHand) != "" {
		t.Error("in a hand the card still answers with its own ability key")
	}
}

// A perpetual change is the card's: a scoped "until end of turn" on the
// object ends, the perpetual one does not, and a new object (a token
// copy) does not have it.
func TestPerpetualChangeIsNotCopied(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	bear := pushScopedTestCreature(g, me.ID, 2, 2)
	perpetuallyForTest(t, g, bear, ModifyPTMod(3, 0))
	src := lookupForTest(t, g, bear)
	g.WithWriteLock(func() {
		if err := g.CreateTokenForEffect(me.ID, Card{Name: src.Name, TypeLine: src.TypeLine, Power: src.Power, Toughness: src.Toughness}, 1); err != nil {
			t.Fatalf("token: %v", err)
		}
	})
	tok := g.Battlefield.Cards[len(g.Battlefield.Cards)-1]
	if c := scopedEffectChar(t, g, tok.InstanceID); c.Power != 2 {
		t.Errorf("the token's power = %d, want its own 2", c.Power)
	}
}

// The perpetual list survives a snapshot round trip, and a file naming
// a kind this binary does not allow perpetually is refused.
func TestPerpetualSurvivesASnapshotAndAnUnknownKindIsRefused(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	bear := pushScopedTestCreature(g, me.ID, 2, 2)
	perpetuallyForTest(t, g, bear, ModifyPTMod(-1, -1), AddTypesMod("Artifact"))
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
	c := scopedEffectChar(t, restored, bear)
	if c.Power != 1 || c.Toughness != 1 || !typeListHas(c.Types, "Artifact") {
		t.Fatalf("restored: %d/%d types %v, want a 1/1 artifact creature", c.Power, c.Toughness, c.Types)
	}

	var bad GameSnapshot
	if err := json.Unmarshal(raw, &bad); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	for i := range bad.Battlefield.Cards {
		if bad.Battlefield.Cards[i].InstanceID == bear {
			bad.Battlefield.Cards[i].Perpetual[0].Mod.Kind = ModSetController
		}
	}
	if _, err := bad.RestoreStrict(); !errors.Is(err, ErrUnknownEffectKey) {
		t.Errorf("a perpetual setController restored: err = %v", err)
	}
}

// Only the perpetual kinds may be recorded; anything else is a card
// file's mistake and panics.
func TestPerpetuallyModifyRefusesAnotherKind(t *testing.T) {
	g := newActiveGame(t)
	bear := pushScopedTestCreature(g, g.Seats[0].ID, 2, 2)
	defer func() {
		if recover() == nil {
			t.Error("a perpetual setController was recorded")
		}
	}()
	g.WithWriteLock(func() {
		_ = g.PerpetuallyModifyForEffect(bear, "test", Mod{Kind: ModSetController, Player: g.Seats[1].ID})
	})
}
