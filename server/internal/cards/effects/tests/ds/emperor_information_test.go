package testsds

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	coatOfArmsOracle  = "5f7f133e-58ea-41ab-b1be-be4b400fac4c"
	airborneAidOracle = "7f715f72-5444-4ab3-a6ca-3d5bfd0d4851"
)

func powerOf(g *game.Game, id uuid.UUID) (p int) {
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		if c, ok := g.LookupCardForEffect(id); ok {
			p = c.CurrentPower()
		}
	})
	return p
}

// CR 801.11 (#9148) and both of its examples: "Alex controls Coat of
// Arms ... Coat of Arms will boost Alex's creatures based only on what
// creatures are controlled by Alex, the player to Alex's left, and the
// player to Alex's right. It won't take other creatures into account."
// And: "Rob is sitting to the right of Alex. Coat of Arms will boost Rob's
// creatures based on what creatures are controlled by players within
// Alex's range of influence, including the player sitting to Alex's left,
// who's out of Rob's range of influence." Alex is a general with range 1
// on seat 0, so Rob is seat 5 and the player to Alex's left seat 1.
func TestEmperorCoatOfArmsCountsOnlyWithinRange(t *testing.T) {
	g := effectstest.NewEmperorCatalogGame(t)
	alex, left, rob, far := g.Seats[0], g.Seats[1], g.Seats[5], g.Seats[3]
	bear := func(p *game.Player, name string) uuid.UUID {
		return effectstest.PushWipeCreature(g, p.ID, name, "Creature — Bear", 1, 1)
	}
	mine, lefts, robs := bear(alex, "Alex's Bear"), bear(left, "Left Bear"), bear(rob, "Rob's Bear")
	bear(far, "Far Bear")
	bear(far, "Far Bear Two")
	effectstest.PushCatalogPermanent(g, alex.ID, "Coat of Arms", "Artifact", coatOfArmsOracle, false)

	// Each in-range Bear sees the two other in-range Bears; the far
	// player's two Bears are out of Alex's range, so they count for no
	// one, and Rob's Bear counts the Bear to Alex's left though that
	// player is out of Rob's range.
	for name, id := range map[string]uuid.UUID{"Alex's": mine, "the left player's": lefts, "Rob's": robs} {
		if got := powerOf(g, id); got != 3 {
			t.Errorf("%s Bear has power %d, want 3 (1 + the two other Bears in Alex's range)", name, got)
		}
	}

	// Off the variant it counts the whole table.
	ffa := effectstest.NewCatalogGame(t)
	var ids []uuid.UUID
	for _, p := range ffa.Seats {
		ids = append(ids, effectstest.PushWipeCreature(ffa, p.ID, "Bear", "Creature — Bear", 1, 1))
	}
	effectstest.PushCatalogPermanent(ffa, ffa.Seats[0].ID, "Coat of Arms", "Artifact", coatOfArmsOracle, false)
	if got, want := powerOf(ffa, ids[0]), len(ids); got != want {
		t.Errorf("a free-for-all table: power %d, want %d", got, want)
	}
}

// The same rule for a spell's count: a general's Airborne Aid ("Draw a
// card for each Bird on the battlefield") counts the Birds within their
// range only.
func TestEmperorAirborneAidCountsOnlyWithinRange(t *testing.T) {
	g := emperorGeneralTurn(t)
	me := g.Turn.ActiveSeat
	at := func(k int) uuid.UUID { return g.Seats[(me+k)%6].ID }
	for _, k := range []int{0, 1, 5, 2, 3, 3, 4} {
		effectstest.PushWipeCreature(g, at(k), "Bird", "Creature — Bird", 1, 1)
	}
	caster := g.Seats[me]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	before := caster.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Airborne Aid", "Sorcery", airborneAidOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if got := caster.Hand.Size() - before; got != 3 {
		t.Errorf("drew %d, want 3 (the Birds of the general and the players on either side)", got)
	}
}
