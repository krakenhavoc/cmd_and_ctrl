package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// opponents_artifact_activation_test.go — S82 GAP11 seam S11-13 (#6479):
// split second on an activated ability (CR 702.61a, read for an ability),
// and "You may activate abilities of artifacts your opponents control as
// though you control them" (CR 602.2, CR 609.4). The Fearsome Flock's card
// test drives both through the real catalog row.

// s1113Resolved records who controlled each resolution of the rock's
// ability.
var s1113Resolved []uuid.UUID

const (
	s1113Flock = "s1113-flock"
	s1113Rock  = "s1113-rock"
)

// s1113Board is a main phase with a Flock-like permanent of `me`'s and an
// artifact of the opponent's with a draw ability and a Treasure's mana
// ability.
func s1113Board(t *testing.T, level int) (g *Game, me, opp *Player, flock, rock uuid.UUID) {
	t.Helper()
	withCatalogDefs(t, map[string]*CardDef{
		s1113Flock: {ActivatesOpponentsArtifacts: []OpponentsArtifactActivation{{
			Label: "You may activate abilities of artifacts your opponents control as though you control them.",
			While: CounterThreshold{Kind: CounterLevel, AtLeast: 4},
		}}},
		s1113Rock: {
			Activated: []ActivatedAbilityShape{{
				Label: "{1}: You draw a card.",
				Cost:  AbilityCost{Mana: "{1}"},
				Effect: func(_ *Game, item *StackItem) error {
					s1113Resolved = append(s1113Resolved, item.Controller)
					return nil
				},
			}},
			ManaAbilities: []ManaAbilityShape{{TapCost: true, SacrificeCost: true, Produced: "{G}", Label: "{T}, Sacrifice this artifact: Add {G}"}},
		},
	})
	g = newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	me, opp = g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		flock = pushBattlefieldForTest(g, me.ID, "Flock", "Legendary Enchantment", s1113Flock)
		rock = pushBattlefieldForTest(g, opp.ID, "Rock", "Artifact", s1113Rock)
		c, _ := g.battlefieldCardLocked(flock)
		c.Counters = map[string]int{CounterLevel: level}
	})
	s1113Resolved = nil
	return g, me, opp, flock, rock
}

// Below its band the permission is not there: the opponent's artifact is
// theirs alone (CR 602.2).
func TestS1113OpponentsArtifactIsClosedBelowTheBand(t *testing.T) {
	g, me, _, _, rock := s1113Board(t, 3)
	fillPool(g, me, 1)
	if err := g.ActivateCatalogAbility(me.ID, rock, 0, ActivateAbilityParams{}); !errors.Is(err, ErrCardCallerMismatch) {
		t.Errorf("activate below the band = %v, want ErrCardCallerMismatch", err)
	}
	if err := g.ActivateManaAbility(me.ID, rock, 0, ManaAbilityParams{}); !errors.Is(err, ErrCardCallerMismatch) {
		t.Errorf("mana ability below the band = %v, want ErrCardCallerMismatch", err)
	}
}

