package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_thrinax_10216_test.go — #10216's Infested Thrinax
// row (trig176 audit, 176501 T7): the Saprolings its delayed trigger makes
// when a nontoken creature of mine dies were a closure, so beside Zulaport
// Cutthroat's drain it asked "The game can't yet compare". The count is
// the dead creature's last-known power (CR 608.2h), which no drain reads,
// so the batch now opens no prompt; beside Soul's Attendant, whose "you may" sees the
// Saprolings enter, it still asks.

// t10216Thrinax puts Infested Thrinax under me with its enters trigger
// resolved, a 3/3 Bear of mine, and the named watchers, then destroys the
// Bear. It returns the game, my life before the Bear died, and the first
// order prompt.
func t10216Thrinax(t *testing.T, mode game.TriggerOrderMode, watchers ...[3]string) (*game.Game, *game.Player, int, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	me.TriggerOrder = mode
	effectstest.AdvanceToMain(t, g)
	thrinax := effectstest.PushCatalogPermanent(g, me.ID, "Infested Thrinax", "Creature — Lizard", effectstest.OracleByName("Infested Thrinax"), false)
	card := effectstest.CardByID(g, thrinax)
	for _, r := range game.CatalogTriggers(effectstest.OracleByName("Infested Thrinax")) {
		item := game.NewTriggeredItem(&card, r.Key)
		item.ID = uuid.New()
		item.Controller = me.ID
		g.WithWriteLock(func() {
			if err := r.Effect(g, item); err != nil {
				t.Fatalf("Thrinax's enters trigger: %v", err)
			}
		})
	}
	for _, w := range watchers {
		effectstest.PushCatalogPermanent(g, me.ID, w[0], w[1], w[2], false)
	}
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 3, 3)
	life := me.Life
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(bear); err != nil {
			t.Fatal(err)
		}
	})
	return g, me, life, effectstest.SettleUntilOrderPrompt(t, g)
}

func t10216Saprolings(g *game.Game, me *game.Player) (n int) {
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Controller == me.ID && c.Name == "Saproling" {
				n++
			}
		}
	})
	return n
}

var t10216Zulaport = [3]string{"Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.OracleByName("Zulaport Cutthroat")}

func TestInfestedThrinaxBesideZulaportDoesNotAsk(t *testing.T) {
	g, me, life, ch := t10216Thrinax(t, game.TriggerOrderWhenItMatters, t10216Zulaport)
	if ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if n := t10216Saprolings(g, me); n != 3 {
		t.Errorf("%d Saprolings, want 3 (the Bear's power)", n)
	}
	if me.Life != life+1 {
		t.Errorf("life %d → %d, want +1 from Zulaport Cutthroat", life, me.Life)
	}
}

func TestInfestedThrinaxBesideSoulsAttendantStillAsks(t *testing.T) {
	_, _, _, ch := t10216Thrinax(t, game.TriggerOrderWhenItMatters, t10216Zulaport,
		[3]string{"Soul's Attendant", "Creature — Human Cleric", effectstest.OracleByName("Soul's Attendant")})
	if ch == nil {
		t.Fatal("Saprolings beside a drain beside Soul's Attendant didn't ask: its \"you may\" sees them enter")
	}
}
