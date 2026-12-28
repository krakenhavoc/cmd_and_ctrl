package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Inspiring Leader's quoted ability is one each commander creature has, so
// the board decides how many tokens-get-+2/+2 there are and whose.
func TestInspiringLeaderIsAnAbilityOfEachCommanderCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Inspiring Leader", "Legendary Enchantment — Background", effectstest.B26InspiringLeaderOracle, 0, 0)
	soldier := func(owner uuid.UUID) uuid.UUID {
		return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Soldier", TypeLine: "Token Creature — Soldier",
			Power: 1, Toughness: 1, Owner: owner, Controller: owner,
		})
	}
	mine, theirs := soldier(me.ID), soldier(opp.ID)
	want := func(when string, wantMine, wantTheirs int) {
		t.Helper()
		if got := effectstest.EffectivePower(t, g, mine); got != wantMine {
			t.Errorf("%s: my token's power is %d, want %d", when, got, wantMine)
		}
		if got := effectstest.EffectivePower(t, g, theirs); got != wantTheirs {
			t.Errorf("%s: the opponent's token's power is %d, want %d", when, got, wantTheirs)
		}
	}

	first := effectstest.B21Commander(g, me.ID, "First Partner", "Legendary Creature — Human", 3, 3)
	want("one commander creature", 3, 1)
	second := effectstest.B21Commander(g, me.ID, "Second Partner", "Legendary Creature — Human", 3, 3)
	want("two partners, each with the ability", 5, 1)

	effectstest.StealForTest(t, g, second, opp.ID)
	want("one partner stolen", 3, 3)

	mutation := effectstest.B12Push(g, me.ID, "Darksteel Mutation", "Enchantment — Aura", "05a4f8ff-49da-42af-add5-6248c4b0644b", 0, 0)
	g.WithWriteLock(func() {
		if err := g.AttachForEffect(mutation, game.TargetRef{Kind: game.TargetCard, ID: first}); err != nil {
			t.Fatalf("attach Darksteel Mutation: %v", err)
		}
	})
	want("the other loses all abilities", 1, 3)
}
