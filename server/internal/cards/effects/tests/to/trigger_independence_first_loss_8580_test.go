package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_first_loss_8580_test.go — #8580: Valgavoth,
// Harrower of Souls' "whenever an opponent loses life for the first time
// during each of their turns" triggers at most once a turn, so a batch
// whose losses all fall on the one opponent whose turn it is doesn't ask.

const valgavothHarrowerOracle = "5401439c-4068-4490-8d53-8ffd0026dd7d"

// firstLossBoard is the 8480400 board: my Valgavoth, Scrawling Crawler
// and Fate Unraveler, on an opponent's turn.
func firstLossBoard(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	val := effectstest.PushCatalogPermanent(g, me.ID, "Valgavoth, Harrower of Souls", "Legendary Creature — Elder Demon", valgavothHarrowerOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Scrawling Crawler", "Artifact Creature — Phyrexian Construct", effectstest.B05ScrawlingCrawlerOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Fate Unraveler", "Enchantment Creature — Hag", effectstest.B15FateUnravelerOracle, false)
	g.WithWriteLock(func() { g.Turn.ActiveSeat = 1 })
	return g, me, opp, val
}

// The issue's batch: the drawing opponent loses 1 to the Crawler and is
// dealt 1 by the Unraveler. Valgavoth triggers once, after whichever goes
// first, in either order.
func TestValgavothBesideTwoLossesToTheActivePlayerDoesNotAsk(t *testing.T) {
	g, me, opp, val := firstLossBoard(t)
	life, hand := opp.Life, len(me.Hand.Cards)
	effectstest.DrawN(g, opp, 1)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if life-opp.Life != 2 {
		t.Errorf("the opponent lost %d, want 2", life-opp.Life)
	}
	if got := effectstest.CounterCount(g, val, game.CounterPlusOne); got != 1 {
		t.Errorf("Valgavoth has %d counters, want 1", got)
	}
	if got := len(me.Hand.Cards) - hand; got != 1 {
		t.Errorf("I drew %d, want 1", got)
	}
}

// The opponent has already lost life this turn: Valgavoth can't trigger,
// and the batch doesn't ask either.
func TestValgavothAfterTheTurnsFirstLossDoesNotAsk(t *testing.T) {
	g, _, opp, val := firstLossBoard(t)
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, opp.ID, -1) })
	effectstest.SettleWithoutPrompts(t, g)
	if got := effectstest.CounterCount(g, val, game.CounterPlusOne); got != 1 {
		t.Fatalf("Valgavoth has %d counters after the first loss, want 1", got)
	}
	effectstest.DrawN(g, opp, 1)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := effectstest.CounterCount(g, val, game.CounterPlusOne); got != 1 {
		t.Errorf("Valgavoth has %d counters, want still 1", got)
	}
}

// A batch that makes two opponents lose life still asks.
func TestValgavothBesideLossesToTwoOpponentsStillAsks(t *testing.T) {
	g, _, opp, _ := firstLossBoard(t)
	other := g.Seats[2]
	g.WithWriteLock(func() {
		_ = g.DrawNForEffect(opp.ID, 1)
		_ = g.DrawNForEffect(other.ID, 1)
	})
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil {
		t.Fatal("losses to two opponents must keep the prompt")
	}
}

// The filter the check relies on: Valgavoth's AppliesTo matches only an
// opponent's loss on that opponent's own turn, the first that turn.
func TestFirstLossLifeWatchRowsMatchOnlyTheirFilter(t *testing.T) {
	declared := 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			if !r.LifeWatch.OpponentFirstLossOnTheirTurn {
				continue
			}
			declared++
			g := effectstest.NewCatalogGame(t)
			me, opp, other := g.Seats[0], g.Seats[1], g.Seats[2]
			src := &game.Card{InstanceID: uuid.New(), Name: key, OracleID: key, Owner: me.ID, Controller: me.ID, Counters: map[string]int{}}
			life := func(p uuid.UUID, n int) game.Event {
				return game.Event{Kind: game.EventChangeLife, Target: p, Actor: p, Amount: n, Seq: 1 << 40}
			}
			g.WithWriteLock(func() {
				g.Turn.ActiveSeat = 1
				for what, ev := range map[string]game.Event{
					"its controller losing life":                life(me.ID, -2),
					"the active opponent gaining life":          life(opp.ID, 2),
					"another opponent losing life on this turn": life(other.ID, -2),
				} {
					if r.AppliesTo(ev, src, game.Characteristic{}, g) {
						t.Errorf("%s row %d (%s) declares a first-loss watch but matches %s", key, i, r.Key, what)
					}
				}
				g.Turn.ActiveSeat = 0
				if r.AppliesTo(life(opp.ID, -2), src, game.Characteristic{}, g) {
					t.Errorf("%s row %d (%s) matches an opponent's loss on its controller's turn", key, i, r.Key)
				}
			})
		}
	}
	if declared == 0 {
		t.Fatal("no row declares LifeWatch.OpponentFirstLossOnTheirTurn")
	}
}
