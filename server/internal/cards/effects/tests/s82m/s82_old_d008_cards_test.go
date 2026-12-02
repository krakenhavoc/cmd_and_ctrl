package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d008_cards_test.go — Torment, gap batch d008 (#5612, S82 OLD).
// Every test plays the real catalog entry through the engine.

const oldD008Vengeful = "55d01851-2669-4552-b580-088e445ac30c"

func TestOldD008VengefulDreamsIsRegisteredAndWhole(t *testing.T) {
	spec, ok := effects.Lookup(oldD008Vengeful)
	if !ok {
		t.Fatal("Vengeful Dreams is not registered")
	}
	if spec.Name != "Vengeful Dreams" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

func TestOldD008VengefulDreamsDiscardsXAndExilesXAttackers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	a := effectstest.B12Creature(g, opp.ID, "Attacker A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, opp.ID, "Attacker B", "Creature — Bear", 2, 2)
	idle := effectstest.B12Creature(g, opp.ID, "Idle Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if id := g.Battlefield.Cards[i].InstanceID; id == a || id == b {
				g.Battlefield.Cards[i].AttackingTarget = me.ID
			}
		}
	})
	fodder := []uuid.UUID{effectstest.HandCard(me, "Fodder", "Sorcery"), effectstest.HandCard(me, "Fodder", "Sorcery")}
	cast := func(params game.CastSpellParams) error {
		id := uuid.New()
		g.WithWriteLock(func() {
			me.Hand.PushTop(game.Card{InstanceID: id, Name: "Vengeful Dreams", TypeLine: "Instant", ManaCost: "{0}", OracleID: oldD008Vengeful, Owner: me.ID, Controller: me.ID})
		})
		params.Strict = true
		return g.CastSpell(me.ID, id, params)
	}
	if err := cast(game.CastSpellParams{XValue: 2, DiscardIDs: fodder, Targets: effectstest.CardTargets(a, idle)}); err == nil {
		t.Fatal("targeted a creature that is not attacking")
	}
	if err := cast(game.CastSpellParams{XValue: 2, DiscardIDs: fodder[:1], Targets: effectstest.CardTargets(a, b)}); err == nil {
		t.Fatal("cast with X = 2 and one discard")
	}
	if err := cast(game.CastSpellParams{XValue: 2, DiscardIDs: fodder, Targets: effectstest.CardTargets(a, b)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(a) || !g.Exile.Contains(b) {
		t.Error("the two attackers were not exiled")
	}
	if !g.Battlefield.Contains(idle) {
		t.Error("the idle creature was exiled")
	}
	if !me.Graveyard.Contains(fodder[0]) || !me.Graveyard.Contains(fodder[1]) {
		t.Error("the discarded cards are not in the graveyard")
	}
}
