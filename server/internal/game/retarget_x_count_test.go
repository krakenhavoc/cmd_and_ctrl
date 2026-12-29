package game

import (
	"testing"

	"github.com/google/uuid"
)

// retarget_x_count_test.go — #10009: a spell whose target count is its
// announced X (CountFromX, "up to X target …" with UpToX) keeps that
// count at a CR 115.7 retarget. itemAnnouncedClauses read the clause's
// printed Min/Max (1/1) instead of X, so every new target for a spell
// announced with two or more targets failed the count gate with
// ErrInvalidParam: a Deflecting Swat on Pest Infestation (X=2) wedged a
// bot table (judged130, seed 13010100, turn 13).

const (
	retargetUpToXOracle  = "test-retarget-up-to-x-creatures"
	retargetExactXOracle = "test-retarget-x-creatures"
)

func xCreatureSpec(upTo bool) *TargetSpec {
	s := oneCreatureSpec()
	s.Label = "X target creatures"
	s.CountFromX = true
	s.UpToX = upTo
	return s
}

func retargetXSpecs(t *testing.T) {
	t.Helper()
	withCatalogTargetSpec(t, func(oracleID string) *TargetSpec {
		switch oracleID {
		case retargetUpToXOracle:
			return xCreatureSpec(true)
		case retargetExactXOracle:
			return xCreatureSpec(false)
		}
		return nil
	})
}

func castTargetedX(t *testing.T, g *Game, caster *Player, oracle string, x int, targets []TargetRef) *StackItem {
	t.Helper()
	c := NewCard("Test X Spell", caster.ID)
	c.TypeLine = "Sorcery"
	c.ManaCost = "{X}"
	c.OracleID = oracle
	c.Controller = caster.ID
	caster.Hand.PushTop(c)
	if err := g.CastSpell(caster.ID, c.InstanceID, CastSpellParams{Targets: targets, XValue: x}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	item := g.StackMeta[c.InstanceID]
	if item == nil {
		t.Fatal("spell did not reach the stack")
	}
	return item
}

func TestChooseNewTargetsKeepsAnXCountedSpellsCount(t *testing.T) {
	for _, tc := range []struct {
		name   string
		oracle string
	}{
		{"up to X", retargetUpToXOracle},
		{"exactly X", retargetExactXOracle},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newActiveGame(t)
			retargetXSpecs(t)
			advanceTo(t, g, StepPrecombatMain)
			me, opp := g.Seats[0], g.Seats[1]
			a := pushRetargetCreature(g, opp, "A")
			b := pushRetargetCreature(g, opp, "B")
			c := pushRetargetCreature(g, me, "C")

			item := castTargetedX(t, g, me, tc.oracle, 2, []TargetRef{
				{Kind: TargetCard, ID: a},
				{Kind: TargetCard, ID: b},
			})
			g.WithWriteLock(func() {
				if err := g.OfferRetargetForEffect(RetargetOffer{
					ItemID: item.ID, Chooser: opp.ID, Policy: RetargetChooseNew, Optional: true,
					Reason: "Deflecting Swat — choose a new target",
				}); err != nil {
					t.Fatalf("OfferRetargetForEffect: %v", err)
				}
			})
			first := findRetargetPrompt(g, opp.ID)
			if first == nil || first.RetargetSlot != 0 {
				t.Fatalf("first prompt = %+v, want slot 0", first)
			}
			if !hasUUID(first.PickTargetCards, c) {
				t.Fatalf("slot 0 alternatives = %v, want C", first.PickTargetCards)
			}
			// Every alternative the prompt offers must be accepted.
			if err := g.ResolveRetarget(first.ID, opp.ID,
				[]TargetRef{{Kind: TargetCard, ID: c}}); err != nil {
				t.Fatalf("slot 0 to an offered alternative: %v", err)
			}
			if p := findRetargetPrompt(g, opp.ID); p != nil {
				if err := g.ResolveRetarget(p.ID, opp.ID, nil); err != nil {
					t.Fatalf("slot 1 decline: %v", err)
				}
			}
			got := g.StackMeta[item.ID].Targets
			if len(got) != 2 || got[0].ID != c || got[1].ID != b {
				t.Errorf("targets = %+v, want [C B]", got)
			}
		})
	}
}

// The count still binds: a retarget cannot add a third target to an X=2
// spell, through the shared CR 115.7 gate.
func TestRetargetCannotGrowAnXCountedSpell(t *testing.T) {
	g := newActiveGame(t)
	retargetXSpecs(t)
	advanceTo(t, g, StepPrecombatMain)
	me, opp := g.Seats[0], g.Seats[1]
	a := pushRetargetCreature(g, opp, "A")
	b := pushRetargetCreature(g, opp, "B")
	c := pushRetargetCreature(g, opp, "C")
	item := castTargetedX(t, g, me, retargetUpToXOracle, 2, []TargetRef{
		{Kind: TargetCard, ID: a},
		{Kind: TargetCard, ID: b},
	})
	next := []TargetRef{{Kind: TargetCard, ID: a}, {Kind: TargetCard, ID: b}, {Kind: TargetCard, ID: c}}
	var err error
	g.WithWriteLock(func() {
		err = g.retargetStackItemLocked(item.ID, opp.ID, uuid.Nil, RetargetChooseNew, next)
	})
	if err == nil {
		t.Fatal("a retarget grew an X=2 spell to three targets")
	}
}
