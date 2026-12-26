package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_opponent_draw_8206_test.go — #8206: a "whenever
// an opponent draws a card" row (Purpose.Fires FiresOpponentDraw) doesn't
// react to a batch whose only drawer is its own controller.

// drawBatch puts Zulaport Cutthroat, Midnight Reaper and a Bear under me,
// and the watcher under owner, then kills the Bear: a drain beside
// Reaper's "1 damage to you and you draw a card".
func drawBatch(t *testing.T, name, typeLine, oracle string, mine bool) (*game.Game, *game.PendingChoice, [3]int) {
	t.Helper()
	return drawBatchAt(t, name, typeLine, oracle, mine, 0)
}

// drawBatchAt is drawBatch with me at life, when life is above 0.
func drawBatchAt(t *testing.T, name, typeLine, oracle string, mine bool, life int) (*game.Game, *game.PendingChoice, [3]int) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	if life > 0 {
		me.Life = life
	}
	owner := opp.ID
	if mine {
		owner = me.ID
	}
	effectstest.PushCatalogPermanent(g, owner, name, typeLine, oracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Midnight Reaper", "Creature — Zombie Knight", effectstest.MidnightReaperOracle, false)
	bear := effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
	before := [3]int{me.Life, opp.Life, len(me.Hand.Cards)}
	wipe(g, bear)
	return g, effectstest.SettleUntilOrderPrompt(t, g), before
}

const scrawlingCrawlerOracle = "1d60c80d-9a95-4051-bbf7-02ca51ee1be2"

// My own Underworld Dreams or Scrawling Crawler can't see me draw.
func TestMyOpponentDrawWatcherIsNotAReactorToMyDraw(t *testing.T) {
	for _, w := range []struct{ name, typeLine, oracle string }{
		{"Underworld Dreams", "Enchantment", effectstest.B13UnderworldDreamsOracle},
		{"Scrawling Crawler", "Artifact Creature — Phyrexian Construct", scrawlingCrawlerOracle},
	} {
		g, ch, before := drawBatch(t, w.name, w.typeLine, w.oracle, true)
		if ch != nil {
			t.Fatalf("%s: asked for an order: %q", w.name, ch.TriggerOrderWhy)
		}
		effectstest.SettleWithoutPrompts(t, g)
		me, opp := g.Seats[0], g.Seats[1]
		// Zulaport drains 1 (and gains 1), Reaper deals me 1 and draws me 1.
		if opp.Life != before[1]-1 || me.Life != before[0] || len(me.Hand.Cards) != before[2]+1 {
			t.Errorf("%s: opponent %d → %d, me %d → %d, hand %d → %d", w.name, before[1], opp.Life, before[0], me.Life, before[2], len(me.Hand.Cards))
		}
	}
}

// An opponent's Underworld Dreams does see my draw. Its 1 damage to me is
// read as one more item of the batch (#8152): it commutes with the drain
// and Midnight Reaper's damage and draw, so I'm not asked, and I take it.
func TestAnOpponentsDrawWatcherIsReadAsAnItemOfTheBatch(t *testing.T) {
	g, ch, before := drawBatch(t, "Underworld Dreams", "Enchantment", effectstest.B13UnderworldDreamsOracle, false)
	if ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	me := g.Seats[0]
	if me.Life != before[0]-1 || len(me.Hand.Cards) != before[2]+1 {
		t.Errorf("me %d → %d, hand %d → %d, want -1 and +1", before[0], me.Life, before[2], len(me.Hand.Cards))
	}
}

// Its damage counts toward who could leave the game: at 2 life, Midnight
// Reaper's damage and the Dreams' could end me partway through, so I'm
// still asked.
func TestAnOpponentsDrawWatcherStillAsksWhereItCouldEliminate(t *testing.T) {
	_, ch, _ := drawBatchAt(t, "Underworld Dreams", "Enchantment", effectstest.B13UnderworldDreamsOracle, false, 2)
	if ch == nil {
		t.Fatal("an opponent's Underworld Dreams could eliminate me partway through, and the order wasn't asked")
	}
}

// The order check sets a FiresOpponentDraw row aside on the strength of
// the declaration alone, which is sound only if its AppliesTo matches no
// draw by its controller. Every catalog row that declares it is probed.
func TestOpponentDrawRowsMatchOnlyTheirFilter(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	seen, matchedOpp := 0, 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			if r.Purpose.Fires != game.FiresOpponentDraw || r.Purpose.DrawerAnyPlayer {
				continue
			}
			seen++
			if r.AppliesTo == nil {
				t.Errorf("%s row %d: FiresOpponentDraw with no AppliesTo matches everything", key, i)
				continue
			}
			src := &game.Card{InstanceID: uuid.New(), Name: key, Owner: me.ID, Controller: me.ID}
			applies := func(p uuid.UUID) (out bool) {
				g.WithWriteLock(func() {
					out = r.AppliesTo(game.Event{Kind: game.EventDrawCard, Actor: p, Target: p, Amount: 1, Seq: 1 << 40}, src, game.Characteristic{}, g)
				})
				return out
			}
			if applies(me.ID) {
				t.Errorf("%s row %d declares FiresOpponentDraw but matches its controller drawing", key, i)
			}
			if applies(opp.ID) {
				matchedOpp++
			}
		}
	}
	if seen == 0 {
		t.Fatal("no FiresOpponentDraw row in the catalog: the probe reads the wrong registry")
	}
	if matchedOpp == 0 {
		t.Fatal("no FiresOpponentDraw row matched an opponent drawing: the probe's events are wrong")
	}
	t.Logf("%d rows, %d match a lone opponent draw", seen, matchedOpp)
}
