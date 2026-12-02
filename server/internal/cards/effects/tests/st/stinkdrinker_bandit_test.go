package testsst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const stinkdrinkerOracle = "dadae60e-b91e-435f-85e0-518dfa419530"

func TestStinkdrinkerBanditIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(stinkdrinkerOracle)
	if !ok || spec.Name != "Stinkdrinker Bandit" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Stinkdrinker Bandit: ok %v, spec %+v", ok, spec)
	}
	if len(spec.AlternativeCosts) != 1 {
		t.Errorf("prowl: %d alternative costs, want 1", len(spec.AlternativeCosts))
	}
}

func stinkdrinkerPT(t *testing.T, g *game.Game, id uuid.UUID) (int, int) {
	t.Helper()
	var p, tough int
	found := false
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id {
				p, tough, found = c.CurrentPower(), c.CurrentToughness(), true
			}
		}
	})
	if !found {
		t.Fatalf("%s left the battlefield", id)
	}
	return p, tough
}

// Each unblocked Rogue its controller controls triggers it once and gets
// +2/+1; a blocked Rogue and an unblocked non-Rogue get nothing.
func TestStinkdrinkerBanditPumpsEachUnblockedRogue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bandit := effectstest.B12Push(g, me.ID, "Stinkdrinker Bandit", "Creature — Goblin Rogue", stinkdrinkerOracle, 2, 1)
	rogue := effectstest.B12Creature(g, me.ID, "Rogue", "Creature — Human Rogue", 1, 1)
	blockedRogue := effectstest.B12Creature(g, me.ID, "Blocked Rogue", "Creature — Elf Rogue", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	wall := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 4)
	effectstest.AttackInto(t, g, map[uuid.UUID]uuid.UUID{bandit: opp.ID, rogue: opp.ID, blockedRogue: opp.ID, bear: opp.ID})
	if err := g.DeclareBlocker(wall, blockedRogue); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	effectstest.LockInBlocks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for _, tc := range []struct {
		id     uuid.UUID
		name   string
		p, tgh int
	}{
		{bandit, "the Bandit (a Rogue itself)", 4, 2},
		{rogue, "the unblocked Rogue", 3, 2},
		{blockedRogue, "the blocked Rogue", 1, 1},
		{bear, "the unblocked Bear", 2, 2},
	} {
		if p, tgh := stinkdrinkerPT(t, g, tc.id); p != tc.p || tgh != tc.tgh {
			t.Errorf("%s is %d/%d, want %d/%d", tc.name, p, tgh, tc.p, tc.tgh)
		}
	}
}

// "A Rogue you control": an opponent's unblocked Rogue does not trigger it.
func TestStinkdrinkerBanditIgnoresOpponentsRogues(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, opp.ID, "Stinkdrinker Bandit", "Creature — Goblin Rogue", stinkdrinkerOracle, 2, 1)
	rogue := effectstest.B12Creature(g, me.ID, "Rogue", "Creature — Human Rogue", 1, 1)
	effectstest.AttackInto(t, g, map[uuid.UUID]uuid.UUID{rogue: opp.ID})
	effectstest.LockInBlocks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tgh := stinkdrinkerPT(t, g, rogue); p != 1 || tgh != 1 {
		t.Errorf("an opponent's Bandit pumped my Rogue to %d/%d", p, tgh)
	}
}
