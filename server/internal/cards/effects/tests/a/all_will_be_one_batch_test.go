package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// all_will_be_one_batch_test.go — "whenever you put one or more counters on a
// permanent or player … that much damage": counters put on one permanent or
// player at the same time are one placement (CR 603.2c), whatever their kinds
// and however many sources put them there, so one trigger for their total.

const awboBatchOracle = "477374dc-042c-48f7-9ebe-99c15d8ae04f"

// awboTargets answers every target pick All Will Be One asks for with opp and
// returns how many it asked for.
func awboTargets(t *testing.T, g *game.Game, me, opp uuid.UUID) int {
	t.Helper()
	n := 0
	for i := 0; i < 8; i++ {
		effectstest.PassPriorityAroundTable(t, g)
		for effectstest.LatestPickTarget(g, me) != nil {
			effectstest.PickPlayer(t, g, me, opp)
			n++
		}
		if effectstest.StackFullyEmpty(g) {
			return n
		}
	}
	t.Fatal("the triggers did not settle")
	return n
}

// Two creatures with infect connect with one player: the poison is put on the
// player as a single event (the card's ruling), so one trigger for 4.
func TestAllWillBeOneSeesTwoInfectAttackersAsOnePlacement(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, other := g.Seats[0], g.Seats[1], g.Seats[2]
	effectstest.PushCatalogPermanent(g, me.ID, "All Will Be One", "Enchantment", awboBatchOracle, false)
	var attackers []uuid.UUID
	for range 2 {
		attackers = append(attackers, effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Infector", TypeLine: "Creature — Phyrexian",
			Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID, Keywords: []string{"infect"},
		}))
	}
	life := other.Life
	effectstest.Pr7bAttack(t, g, opp.ID, attackers...)
	effectstest.Pr7bDamageStep(t, g)
	got := awboTargets(t, g, me.ID, other.ID)
	if got != 1 {
		t.Errorf("All Will Be One triggered %d times, want once: the poison is a single event", got)
	}
	if lost := life - other.Life; lost != 4 {
		t.Errorf("dealt %d damage, want 4: all the poison put on the player", lost)
	}
}

// Proliferating a permanent with two kinds of counter puts one of each on it
// at the same time: one trigger for 2, not two for 1.
func TestAllWillBeOneSeesTwoKindsOnOnePermanentAsOnePlacement(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.PushCounterCreature(g, me.ID, "Bear", game.CounterPlusOne, 1)
	ox := effectstest.PushCounterCreature(g, me.ID, "Ox", game.CounterPlusOne, 1)
	if err := g.AddCounter(bear, game.CounterFlying, 1); err != nil {
		t.Fatal(err)
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "All Will Be One", "Enchantment", awboBatchOracle, false)
	life := opp.Life
	effectstest.CastCatalogSpell(t, g, "Steady Progress", "Instant", effectstest.SteadyProgressOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerProliferate(t, g, bear, ox)
	// One trigger for each permanent: the Bear's for 2, the Ox's for 1.
	if got := awboTargets(t, g, me.ID, opp.ID); got != 2 {
		t.Errorf("All Will Be One triggered %d times, want 2: one for each permanent", got)
	}
	if lost := life - opp.Life; lost != 3 {
		t.Errorf("dealt %d damage, want 3", lost)
	}
}
