package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// double_team_test.go — S7-15 (#6479): double team as a canonical,
// cumulative triggered keyword derived from the ability list. When the
// creature attacks, if it's not a token, its controller conjures a
// duplicate of it into their hand, then both cards perpetually lose
// double team.

func TestDoubleTeamIsCumulativeAndCanonical(t *testing.T) {
	if kw, ok := CanonicalKeyword("Double team"); !ok || kw != KeywordDoubleTeam {
		t.Errorf("CanonicalKeyword(\"Double team\") = %q, %v", kw, ok)
	}
	if !KeywordIsCumulative(KeywordDoubleTeam) {
		t.Error("double team is not cumulative; CR 113.2c makes each instance function independently")
	}
	printed := Card{Name: "Twins", TypeLine: "Creature — Human", Keywords: []string{KeywordDoubleTeam}}
	trigs := TriggersForCard(printed)
	if len(trigs) != 1 || trigs[0].Keyword != KeywordDoubleTeam {
		t.Fatalf("a printed double team has triggers %+v, want one double team trigger", trigs)
	}
	eff := printed.printedCharacteristic()
	eff.Abilities = AppendKeywordAbility(eff.Abilities, KeywordDoubleTeam)
	granted := printed
	granted.effective = &eff
	if n := len(TriggersForCard(granted)); n != 2 {
		t.Errorf("printed + granted double team = %d triggers, want 2", n)
	}
}

// doubleTeamItems is every double team trigger queued or on the stack.
func doubleTeamItems(g *Game) []*StackItem {
	var out []*StackItem
	g.ReadSnapshot(func() {
		for _, it := range g.PendingTriggers {
			if it != nil && it.Body == doubleTeamKey {
				out = append(out, it)
			}
		}
		for _, it := range g.StackMeta {
			if it != nil && it.Body == doubleTeamKey {
				out = append(out, it)
			}
		}
	})
	return out
}

func resolveDoubleTeamItems(t *testing.T, g *Game, n int) {
	t.Helper()
	g.WithWriteLock(func() { g.drainPendingTriggersAPNAPLocked() })
	g.WithWriteLock(func() {
		for i := 0; i < n; i++ {
			g.resolveTopAbilityLocked()
		}
	})
}

func doubleTeamAttackerForTest(g *Game, owner uuid.UUID) uuid.UUID {
	id := attackerForTest(g, owner)
	g.WithWriteLock(func() {
		c := findBattlefieldCard(g, id)
		c.Keywords = []string{KeywordDoubleTeam}
		c.OracleID = "twins-oracle"
		c.stampPrinted()
		g.layerVersion.Add(1)
		g.recomputeLayersLocked()
	})
	return id
}

// The attack conjures one duplicate into the controller's hand; the
// duplicate has the printed values and so had double team, and both it
// and the attacker perpetually lose it. The next attack triggers
// nothing.
func TestDoubleTeamConjuresADuplicateAndBothLoseIt(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	twins := doubleTeamAttackerForTest(g, me.ID)
	if n := DoubleTeamCount(findBattlefieldCard(g, twins)); n != 1 {
		t.Fatalf("attacker has %d double team instances, want 1", n)
	}
	handBefore := me.Hand.Size()
	declareAndLock(t, g, opp.ID, twins)
	if n := len(doubleTeamItems(g)); n != 1 {
		t.Fatalf("%d double team triggers, want 1", n)
	}
	resolveDoubleTeamItems(t, g, 1)
	if me.Hand.Size() != handBefore+1 {
		t.Fatalf("hand holds %d cards, want %d", me.Hand.Size(), handBefore+1)
	}
	dup := me.Hand.Cards[me.Hand.Size()-1]
	if dup.InstanceID == twins || dup.OracleID != "twins-oracle" || !dup.Conjured || dup.Owner != me.ID {
		t.Fatalf("hand's top card is not a conjured duplicate of the attacker: %+v", dup)
	}
	if slices.Contains(dup.Effective().Abilities, KeywordDoubleTeam) {
		t.Errorf("the duplicate still has double team: %v", dup.Effective().Abilities)
	}
	var orig Card
	g.WithWriteLock(func() {
		g.recomputeLayersLocked()
		orig = *findBattlefieldCard(g, twins)
	})
	if DoubleTeamCount(&orig) != 0 {
		t.Errorf("the attacker still has double team: %v", orig.Effective().Abilities)
	}
	if n := len(TriggersForCard(orig)); n != 0 {
		t.Errorf("the attacker still has %d keyword triggers", n)
	}
}

// A token with double team never triggers (the intervening "if it's not
// a token", CR 603.4).
func TestDoubleTeamTokenDoesNotTrigger(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	tok := doubleTeamAttackerForTest(g, me.ID)
	g.WithWriteLock(func() {
		c := findBattlefieldCard(g, tok)
		c.TypeLine = "Token Creature — Human"
		c.stampPrinted()
		g.layerVersion.Add(1)
		g.recomputeLayersLocked()
	})
	declareAndLock(t, g, opp.ID, tok)
	if n := len(doubleTeamItems(g)); n != 0 {
		t.Fatalf("a token's double team triggered %d times", n)
	}
}

// A card that perpetually lost double team and later perpetually gains
// it again (Sworn to the Legion) has it: the later gain is a timestamped
// grant the earlier loss does not take.
func TestDoubleTeamRegainedAfterPerpetualLoss(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	twins := doubleTeamAttackerForTest(g, me.ID)
	g.WithWriteLock(func() {
		if err := g.LoseKeywordPerpetuallyForEffect(twins, "test", KeywordDoubleTeam); err != nil {
			t.Fatal(err)
		}
	})
	if n := DoubleTeamCount(findBattlefieldCard(g, twins)); n != 0 {
		t.Fatalf("after the loss: %d instances", n)
	}
	g.WithWriteLock(func() {
		if err := g.GainKeywordPerpetuallyForEffect(twins, KeywordDoubleTeam); err != nil {
			t.Fatal(err)
		}
	})
	if n := DoubleTeamCount(findBattlefieldCard(g, twins)); n != 1 {
		t.Fatalf("after the regain: %d instances, want 1", n)
	}
}

// A perpetual keyword loss is a recordable perpetual change, so a restore
// point carrying one is not refused.
func TestPerpetualKeywordLossIsARestorableKind(t *testing.T) {
	if !PerpetualModKindAllowed(ModRemoveKeywords) {
		t.Fatal("removeKeywords is not a perpetual change")
	}
	cs := []cardSnapshot{{Perpetual: []PerpetualMod{{Mod: RemoveKeywordsMod(KeywordDoubleTeam), Timestamp: 1}}}}
	if u := unknownPerpetualKeys(cs); len(u) != 0 {
		t.Errorf("unknown keys %v", u)
	}
}
