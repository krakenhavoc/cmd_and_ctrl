package testsg

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const gladeOfThePumpSpellsOracle = "7bf6cb04-a987-4f8f-a070-7ba801ab01ac"

func gladeInHand(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{
		InstanceID: id, Name: "Glade of the Pump Spells", TypeLine: "Land", ManaCost: "{2}{G}",
		Colors: []string{"G"}, OracleID: gladeOfThePumpSpellsOracle, Owner: me.ID, Controller: me.ID,
	})
	return g, me, id
}

func TestGladeOfThePumpSpellsPlayIsPaidForAndPumps(t *testing.T) {
	g, me, glade := gladeInHand(t)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B06AddMana(me, "G", "G", "G")
	drops := g.LandsPlayedThisTurnFor(me.ID)
	if err := g.CastSpell(me.ID, glade, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("play: %v", err)
	}
	if !g.Battlefield.Contains(glade) {
		t.Fatal("the Glade is not on the battlefield")
	}
	if g.LandsPlayedThisTurnFor(me.ID) != drops+1 {
		t.Error("the play did not use the land drop")
	}
	if n := me.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana left in the pool, want the whole {2}{G} spent", n)
	}
	effectstest.PickTriggerTarget(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePower(t, g, bear), effectstest.EffectiveToughness(t, g, bear); p != 4 || tough != 4 {
		t.Errorf("Bear is %d/%d, want 4/4", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "trample") {
		t.Error("the Bear lacks trample")
	}
}

func TestGladeOfThePumpSpellsCantBePlayedWithoutItsCost(t *testing.T) {
	g, me, glade := gladeInHand(t)
	effectstest.B06AddMana(me, "G", "G")
	drops := g.LandsPlayedThisTurnFor(me.ID)
	err := g.CastSpell(me.ID, glade, game.CastSpellParams{Strict: true})
	if !errors.Is(err, game.ErrInsufficientMana) {
		t.Fatalf("play with {G}{G}: err %v, want ErrInsufficientMana", err)
	}
	if !me.Hand.Contains(glade) || g.Battlefield.Contains(glade) {
		t.Error("a refused play moved the card")
	}
	if g.LandsPlayedThisTurnFor(me.ID) != drops || me.ManaPool.Total() != 2 {
		t.Errorf("a refused play spent the land drop or the mana: drops %d (was %d), pool %d", g.LandsPlayedThisTurnFor(me.ID), drops, me.ManaPool.Total())
	}
}

// Put onto the battlefield by an effect, it is not played and costs nothing.
func TestGladeOfThePumpSpellsEnteringOtherwiseCostsNothing(t *testing.T) {
	g, me, glade := gladeInHand(t)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, glade); err != nil {
		t.Fatalf("move: %v", err)
	}
	if !g.Battlefield.Contains(glade) {
		t.Fatal("not on the battlefield")
	}
	c, _ := effectstest.BattlefieldCard(g, glade)
	if !c.HasColorWord("G") {
		t.Error("the Glade is not green")
	}
}
