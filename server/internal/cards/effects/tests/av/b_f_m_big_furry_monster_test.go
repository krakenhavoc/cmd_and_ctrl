package testsav

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// b_f_m_big_furry_monster_test.go — S82 S11-15 (#6479), B.F.M. (Big Furry
// Monster) on the owner's Q30 (a) reading: one permanent made of two
// cards, cast together from the hand.

const (
	bfmLeftID  = "8fd7503b-e722-49a7-a8ac-786e7354bc95"
	bfmRightID = "d0bd00f2-91bb-4c9c-a8e7-f8aeadc0bbb9"
	bfmName    = "B.F.M. (Big Furry Monster)"
)

func TestBFMBothHalvesAreFullWithTheirReading(t *testing.T) {
	for _, id := range []string{bfmLeftID, bfmRightID} {
		spec, ok := effects.Lookup(id)
		if !ok {
			t.Fatalf("%s is not registered", id)
		}
		if spec.Name != bfmName || spec.Completeness != effects.CompletenessFull || !spec.CaveatIsReading ||
			len(spec.Caveats) != 1 || !strings.Contains(spec.Caveats[0], "both B.F.M. cards") {
			t.Errorf("%s: %q %s reading=%v caveats %v", id, spec.Name, spec.Completeness, spec.CaveatIsReading, spec.Caveats)
		}
	}
}

func bfmLeftCard(owner uuid.UUID) game.Card {
	return game.Card{
		InstanceID: uuid.New(), OracleID: bfmLeftID, Name: bfmName,
		TypeLine: "Creature — The Biggest, Baddest, Nastiest,", Colors: []string{"B"}, Layout: "normal",
		Owner: owner, Controller: owner,
	}
}

func bfmRightCard(owner uuid.UUID) game.Card {
	return game.Card{
		InstanceID: uuid.New(), OracleID: bfmRightID, Name: bfmName,
		TypeLine: "Scariest Creature You'll Ever See", ManaCost: strings.Repeat("{B}", 15), Colors: []string{"B"}, Layout: "normal",
		Power: 99, Toughness: 99, PrintedPTKnown: true,
		Owner: owner, Controller: owner,
	}
}

// bfmHand puts the halves asked for into the active player's hand, gives
// them fifteen black mana and walks to a main phase.
func bfmHand(t *testing.T, left, right bool) (*game.Game, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	var l, r uuid.UUID
	g.WithWriteLock(func() {
		me.Hand.Cards = nil
		if left {
			c := bfmLeftCard(me.ID)
			l = c.InstanceID
			me.Hand.PushTop(c)
		}
		if right {
			c := bfmRightCard(me.ID)
			r = c.InstanceID
			me.Hand.PushTop(c)
		}
		for i := 0; i < 15; i++ {
			me.ManaPool.AddMana(game.ManaToken{Color: "B"})
		}
	})
	return g, me, l, r
}

func bfmZone(g *game.Game, id uuid.UUID) game.ZoneKind {
	var k game.ZoneKind
	g.ReadSnapshot(func() {
		if z := g.FindCardZoneForEffect(id); z != nil {
			k = z.Kind
		}
	})
	return k
}

