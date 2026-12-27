package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// addendum_copy_test.go — "if you cast this spell during your main phase" on
// a COPY of the spell. A copy made on the stack was never cast (CR 707.10), so
// it does not get the bonus even while it resolves in a main phase. The cast
// original beside it still does.

const (
	addendumFormationOracle = "97435e03-2fff-4fe0-8fa9-69ab0a046a33"
	addendumMightOracle     = "b50a6db0-16ce-4e98-afbd-ec37e1653e7c"
	addendumInsightName     = "Sphinx's Insight"
	addendumAdmonitionName  = "Arrester's Admonition"
)

// copySpell puts a copy of `spell` on the stack for `who`, as Reverberate
// does, with the original's targets.
func copySpell(t *testing.T, g *game.Game, spell, who uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.CopySpellForEffect(spell, who, false, nil); err != nil {
			t.Fatalf("copy: %v", err)
		}
	})
	top := g.Stack.Cards[len(g.Stack.Cards)-1]
	if top.InstanceID == spell || !g.StackMeta[top.InstanceID].IsCopy {
		t.Fatal("no copy on top of the stack")
	}
}

func TestACopyOfUnbreakableFormationGetsNoAddendum(t *testing.T) {
	for _, tc := range []struct {
		name string
		copy bool
	}{{"cast alone", false}, {"cast and copied", true}} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
			spell := effectstest.CastCatalogSpell(t, g, "Unbreakable Formation", "Instant", addendumFormationOracle, nil)
			if tc.copy {
				copySpell(t, g, spell, me.ID)
			}
			effectstest.PassPriorityAroundTable(t, g)
			// One counter, from the spell that was cast.
			if got := effectstest.B12Counter(t, g, bear, game.CounterPlusOne); got != 1 {
				t.Errorf("Bear has %d +1/+1 counters, want 1: only the spell that was cast has addendum", got)
			}
		})
	}
}

func TestACopyOfMightOfOldKrosaIsOnlyPlusTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	spell := effectstest.CastCatalogSpell(t, g, "Might of Old Krosa", "Instant", addendumMightOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	copySpell(t, g, spell, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.EffectivePower(t, g, bear); got != 8 {
		t.Errorf("Bear's power is %d, want 8: 2, +2 from the copy, +4 from the spell that was cast", got)
	}
}

func TestACopyOfSphinxsInsightGainsNoLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	spec := effectstest.SpecNamed(t, addendumInsightName)
	spell := effectstest.CastCatalogSpell(t, g, addendumInsightName, "Instant", spec.OracleID, nil)
	copySpell(t, g, spell, me.ID)
	life, hand := me.Life, me.Hand.Size()
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - hand; got != 4 {
		t.Fatalf("drew %d, want 4: the spell and its copy each draw two", got)
	}
	if got := me.Life - life; got != 2 {
		t.Errorf("gained %d life, want 2: only the spell that was cast has addendum", got)
	}
}

// Arrester's Admonition reads its addendum after the bounce, in a tail that
// runs once the copy has left the stack.
func TestACopyOfArrestersAdmonitionDrawsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	spec := effectstest.SpecNamed(t, addendumAdmonitionName)
	spell := effectstest.CastCatalogSpell(t, g, addendumAdmonitionName, "Instant", spec.OracleID,
		[]game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	copySpell(t, g, spell, me.ID)
	hand := me.Hand.Size()
	// The copy bounces the Bear; the original then has no legal target.
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Fatal("the Bear was not returned")
	}
	if got := me.Hand.Size() - hand; got != 0 {
		t.Errorf("drew %d, want 0: the copy that resolved was never cast", got)
	}
}

// Emergency Powers offers its addendum at the end of a chain that carries who
// it is offered to.
func TestACopyOfEmergencyPowersPutsNothingOntoTheBattlefield(t *testing.T) {
	for _, tc := range []struct {
		name string
		copy bool
		want bool
	}{{"cast", false, true}, {"copy", true, false}} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			for range 200 {
				effectstest.PushLibraryCardForTest(me, game.Card{Name: "Rock", TypeLine: "Artifact", ManaCost: "{1}"})
			}
			spell := effectstest.CastCatalogSpell(t, g, "Emergency Powers", "Instant", effectstest.SpecNamed(t, "Emergency Powers").OracleID, nil)
			if tc.copy {
				copySpell(t, g, spell, me.ID)
			}
			// Only the top object resolves.
			before := g.Stack.Size()
			for g.Stack.Size() == before && len(g.PendingChoices) == 0 {
				if err := g.PassPriority(); err != nil {
					t.Fatal(err)
				}
			}
			offered := false
			for _, c := range g.PendingChoices {
				offered = offered || (c != nil && c.Chooser == me.ID)
			}
			if offered != tc.want {
				t.Errorf("offered a card from hand: %v, want %v", offered, tc.want)
			}
		})
	}
}
