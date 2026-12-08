package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const tornellanOracle = "a232b511-b521-47e6-a3b7-e4eff0392c22"

func tornellanActivate(t *testing.T, g *game.Game, me uuid.UUID, target game.TargetRef) {
	t.Helper()
	protector := effectstest.PushCatalogPermanent(g, me, "Tornellan Protector", "Creature — Cleric", tornellanOracle, false)
	if err := g.ActivateCatalogAbility(me, protector, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{target}, Strict: true}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

// Each damage event to the creature loses a fresh 1 to 3, and the shield is
// never used up; over enough seeds every X from 1 to 3 turns up.
func TestTornellanProtectorPreventsOneToThreeOfEachDamageToACreature(t *testing.T) {
	seen := map[int]bool{}
	for k := 0; k < 40 && len(seen) < 3; k++ {
		g := effectstest.NewCatalogGame(t)
		g.SetRNGKeyForTest(effectstest.RandomModesKey(byte(k)))
		effectstest.AdvanceToMain(t, g)
		me, opp := g.Seats[0], g.Seats[1]
		wall := effectstest.B12Creature(g, me.ID, "Wall", "Creature — Wall", 0, 20)
		src := effectstest.B12Creature(g, opp.ID, "Shocker", "Creature — Goblin", 1, 1)
		tornellanActivate(t, g, me.ID, game.TargetRef{Kind: game.TargetCard, ID: wall})
		before := 0
		for i := 0; i < 3; i++ {
			effectstest.Pr6Damage(t, g, src, wall, 4)
			after := effectstest.Pr6Marked(g, wall)
			prevented := 4 - (after - before)
			if prevented < 1 || prevented > 3 {
				t.Fatalf("seed %d, hit %d: %d of 4 prevented, want 1 to 3", k, i, prevented)
			}
			seen[prevented] = true
			before = after
		}
	}
	if len(seen) < 3 {
		t.Fatalf("only amounts %v were drawn, want 1, 2 and 3", seen)
	}
}

// A player target: each hit to that player loses 1 to 3, other players are
// untouched, and a 1-damage hit is prevented entirely.
func TestTornellanProtectorShieldsATargetPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp, third := g.Seats[0], g.Seats[1], g.Seats[2]
	src := effectstest.B12Creature(g, opp.ID, "Shocker", "Creature — Goblin", 1, 1)
	tornellanActivate(t, g, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: me.ID})
	hit := func(p *game.Player, n int) int {
		before := p.Life
		g.WithWriteLock(func() {
			if err := g.DealDamageToPlayerForEffect(src, p.ID, n); err != nil {
				t.Fatal(err)
			}
		})
		return before - p.Life
	}
	if lost := hit(me, 1); lost != 0 {
		t.Fatalf("1 damage to me: lost %d, want 0", lost)
	}
	for i := 0; i < 4; i++ {
		if lost := hit(me, 5); lost < 2 || lost > 4 {
			t.Fatalf("5 damage to me: lost %d, want 2 to 4", lost)
		}
	}
	if lost := hit(third, 5); lost != 5 {
		t.Fatalf("another player lost %d of 5, want all of it", lost)
	}
}

// Until end of turn: next turn the creature takes damage in full.
func TestTornellanProtectorEndsAtEndOfTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	wall := effectstest.B12Creature(g, me.ID, "Wall", "Creature — Wall", 0, 20)
	src := effectstest.B12Creature(g, opp.ID, "Shocker", "Creature — Goblin", 1, 1)
	tornellanActivate(t, g, me.ID, game.TargetRef{Kind: game.TargetCard, ID: wall})
	active := g.Turn.ActiveSeat
	for i := 0; i < 40 && g.Turn.ActiveSeat == active; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.Pr6Damage(t, g, src, wall, 4)
	if got := effectstest.Pr6Marked(g, wall); got != 4 {
		t.Fatalf("next turn the Wall has %d damage, want 4", got)
	}
}