func TestBFMCastsBothHalvesAsOneSpellIntoOne99By99Creature(t *testing.T) {
	g, me, left, right := bfmHand(t, true, true)
	if err := g.CastSpell(me.ID, right, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if me.Hand.Contains(left) || me.Hand.Contains(right) {
		t.Fatal("a half is still in the hand")
	}
	if n := me.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana left, want all fifteen spent", n)
	}
	var spell game.Card
	g.ReadSnapshot(func() {
		for _, c := range g.Stack.Cards {
			if c.InstanceID == right {
				spell = c
			}
		}
	})
	if !spell.Combined || spell.Name != bfmName || len(spell.MergedFrom) != 2 {
		t.Fatalf("the spell is not one combined B.F.M.: %q combined=%v parts=%d", spell.Name, spell.Combined, len(spell.MergedFrom))
	}
	effectstest.PassPriorityAroundTable(t, g)
	if bfmZone(g, right) != game.ZoneBattlefield {
		t.Fatalf("B.F.M. is in %q, want the battlefield", bfmZone(g, right))
	}
	lc := effectstest.LayeredCard(t, g, right)
	if lc.Power != 99 || lc.Toughness != 99 || lc.Name != bfmName || !lc.IsCreature() || !lc.HasColor("B") {
		t.Errorf("B.F.M. is %q %d/%d, %q", lc.Name, lc.Power, lc.Toughness, lc.TypeLine)
	}
	if lc.TypeLine != "Creature — The Biggest, Baddest, Nastiest, Scariest Creature You'll Ever See" {
		t.Errorf("type line %q", lc.TypeLine)
	}
	if mv := lc.ManaValue(); mv != 15 {
		t.Errorf("mana value %d, want 15", mv)
	}
	// It leaves as one: both cards go to the same zone.
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(right); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	if !me.Graveyard.Contains(left) || !me.Graveyard.Contains(right) {
		t.Errorf("after it died: left in %q, right in %q, want both in the graveyard", bfmZone(g, left), bfmZone(g, right))
	}
}

func TestBFMCannotBeCastWithoutBothHalvesInHand(t *testing.T) {
	g, me, _, right := bfmHand(t, false, true)
	if err := g.CastSpell(me.ID, right, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("the right half was cast alone")
	}
	g, me, left, _ := bfmHand(t, true, false)
	if err := g.CastSpell(me.ID, left, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("the left half (no mana cost) was cast")
	}
}

func TestBFMCounteredSeparatesIntoTheGraveyard(t *testing.T) {
	g, me, left, right := bfmHand(t, true, true)
	if err := g.CastSpell(me.ID, right, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if err := g.CounterSpell(right, nil); err != nil {
		t.Fatalf("counter: %v", err)
	}
	if !me.Graveyard.Contains(left) || !me.Graveyard.Contains(right) {
		t.Errorf("countered: left in %q, right in %q", bfmZone(g, left), bfmZone(g, right))
	}
}

func TestBFMALoneHalfNeverEntersTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, c := range []game.Card{bfmLeftCard(me.ID), bfmRightCard(me.ID)} {
		id := c.InstanceID
		g.WithWriteLock(func() {
			me.Graveyard.PushTop(c)
			_ = g.ReturnFromGraveyardToBattlefieldKeyedForEffect(id, me.ID, false, game.KeyedTail{})
		})
		if z := bfmZone(g, id); z != game.ZoneGraveyard {
			t.Errorf("a lone half returned to %q, want it left in the graveyard", z)
		}
	}
}

func TestBFMCantBeBlockedExceptByThreeOrMoreCreatures(t *testing.T) {
	g, me, _, right := bfmHand(t, true, true)
	if me.ID != g.Seats[0].ID {
		t.Skip("the attack helper attacks seat 1 from seat 0")
	}
	if err := g.CastSpell(me.ID, right, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	opp := g.Seats[1]
	var walls []uuid.UUID
	for i := 0; i < 3; i++ {
		walls = append(walls, effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 4))
	}
	g.WithWriteLock(func() {
		if c := effectstest.FindBattlefieldCardForTest(g, right); c != nil {
			c.SummonedThisTurn = false
		}
	})
	effectstest.BrAttack(t, g, right)
	effectstest.BrRefusal(t, g.DeclareBlockers([]game.BlockDeclaration{
		{Blocker: walls[0], Attacker: right}, {Blocker: walls[1], Attacker: right},
	}), game.BlockReasonTooFewBlockers)
	if err := g.DeclareBlockers([]game.BlockDeclaration{
		{Blocker: walls[0], Attacker: right}, {Blocker: walls[1], Attacker: right}, {Blocker: walls[2], Attacker: right},
	}); err != nil {
		t.Fatalf("three blockers are legal: %v", err)
	}
}
