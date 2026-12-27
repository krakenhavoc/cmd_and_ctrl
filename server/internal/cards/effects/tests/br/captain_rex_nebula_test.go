package testsbr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const captainRexNebulaOracle = "984adc49-421b-488f-b316-ed7323c5735b"

// captainRexTable puts Captain Rex Nebula and a mana value 2 Bear on the
// active player's battlefield, and resolves the combat trigger on the Bear.
func captainRexTable(t *testing.T, key int) (*game.Game, *game.Player, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	g.SetRNGKeyForTest(effectstest.D5681SearchKey(key))
	me := g.Seats[0]
	opp := g.Seats[1]
	rex := effectstest.PushCatalogPermanent(g, me.ID, "Captain Rex Nebula", "Legendary Creature — Human Pilot Employee", captainRexNebulaOracle, false)
	bear := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Legendary Creature — Bear",
		ManaCost: "{1}{G}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(g, rex)
		c.Power, c.Toughness = 2, 2
	})
	effectstest.AdvanceToStepInTurn(t, g, game.StepBeginCombat)
	effectstest.PickTriggerTarget(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, opp, rex, bear
}

func TestCaptainRexNebulaMakesAVehicleWithCrewTwo(t *testing.T) {
	g, me, _, rex, bear := captainRexTable(t, 0)
	c := effectstest.LayeredCard(t, g, bear)
	e := c.Effective()
	if c.IsCreature() || len(e.Types) != 1 || e.Types[0] != "Artifact" {
		t.Fatalf("types %v, want only Artifact", e.Types)
	}
	if !c.HasSubtype("Vehicle") || c.HasSubtype("Bear") || !c.IsLegendary() {
		t.Fatalf("subtypes %v supertypes %v, want a legendary Vehicle", e.Subtypes, e.Supertypes)
	}
	idx, ref := effectstest.BeGrantedRow(t, g, bear, "Crew 2")
	if idx < 0 {
		t.Fatal("no crew 2")
	}
	if err := g.ActivateCatalogAbility(me.ID, bear, idx, game.ActivateAbilityParams{Strict: true, Ref: ref, CrewIDs: []uuid.UUID{rex}}); err != nil {
		t.Fatalf("crew 2: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c = effectstest.LayeredCard(t, g, bear)
	if !c.IsCreature() || !c.IsArtifact() || c.Effective().Power != 2 || c.Effective().Toughness != 2 {
		t.Fatalf("crewed: types %v, %d/%d; want a 2/2 artifact creature", c.Effective().Types, c.Effective().Power, c.Effective().Toughness)
	}
	// Until end of turn only.
	active := g.Turn.ActiveSeat
	for i := 0; i < 40 && g.Turn.ActiveSeat == active; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	c = effectstest.LayeredCard(t, g, bear)
	if !c.IsCreature() || c.IsArtifact() || !c.HasSubtype("Bear") {
		t.Fatalf("next turn: types %v subtypes %v, want the Bear again", c.Effective().Types, c.Effective().Subtypes)
	}
}

// Crash Land rolls once per damage instance; on a roll equal to the
// Vehicle's mana value (2) the Vehicle is sacrificed and deals 2 to the
// target, and on any other roll nothing happens.
func TestCaptainRexNebulaCrashLand(t *testing.T) {
	seen := map[bool]bool{}
	for k := 0; k < effectstest.D5681Keys && len(seen) < 2; k++ {
		g, me, opp, _, bear := captainRexTable(t, k)
		g.WithWriteLock(func() {
			if err := g.DealDamageToPlayerForEffect(bear, opp.ID, 1); err != nil {
				t.Fatal(err)
			}
		})
		before := opp.Life
		effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
		effectstest.PassPriorityAroundTable(t, g)
		var roll int
		for _, ev := range effectstest.RandomEvents(g, game.EventRollDie) {
			if ev.Sides == 6 {
				roll = ev.Amount
			}
		}
		if roll == 0 {
			t.Fatal("Crash Land rolled no d6")
		}
		hit := roll == 2
		gone := effectstest.FindBattlefieldCardForTest(g, bear) == nil
		if gone != hit || (before-opp.Life == 2) != hit {
			t.Fatalf("roll %d: sacrificed=%v, damage %d", roll, gone, before-opp.Life)
		}
		seen[hit] = true
	}
	if len(seen) < 2 {
		t.Fatal("never rolled both a 2 and another result")
	}
}
