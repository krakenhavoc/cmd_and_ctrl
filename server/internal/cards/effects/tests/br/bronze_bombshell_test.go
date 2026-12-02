package testsbr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const bronzeBombshellOracle = "45754ecb-1da7-4d03-b98f-7c13dc2d4119"

func TestBronzeBombshellMakesAThiefSacrificeItAndTakeSevenDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, thief := g.Seats[0], g.Seats[1]
	bomb := effectstest.B12Push(g, me.ID, "Bronze Bombshell", "Artifact Creature — Construct", bronzeBombshellOracle, 4, 1)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	life, myLife := thief.Life, me.Life
	g.WithWriteLock(func() { g.GainControlForEffect(uuid.Nil, bomb, thief.ID, game.IndefiniteDuration(), "theft") })
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bomb) {
		t.Error("the stolen Bombshell was not sacrificed")
	}
	if !me.Graveyard.Contains(bomb) {
		t.Error("the Bombshell did not go to its owner's graveyard")
	}
	if thief.Life != life-7 {
		t.Errorf("the thief's life is %d, want %d: 7 damage", thief.Life, life-7)
	}
	if me.Life != myLife {
		t.Errorf("the owner's life changed to %d", me.Life)
	}
}

func TestBronzeBombshellDoesNothingUnderItsOwnersControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bomb := effectstest.B12Push(g, me.ID, "Bronze Bombshell", "Artifact Creature — Construct", bronzeBombshellOracle, 4, 1)
	life := me.Life
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bomb) || me.Life != life {
		t.Error("the Bombshell triggered under its owner's control")
	}
}

// It triggers as a state, so it also fires when it enters under another
// player's control.
func TestBronzeBombshellTriggersWhenItEntersUnderAnotherPlayersControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, other := g.Seats[0], g.Seats[1]
	id := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Bronze Bombshell",
		TypeLine: "Artifact Creature — Construct", OracleID: bronzeBombshellOracle, Power: 4, Toughness: 1,
		Owner: me.ID, Controller: other.ID})
	life := other.Life
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(id) {
		t.Error("the Bombshell stayed under another player's control")
	}
	if other.Life != life-7 {
		t.Errorf("life %d, want %d", other.Life, life-7)
	}
}
