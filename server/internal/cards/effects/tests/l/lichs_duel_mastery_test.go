package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const lichsDuelMasteryOracle = "04a7c544-5db7-4d9e-afb7-4ea526bf34b5"

func TestLichsDuelMasteryIsFullWithNoCaveats(t *testing.T) {
	spec, ok := effects.Lookup(lichsDuelMasteryOracle)
	if !ok {
		t.Fatal("Lich's Duel Mastery is not registered")
	}
	if spec.Name != "Lich's Duel Mastery" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// ldmEnter puts Lich's Duel Mastery onto the battlefield from my hand, with
// a library of ten, and resolves its enters trigger.
func ldmEnter(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for i := 0; i < 10; i++ {
		effectstest.SeedLibraryTop(me, "Library Card", "Sorcery", "{1}")
	}
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Lich's Duel Mastery", TypeLine: "Legendary Enchantment",
		OracleID: lichsDuelMasteryOracle, Owner: me.ID, Controller: me.ID})
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, id); err != nil {
		t.Fatalf("enter: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, id
}

func ldmShields(g *game.Game, id uuid.UUID) int {
	n := 0
	g.ReadSnapshot(func() {
		c, ok := g.LookupCardForEffect(id)
		if !ok {
			return
		}
		n = len(g.ExiledWithForEffect(game.PermissionCardRef{ID: c.InstanceID, Epoch: c.ObjectEpoch}))
	})
	return n
}

// The enters trigger exiles the top five cards face down, linked to it.
func TestLichsDuelMasteryExilesFiveShieldsFaceDown(t *testing.T) {
	g, me, id := ldmEnter(t)
	if n := ldmShields(g, id); n != 5 {
		t.Fatalf("%d shields, want 5", n)
	}
	for _, c := range g.Exile.Cards {
		if c.Owner == me.ID && (!c.FaceDown || c.Name != "Library Card") {
			t.Errorf("%s is exiled face up", c.Name)
		}
	}
}

// "If you would lose life, instead put one of your shields into your hand":
// a loss, damage and a payment each cost a shield and no life.
func TestLichsDuelMasteryTradesAShieldForEachLifeLoss(t *testing.T) {
	g, me, id := ldmEnter(t)
	opp := g.Seats[1]
	life, hand := me.Life, me.Hand.Size()
	g.WithWriteLock(func() {
		if err := g.ChangePlayerLifeForEffect(opp.ID, me.ID, -3); err != nil {
			t.Fatalf("lose life: %v", err)
		}
	})
	if me.Life != life || me.Hand.Size() != hand+1 || ldmShields(g, id) != 4 {
		t.Fatalf("after a loss: life %d (was %d), hand %d (was %d), shields %d", me.Life, life, me.Hand.Size(), hand, ldmShields(g, id))
	}
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(opp.ID, me.ID, 5); err != nil {
			t.Fatalf("damage: %v", err)
		}
	})
	if me.Life != life || ldmShields(g, id) != 3 {
		t.Fatalf("after damage: life %d, shields %d", me.Life, ldmShields(g, id))
	}
	g.WithWriteLock(func() {
		if err := g.PayLifeForEffect(id, me.ID, 2); err != nil {
			t.Fatalf("pay life: %v", err)
		}
	})
	if me.Life != life || ldmShields(g, id) != 2 || me.Hand.Size() != hand+3 {
		t.Fatalf("after a payment: life %d, shields %d, hand %d", me.Life, ldmShields(g, id), me.Hand.Size())
	}
}

// No shield left: the loss is still replaced, the enchantment is
// sacrificed, and its leaving loses the game.
func TestLichsDuelMasteryWithNoShieldsIsSacrificedAndYouLose(t *testing.T) {
	g, me, id := ldmEnter(t)
	opp := g.Seats[1]
	life := me.Life
	for i := 0; i < 5; i++ {
		g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(opp.ID, me.ID, -1) })
	}
	if ldmShields(g, id) != 0 || !effects.OnBattlefield(g, id) {
		t.Fatalf("setup: %d shields, on battlefield %v", ldmShields(g, id), effects.OnBattlefield(g, id))
	}
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(opp.ID, me.ID, -1) })
	if me.Life != life {
		t.Errorf("life %d, want %d: the loss is replaced even with no shield", me.Life, life)
	}
	if effects.OnBattlefield(g, id) {
		t.Fatal("Lich's Duel Mastery was not sacrificed")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Eliminated {
		t.Error("its leaving did not lose me the game")
	}
}

// Another player's life loss is theirs.
func TestLichsDuelMasteryLeavesOthersAlone(t *testing.T) {
	g, _, id := ldmEnter(t)
	opp := g.Seats[1]
	life := opp.Life
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(id, opp.ID, -2) })
	if opp.Life != life-2 || ldmShields(g, id) != 5 {
		t.Errorf("opponent life %d (want %d), shields %d", opp.Life, life-2, ldmShields(g, id))
	}
}
