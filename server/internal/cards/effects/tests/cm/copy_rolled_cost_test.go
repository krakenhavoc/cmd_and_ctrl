package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Clay Golem: "{6}, Roll a d8: Monstrosity X, where X is the result." A copy of
// the ability uses the result rolled to pay the original's cost (CR 707.10).
// Losing it is worse than no copy: the copy resolves first with X = 0, the
// Golem becomes monstrous with no counters, and the original then does nothing.

const copyRolledClayGolem = "8773c2ea-ef41-4403-bb52-07f0d70d9bbe"

func TestACopyOfClayGolemsAbilityKeepsTheRoll(t *testing.T) {
	for _, copied := range []bool{false, true} { // false is the control, passes today
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		golem := effectstest.B12Push(g, me.ID, "Clay Golem", "Artifact Creature — Golem", copyRolledClayGolem, 4, 4)
		if err := g.ActivateCatalogAbility(me.ID, golem, 0, game.ActivateAbilityParams{}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		var ability uuid.UUID
		x := 0
		for id, it := range g.StackMeta {
			if it != nil && it.Kind == game.StackItemActivated && it.SourceCardID == golem {
				ability = id
				for _, r := range it.Paid.Rolled {
					x += r
				}
			}
		}
		if ability == uuid.Nil || x < 1 {
			t.Fatalf("the ability is not on the stack with its roll (roll %d)", x)
		}
		if copied {
			g.WithWriteLock(func() {
				if err := g.CopyAbilityForEffect(ability, me.ID, false); err != nil {
					t.Fatalf("copy: %v", err)
				}
			})
		}
		effectstest.PassPriorityAroundTable(t, g) // stops at Berserk's target prompt
		if n := effectstest.CounterCount(g, golem, game.CounterPlusOne); n != x {
			t.Errorf("copied %v: %d +1/+1 counters, want %d (the roll)", copied, n, x)
		}
	}
}

// Jester's Scepter: "Put a card exiled with this artifact into its owner's
// graveyard: Counter target spell if it has the same name as that card." The
// copy's "that card" is the one the original's cost put there.
func TestACopyOfJestersScepterReadsTheCardTheCostMoved(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	var top uuid.UUID
	for i := 0; i < 5; i++ {
		c := game.NewCard("Named Bear", opp.ID)
		c.TypeLine = "Creature — Bear"
		opp.Library.PushTop(c)
		top = c.InstanceID
	}
	scepter := effectstest.CastCatalogSpell(t, g, "Jester's Scepter", "Artifact", "396b943c-b45d-4e5b-a9c1-f70bc603ee9f", nil)
	effectstest.PassUntilSpellResolves(t, g)
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	spell := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: spell, Name: "Named Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.FloatMana(t, g, me, "{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, scepter, 0, game.ActivateAbilityParams{
		Strict: true, ExileIDs: []uuid.UUID{top}, Targets: effectstest.CardRefs(spell),
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	var ability uuid.UUID
	for id, it := range g.StackMeta {
		if it != nil && it.Kind == game.StackItemActivated && it.SourceCardID == scepter {
			ability = id
		}
	}
	g.WithWriteLock(func() {
		if err := g.CopyAbilityForEffect(ability, me.ID, false); err != nil {
			t.Fatalf("copy: %v", err)
		}
		if err := g.CounterTargetForEffect(ability); err != nil {
			t.Fatalf("counter the original: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(spell) {
		t.Error("the copy did not counter the spell with that card's name")
	}
}
