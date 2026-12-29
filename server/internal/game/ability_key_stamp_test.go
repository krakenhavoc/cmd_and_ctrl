package game

import (
	"testing"

	"github.com/google/uuid"
)

// TestAbilityKeyStampAnswersAsComposed (#10098): after a layer pass a
// permanent with a layered grant answers CatalogAbilityKey from the key
// the pass stamped, and that key is the composite built by hand. A
// permanent with no grant has no stamp.
func TestAbilityKeyStampAnswersAsComposed(t *testing.T) {
	stubGrantedAbilityCatalog(t)
	g := newActiveGame(t)
	me := g.Seats[0].ID
	bear := gaBear(g, me)
	elf := gaPush(g, me, "Mana Elf", "Creature — Elf", gaOwnManaOracle)
	rite := gaPush(g, me, "Rite A", "Enchantment", gaRiteOracle)
	gaPush(g, me, "Rite B", "Enchantment", gaRiteOracle)

	for _, id := range []uuid.UUID{bear, elf} {
		c := layeredBattlefieldCard(t, g, id)
		grants := c.effective.GrantedAbilities
		if len(grants) != 2 {
			t.Fatalf("fixture: %s has grants %+v, want two", c.Name, grants)
		}
		own := withRemovedRows(ownAbilityKey(&c), c.effective.RemovedOwnAbilities)
		want := composeAbilityKeyByHand(own, grants)
		key, ok := c.abilityKey.answer(own, grants)
		if !ok {
			t.Fatalf("%s: the layer pass left no stamp", c.Name)
		}
		if key != want {
			t.Errorf("%s: stamped key %q, want %q", c.Name, key, want)
		}
		if got := CatalogAbilityKey(c); got != want {
			t.Errorf("%s: CatalogAbilityKey = %q, want %q", c.Name, got, want)
		}
	}
	if c := layeredBattlefieldCard(t, g, rite); c.abilityKey != (abilityKeyStamp{}) {
		t.Errorf("the Rite has no grant but carries a stamp %+v", c.abilityKey)
	}
}

// TestAbilityKeyStampMissesWhatItWasNotBuiltFrom: the stamp answers only
// for the own key and the very grant list it was built from. A clone of
// the grants, a longer or shorter list, or another own key goes to
// composeAbilityKey, so the answer never goes stale (#10098).
func TestAbilityKeyStampMissesWhatItWasNotBuiltFrom(t *testing.T) {
	grants := []GrantedAbility{{Key: "grant:a"}, {Key: ""}, {Key: "grant:b"}}
	s := abilityKeyStamp{own: "oracle-x", grants: &grants[0], n: len(grants), key: composeAbilityKeyByHand("oracle-x", grants)}
	if key, ok := s.answer("oracle-x", grants); !ok || key != "oracle-x|grant:a|grant:b" {
		t.Fatalf("answer = %q, %v; want the stamped composite", key, ok)
	}
	clone := append([]GrantedAbility(nil), grants...)
	for name, ask := range map[string]struct {
		own    string
		grants []GrantedAbility
	}{
		"another own key":  {"oracle-y", grants},
		"no own key":       {"", grants},
		"a cloned list":    {"oracle-x", clone},
		"a shorter list":   {"oracle-x", grants[:2]},
		"a later sublist":  {"oracle-x", grants[1:]},
		"a longer list":    {"oracle-x", append(grants[:len(grants):len(grants)], GrantedAbility{Key: "grant:c"})},
		"the zero stamp's": {"oracle-x", grants},
	} {
		st := s
		if name == "the zero stamp's" {
			st = abilityKeyStamp{}
		}
		if key, ok := st.answer(ask.own, ask.grants); ok {
			t.Errorf("%s: answered %q from a stamp it was not built from", name, key)
		}
	}
}

// TestAbilityKeyStampFollowsTheNextPass: a grant that ends is gone from
// the key on the next pass, and one that starts is in it (#10098).
func TestAbilityKeyStampFollowsTheNextPass(t *testing.T) {
	stubGrantedAbilityCatalog(t)
	g := newActiveGame(t)
	me := g.Seats[0].ID
	bear := gaBear(g, me)
	if got := CatalogAbilityKey(layeredBattlefieldCard(t, g, bear)); got != "" {
		t.Fatalf("fixture: an ungranted bear's key is %q", got)
	}
	rite := gaPush(g, me, "Rite", "Enchantment", gaRiteOracle)
	if got, want := CatalogAbilityKey(layeredBattlefieldCard(t, g, bear)), "|"+GrantKey(gaManaBundle); got != want {
		t.Fatalf("with the Rite: key %q, want %q", got, want)
	}
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == rite {
				g.Battlefield.Cards = append(g.Battlefield.Cards[:i], g.Battlefield.Cards[i+1:]...)
				break
			}
		}
		g.recomputeLayersLocked()
	})
	c := layeredBattlefieldCard(t, g, bear)
	if got := CatalogAbilityKey(c); got != "" {
		t.Errorf("after the Rite left: key %q, want empty", got)
	}
	if c.abilityKey != (abilityKeyStamp{}) {
		t.Errorf("after the Rite left: stamp %+v kept", c.abilityKey)
	}
}
