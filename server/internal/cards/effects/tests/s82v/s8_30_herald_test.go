package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s8_30_herald_test.go — seam S8-30 (#6479): Herald of Vengeance reads the
// names of the permanents that dealt damage to its controller last turn.

const s830Herald = "c1b840a4-4774-45ab-9aab-13bdfb461e07"

func s830Damage(t *testing.T, g *game.Game, source, player uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(source, player, 1); err != nil {
			t.Fatal(err)
		}
	})
}

func TestS830HeraldDestroysPermanentsNamedLikeLastTurnsDamagers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	a, b, c := g.Seats[0], g.Seats[1], g.Seats[2]
	raider := effectstest.PushVanillaCreature(g, a.ID, "Goblin Raider", 1, 1)
	otherRaider := effectstest.PushVanillaCreature(g, c.ID, "Goblin Raider", 1, 1)
	myRaider := effectstest.PushVanillaCreature(g, b.ID, "Goblin Raider", 1, 1)
	bystander := effectstest.PushVanillaCreature(g, a.ID, "Grizzly Bears", 2, 2)
	pinger := effectstest.PushVanillaCreature(g, a.ID, "Prodigal Pyromancer", 1, 1)
	s830Damage(t, g, raider, b.ID)
	s830Damage(t, g, pinger, c.ID) // dealt to another player: not b's
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.CastAndResolveCreature(t, g, "Herald of Vengeance", "Creature — Angel", s830Herald)
	effectstest.PassPriorityAroundTable(t, g)
	if effects.OnBattlefield(g, raider) || effects.OnBattlefield(g, otherRaider) {
		t.Error("a Goblin Raider an opponent controls survived")
	}
	if !effects.OnBattlefield(g, myRaider) {
		t.Error("Herald destroyed its controller's own Goblin Raider")
	}
	if !effects.OnBattlefield(g, bystander) || !effects.OnBattlefield(g, pinger) {
		t.Error("Herald destroyed a permanent whose name did not damage you last turn")
	}
}

func TestS830HeraldReadsOnlyLastTurnNotThisTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	a, b := g.Seats[0], g.Seats[1]
	raider := effectstest.PushVanillaCreature(g, a.ID, "Goblin Raider", 1, 1)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	s830Damage(t, g, raider, b.ID) // this turn, not last turn
	effectstest.CastAndResolveCreature(t, g, "Herald of Vengeance", "Creature — Angel", s830Herald)
	effectstest.PassPriorityAroundTable(t, g)
	if !effects.OnBattlefield(g, raider) {
		t.Error("Herald read this turn's damage as last turn's")
	}
}

func TestS830HeraldRemembersTheNameOfADamagerThatDied(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	a, b := g.Seats[0], g.Seats[1]
	raider := effectstest.PushVanillaCreature(g, a.ID, "Goblin Raider", 1, 1)
	s830Damage(t, g, raider, b.ID)
	effectstest.AvB9Sacrifice(t, g, raider)
	later := effectstest.PushVanillaCreature(g, a.ID, "Goblin Raider", 1, 1)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.CastAndResolveCreature(t, g, "Herald of Vengeance", "Creature — Angel", s830Herald)
	effectstest.PassPriorityAroundTable(t, g)
	if effects.OnBattlefield(g, later) {
		t.Error("a new Goblin Raider survived though one dealt damage last turn")
	}
}
