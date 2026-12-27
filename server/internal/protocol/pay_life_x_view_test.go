package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// pay_life_x_view_test.go — #8887: "pay X life" ships as such, with the
// largest X the player may pay, on a cast (Toxic Deluge) and on an
// activated ability (Krumar Initiate). The X picker had neither, so it
// opened on a guess from the mana and let the player ask for more life
// than they had.
func TestPayXLifeShipsItsCeiling(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	deluge := game.NewCard("Toxic Deluge", me.ID)
	deluge.TypeLine = "Sorcery"
	deluge.ManaCost = "{2}{B}"
	deluge.OracleID = "afaef788-34d1-460b-b884-9d7ae6ddeb18"
	deluge.KnownBy = map[uuid.UUID]bool{me.ID: true}
	me.Hand.PushTop(deluge)
	krumar := uuid.New()
	g.Battlefield.PushTop(game.Card{InstanceID: krumar, Name: "Krumar Initiate", TypeLine: "Creature — Human Cleric",
		OracleID: "65a7fb13-77b9-44ea-9e0e-34daef82eb69", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})

	check := func(when string, want int) {
		t.Helper()
		g.BumpLayerVersionForTest()
		ac := handCardView(t, FilterViewFor(ViewOfGame(g), me.ID.String()), 0, deluge.InstanceID).AdditionalCost
		if ac == nil || !ac.DemandsX || !ac.PayLifeX || ac.PayLifeXMax != want {
			t.Errorf("%s: Toxic Deluge's additional_cost = %+v, want pay_life_x with a max of %d", when, ac, want)
		}
		ab := vehicleView(t, g, krumar).ActivatedAbilities[0]
		if !ab.DemandsX || !ab.LifeCostX || ab.LifeXMax != want {
			t.Errorf("%s: Krumar Initiate: demands_x %v, life_cost_x %v, life_x_max %d; want true, true, %d",
				when, ab.DemandsX, ab.LifeCostX, ab.LifeXMax, want)
		}
	}

	me.Life = 7
	check("at 7 life", 7)

	// A player whose life total can't change can't pay any of it: only X = 0.
	g.WithWriteLock(func() {
		g.GrantLifeTotalLockForEffect(me.ID, "Teferi's Protection", uuid.Nil, g.UntilYourNextTurnDuration(me.ID))
	})
	check("with the life total locked", 0)
}

// The other costs that count X are not life, and don't say they are.
func TestBlightXIsNotALifeX(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0].ID
	nightmare := uuid.New()
	g.Battlefield.PushTop(game.Card{InstanceID: nightmare, Name: "Blighted Nightmare", TypeLine: "Enchantment",
		OracleID: "00f06814-0419-4956-8003-c6a0b58ee330", Owner: me, Controller: me})
	g.BumpLayerVersionForTest()
	if ab := vehicleView(t, g, nightmare).ActivatedAbilities[0]; ab.LifeCostX || ab.LifeXMax != 0 {
		t.Errorf("Blight X ships life_cost_x %v, life_x_max %d", ab.LifeCostX, ab.LifeXMax)
	}
}
