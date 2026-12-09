package game

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

// perpetual_spell_replacements_test.go — S11-03 (#6479): a replacement effect
// a card gained perpetually is gathered while the card is a spell on the
// stack, from its perpetual grants alone, and not for a copy of the spell.

const spellPlusBundle = "grant:test-spell/plus-two"

func withSpellPlusCatalog(t *testing.T) {
	t.Helper()
	prev := CatalogReplacements
	t.Cleanup(func() { CatalogReplacements = prev })
	CatalogReplacements = func(key string) []ReplacementEffect {
		if !strings.Contains(key, spellPlusBundle) || strings.Index(key, grantKeySeparator) != 0 {
			return nil
		}
		var out []ReplacementEffect
		for range strings.Count(key, spellPlusBundle) {
			out = append(out, ReplacementEffect{
				Watches: []EventKind{EventDealDamage},
				AppliesTo: func(ev *ReplacementEvent, _ *Game, src *Card) bool {
					return src != nil && ev.Kind == RepEventDamage && ev.DamageSource == src.InstanceID
				},
				Replace: func(ev *ReplacementEvent, _ *Game, _ *Card) error { ev.DamageAmount += 2; return nil },
				Label:   "plus two",
			})
		}
		return out
	}
}

func spellPlusMatches(g *Game, source, target uuid.UUID) []activeReplacement {
	var out []activeReplacement
	g.WithWriteLock(func() {
		out = g.gatherActiveReplacementsLocked(&ReplacementEvent{Kind: RepEventDamage, DamageSource: source, DamageTarget: target, DamageAmount: 3})
	})
	return out
}

func TestPerpetualSpellReplacementIsGatheredFromTheStack(t *testing.T) {
	withSpellPlusCatalog(t)
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	granted := spellInHand(t, g, me, "Granted Bolt", "Instant", "{R}")
	plain := spellInHand(t, g, me, "Plain Bolt", "Instant", "{R}")
	g.WithWriteLock(func() {
		if err := g.PerpetuallyModifyForEffect(granted, "test", GrantAbilitiesMod(spellPlusBundle)); err != nil {
			t.Fatal(err)
		}
	})
	// In a hand the gained replacement does nothing: it is a spell's.
	if got := spellPlusMatches(g, granted, opp.ID); len(got) != 0 {
		t.Fatalf("a card in a hand contributed %d replacements", len(got))
	}
	for _, id := range []uuid.UUID{granted, plain} {
		if err := g.CastSpell(me.ID, id, CastSpellParams{}); err != nil {
			t.Fatalf("CastSpell: %v", err)
		}
	}
	got := spellPlusMatches(g, granted, opp.ID)
	if len(got) != 1 {
		t.Fatalf("the spell on the stack contributed %d replacements, want 1", len(got))
	}
	if got[0].source == nil || got[0].source.InstanceID != granted || got[0].source.Controller != me.ID {
		t.Errorf("the replacement's source is %+v, want the spell under its caster", got[0].source)
	}
	if got := spellPlusMatches(g, plain, opp.ID); len(got) != 0 {
		t.Errorf("a spell with no perpetual grant contributed %d replacements", len(got))
	}
	// The same bundle gained twice is two replacements.
	g.WithWriteLock(func() {
		if err := g.PerpetuallyModifyForEffect(granted, "test", GrantAbilitiesMod(spellPlusBundle)); err != nil {
			t.Fatal(err)
		}
	})
	if got := spellPlusMatches(g, granted, opp.ID); len(got) != 2 {
		t.Errorf("a spell that gained the bundle twice contributed %d replacements, want 2", len(got))
	}
	// A copy of the spell is marked IsCopy and contributes nothing.
	g.WithWriteLock(func() { g.StackMeta[granted].IsCopy = true })
	if got := spellPlusMatches(g, granted, opp.ID); len(got) != 0 {
		t.Errorf("a copy of the spell contributed %d replacements", len(got))
	}
}

func TestPerpetualSpellReplacementIsGatheredWhileTheSpellResolves(t *testing.T) {
	withSpellPlusCatalog(t)
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	granted := spellInHand(t, g, me, "Granted Bolt", "Instant", "{R}")
	g.WithWriteLock(func() {
		if err := g.PerpetuallyModifyForEffect(granted, "test", GrantAbilitiesMod(spellPlusBundle)); err != nil {
			t.Fatal(err)
		}
	})
	if err := g.CastSpell(me.ID, granted, CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	var got []activeReplacement
	g.WithWriteLock(func() {
		item := g.StackMeta[granted]
		card, err := g.Stack.Remove(granted)
		if err != nil {
			t.Fatalf("the spell is not on the stack: %v", err)
		}
		g.beginResolvingSpellLocked(item, card)
		got = g.gatherActiveReplacementsLocked(&ReplacementEvent{Kind: RepEventDamage, DamageSource: granted, DamageTarget: opp.ID, DamageAmount: 3})
		g.resolving = nil
	})
	if len(got) != 1 {
		t.Fatalf("the resolving spell contributed %d replacements, want 1", len(got))
	}
}

// The usual shape while a spell's effect runs: its card is still the stack's,
// but its item has left StackMeta for the resolving slot.
func TestPerpetualSpellReplacementIsGatheredForTheResolvingCardStillOnTheStack(t *testing.T) {
	withSpellPlusCatalog(t)
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	granted := spellInHand(t, g, me, "Granted Bolt", "Instant", "{R}")
	g.WithWriteLock(func() {
		if err := g.PerpetuallyModifyForEffect(granted, "test", GrantAbilitiesMod(spellPlusBundle)); err != nil {
			t.Fatal(err)
		}
	})
	if err := g.CastSpell(me.ID, granted, CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	var got []activeReplacement
	g.WithWriteLock(func() {
		item := g.StackMeta[granted]
		delete(g.StackMeta, granted)
		card, _ := g.Stack.Top()
		g.beginResolvingSpellLocked(item, card)
		got = g.gatherActiveReplacementsLocked(&ReplacementEvent{Kind: RepEventDamage, DamageSource: granted, DamageTarget: opp.ID, DamageAmount: 3})
		g.resolving = nil
		g.StackMeta[granted] = item
	})
	if len(got) != 1 {
		t.Fatalf("the resolving spell still on the stack contributed %d replacements, want 1", len(got))
	}
}

// A permanent spell's gained replacement is not gathered from the stack
// (CR 113.6): its entry clauses are gathered as it enters.
func TestPerpetualSpellReplacementIsNotGatheredFromAPermanentSpell(t *testing.T) {
	withSpellPlusCatalog(t)
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	// A permanent spell's gained replacement is not gathered from the stack.
	creature := spellInHand(t, g, me, "Granted Bear", "Creature — Bear", "{1}{G}")
	g.WithWriteLock(func() {
		if err := g.PerpetuallyModifyForEffect(creature, "test", GrantAbilitiesMod(spellPlusBundle)); err != nil {
			t.Fatal(err)
		}
	})
	if err := g.CastSpell(me.ID, creature, CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell creature: %v", err)
	}
	if got := spellPlusMatches(g, creature, opp.ID); len(got) != 0 {
		t.Errorf("a creature spell contributed %d replacements from the stack", len(got))
	}
}