// At its band the permission opens both kinds of row: the activator pays,
// the stack item is theirs, and the draw is theirs (CR 602.2a, 109.5).
func TestS1113OpponentsArtifactActivatesAsThoughYouControlIt(t *testing.T) {
	g, me, opp, _, rock := s1113Board(t, 4)
	g.WithWriteLock(func() {
		if !g.ReachesOpponentsArtifactForEffect(me.ID, *findBattlefieldCard(g, rock)) {
			t.Fatal("the permission does not reach the opponent's artifact")
		}
		if g.ReachesOpponentsArtifactForEffect(opp.ID, *findBattlefieldCard(g, rock)) {
			t.Error("the artifact's own controller is treated as reaching across")
		}
	})
	fillPool(g, me, 1)
	if err := g.ActivateCatalogAbility(me.ID, rock, 0, ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	var item *StackItem
	for _, it := range g.StackMeta {
		item = it
	}
	if item == nil || item.Controller != me.ID {
		t.Fatalf("stack item = %+v, want one controlled by the activator", item)
	}
	resolveTop(t, g)
	if len(s1113Resolved) != 1 || s1113Resolved[0] != me.ID {
		t.Errorf("resolutions = %v, want one controlled by the activator", s1113Resolved)
	}
	// The Treasure-like mana row: {T}, sacrifice it, the mana is the
	// activator's (CR 609.4: the costs are paid as though they control it).
	if err := g.ActivateManaAbility(me.ID, rock, 0, ManaAbilityParams{}); err != nil {
		t.Fatalf("mana ability: %v", err)
	}
	if me.ManaPool.Total() != 1 || opp.ManaPool.Total() != 0 {
		t.Errorf("pools: activator %d, controller %d; want 1 and 0", me.ManaPool.Total(), opp.ManaPool.Total())
	}
	if findBattlefieldCard(g, rock) != nil {
		t.Error("the artifact was not sacrificed")
	}
	if opp.Graveyard.Size() != 1 {
		t.Errorf("owner's graveyard = %d, want the sacrificed artifact", opp.Graveyard.Size())
	}
}

// The permission reaches only artifacts, and only opponents': a nonartifact
// permanent of the opponent's stays closed.
func TestS1113PermissionReachesOnlyOpponentsArtifacts(t *testing.T) {
	g, me, opp, flock, _ := s1113Board(t, 5)
	g.WithWriteLock(func() {
		bear := pushBattlefieldForTest(g, opp.ID, "Bear", "Creature — Bear", s1113Rock)
		if g.reachesOpponentsArtifactLocked(me.ID, *findBattlefieldCard(g, bear), ZoneBattlefield) {
			t.Error("a nonartifact permanent is reached")
		}
		if g.reachesOpponentsArtifactLocked(me.ID, *findBattlefieldCard(g, flock), ZoneBattlefield) {
			t.Error("the player's own permanent is reached")
		}
	})
}

// Split second on an activated ability: while it is on the stack nobody
// casts or activates a non-mana ability; once it resolves the window is
// open again.
func TestS1113SplitSecondOnAnActivatedAbility(t *testing.T) {
	withCatalogDefs(t, map[string]*CardDef{
		"s1113-leveler": {Activated: []ActivatedAbilityShape{{
			Label:       "Split second level up {1}",
			Cost:        AbilityCost{Mana: "{1}"},
			SplitSecond: true,
			Effect:      func(*Game, *StackItem) error { return nil },
		}}},
	})
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	me, opp := g.Seats[0], g.Seats[1]
	var lv uuid.UUID
	g.WithWriteLock(func() { lv = pushBattlefieldForTest(g, me.ID, "Leveler", "Artifact", "s1113-leveler") })
	fillPool(g, me, 1)
	if err := g.ActivateCatalogAbility(me.ID, lv, 0, ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if !g.SplitSecondActive {
		t.Fatal("split second is not active with the ability on the stack")
	}
	bolt := pushTypedCardToHand(opp, "Lightning Bolt", "Instant")
	if err := g.CastSpell(opp.ID, bolt, CastSpellParams{}); !errors.Is(err, ErrSplitSecondActive) {
		t.Errorf("a spell was cast in response: %v, want ErrSplitSecondActive", err)
	}
	resolveTop(t, g)
	if g.SplitSecondActive {
		t.Error("split second outlived the ability")
	}
}

// ActivateAbilityCostingForEffect (The Kinnan Hirer, Q30): each matching row
// is a real activation paid again; one that can't be paid is not made and
// costs nothing.
func TestS1113ActivateAbilityCostingForEffect(t *testing.T) {
	withCatalogDefs(t, map[string]*CardDef{
		"s1113-drawer": {Activated: []ActivatedAbilityShape{{
			Label:  "{1}: You draw a card.",
			Cost:   AbilityCost{Mana: "{1}"},
			Effect: func(*Game, *StackItem) error { return nil },
		}}},
	})
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	me := g.Seats[0]
	var mine uuid.UUID
	g.WithWriteLock(func() { mine = pushBattlefieldForTest(g, me.ID, "Drawer", "Artifact", "s1113-drawer") })
	g.WithWriteLock(func() {
		if n := g.ActivateAbilityCostingForEffect(me.ID, mine, "{1}"); n != 0 {
			t.Errorf("activated %d with no mana, want 0", n)
		}
		if len(g.StackMeta) != 0 {
			t.Error("an unpaid activation reached the stack")
		}
	})
	fillPool(g, me, 1)
	g.WithWriteLock(func() {
		if n := g.ActivateAbilityCostingForEffect(me.ID, mine, "{1}"); n != 1 {
			t.Errorf("activated %d, want 1", n)
		}
		if n := g.ActivateAbilityCostingForEffect(me.ID, mine, "{2}"); n != 0 {
			t.Errorf("a row of another cost was activated %d times", n)
		}
	})
	if me.ManaPool.Total() != 0 || len(g.StackMeta) != 1 {
		t.Errorf("pool %d, stack %d; want the {1} spent and one item", me.ManaPool.Total(), len(g.StackMeta))
	}
	for _, it := range g.StackMeta {
		if it.Controller != me.ID || it.SourceCardID != mine {
			t.Errorf("stack item %+v, want the activator's activation of the rock", it)
		}
	}
}
