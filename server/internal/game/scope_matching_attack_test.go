package game

import (
	"testing"

	"github.com/google/uuid"
)

// scope_matching_attack_test.go — Walking Desecration: an attack
// requirement over a query-filtered set ("creatures of the creature type of
// your choice attack this turn if able"), folded after the layer pass and
// read live (CR 611.2c).

func goblinQuery() PermanentQuery { return PermanentQuery{Subtypes: []string{"Goblin"}} }

func hasAttackRequirement(t *testing.T, g *Game, id uuid.UUID) bool {
	t.Helper()
	return len(scopedEffectChar(t, g, id).AttackRequirements) > 0
}

func TestMatchingScopeAttackRequirementCoversTheTypeLive(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	goblin := pushCombatant(t, g, me, "Goblin", 1, 1)
	elf := pushCombatant(t, g, opp, "Elf", 1, 1)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			switch g.Battlefield.Cards[i].InstanceID {
			case goblin:
				g.Battlefield.Cards[i].TypeLine = "Creature — Goblin"
			case elf:
				g.Battlefield.Cards[i].TypeLine = "Creature — Elf"
			}
		}
		if !g.AttackThisTurnIfAbleMatchingForEffect(uuid.Nil, me.ID, []PermanentQuery{goblinQuery()}, "Goblins attack this turn if able") {
			t.Fatal("registered nothing")
		}
		g.layerVersion.Add(1)
	})
	late := pushCombatant(t, g, opp, "Late Goblin", 1, 1)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == late {
				g.Battlefield.Cards[i].TypeLine = "Creature — Goblin"
			}
		}
		g.layerVersion.Add(1)
	})
	for _, tc := range []struct {
		id   uuid.UUID
		name string
		want bool
	}{{goblin, "my Goblin", true}, {late, "their late Goblin", true}, {elf, "their Elf", false}} {
		if got := hasAttackRequirement(t, g, tc.id); got != tc.want {
			t.Errorf("%s: requirement %v, want %v", tc.name, got, tc.want)
		}
	}
	_, restored := roundTrip(t, g)
	if !hasAttackRequirement(t, restored, goblin) {
		t.Error("the requirement was lost across a snapshot restore")
	}
}

func TestMatchingScopeAttackRequirementNeedsAQuery(t *testing.T) {
	g := newActiveGame(t)
	g.WithWriteLock(func() {
		if g.AttackThisTurnIfAbleMatchingForEffect(uuid.Nil, g.Seats[0].ID, nil, "nothing") {
			t.Error("registered a requirement with no filter")
		}
	})
}
