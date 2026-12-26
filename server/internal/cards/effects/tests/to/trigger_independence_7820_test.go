package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_7820_test.go — ADR 0018's amendment of 2026-12-24
// for #7820: a "whenever you gain life" watcher doesn't react to a batch
// that raises no life total of its controller's.

func pushPridemate(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.PushCatalogPermanent(g, owner, "Ajani's Pridemate", "Creature — Cat Soldier", effectstest.B24AjanisPridemateOracle, false)
}

// The issue's first repro: Psychosis Crawler's life loss and Chasm
// Skulker's counter on one draw, beside my own Pridemate.
func TestPridemateIsNotAReactorToADrawThatGainsNoLife(t *testing.T) {
	for _, n := range []int{1, 3} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		mate := pushPridemate(g, me.ID)
		effectstest.PushCatalogPermanent(g, me.ID, "Psychosis Crawler", "Artifact Creature — Phyrexian Horror", effectstest.PsychosisCrawlerOracle, false)
		skulker := effectstest.B21Push(g, me.ID, "Chasm Skulker", "Creature — Squid Horror", effectstest.S293ChasmSkulkerOracle, 1, 1)
		life, oppLife := me.Life, opp.Life

		effectstest.DrawN(g, me, n)
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
			t.Fatalf("%d drawn: asked for an order: %q", n, ch.TriggerOrderWhy)
		}
		effectstest.SettleWithoutPrompts(t, g)
		if me.Life != life || oppLife-opp.Life != n {
			t.Errorf("%d drawn: my life moved %d, the opponent lost %d", n, me.Life-life, oppLife-opp.Life)
		}
		if got := effectstest.CounterCount(g, skulker, game.CounterPlusOne); got != n {
			t.Errorf("%d drawn: Skulker has %d counters", n, got)
		}
		if got := effectstest.CounterCount(g, mate, game.CounterPlusOne); got != 0 {
			t.Errorf("%d drawn: Pridemate has %d counters and nobody gained life", n, got)
		}
	}
}

// The issue's second repro: my gain triggers Marauding Blight-Priest and
// Pridemate, and the drain gains me nothing, so Pridemate sees one gain.
func TestBlightPriestBesidePridemateDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mate := pushPridemate(g, me.ID)
	effectstest.PushCatalogPermanent(g, me.ID, "Marauding Blight-Priest", "Creature — Vampire Cleric", effectstest.B10MaraudingBlightPriestOracle, false)
	oppLife := opp.Life
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 2) })
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := effectstest.CounterCount(g, mate, game.CounterPlusOne); got != 1 {
		t.Errorf("Pridemate has %d counters, want 1", got)
	}
	if opp.Life != oppLife-1 {
		t.Errorf("opponent life %d → %d, want -1", oppLife, opp.Life)
	}
}

// Whose life goes up is what counts. My gain sets an opponent's
// Pridemate aside. Mine reacts, and since #8553 its counter is read as
// one more item of the batch, which commutes with the drain and the
// Treasure, so neither asks.
func TestPridemateReactsOnlyToItsControllersGain(t *testing.T) {
	for _, mine := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
		effectstest.PushCatalogPermanent(g, me.ID, "Pitiless Plunderer", "Creature — Human Pirate", effectstest.PitilessPlundererOracle, false)
		bear := effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
		owner := opp.ID
		if mine {
			owner = me.ID
		}
		mate := pushPridemate(g, owner)
		wipe(g, bear)
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
			t.Errorf("Pridemate mine=%v: asked for an order: %q", mine, ch.TriggerOrderWhy)
			continue
		}
		effectstest.SettleWithoutPrompts(t, g)
		want := 0
		if mine {
			want = 1
		}
		if got := effectstest.CounterCount(g, mate, game.CounterPlusOne); got != want {
			t.Errorf("Pridemate mine=%v has %d counters, want %d", mine, got, want)
		}
	}
}

// Beside a batch that only loses life, these still ask: a watcher of
// losses, and a replacement effect on life totals (Tainted Remedy turns a
// gain into a loss). A replacement is found by the event kind it watches,
// whatever direction the batch goes, so the filter never hides one.
func TestALossBatchStillAsksBesideOtherLifeWatchers(t *testing.T) {
	const taintedRemedy = "51b114cd-c174-4d74-a854-07c68b41fc9d"
	for _, w := range []struct{ name, typeLine, oracle string }{
		{"Exquisite Blood", "Enchantment", effectstest.B04ExquisiteBloodOracle},
		{"Tainted Remedy", "Enchantment", taintedRemedy},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		pushPridemate(g, me.ID)
		effectstest.PushCatalogPermanent(g, me.ID, w.name, w.typeLine, w.oracle, false)
		effectstest.PushCatalogPermanent(g, me.ID, "Psychosis Crawler", "Artifact Creature — Phyrexian Horror", effectstest.PsychosisCrawlerOracle, false)
		effectstest.B21Push(g, me.ID, "Chasm Skulker", "Creature — Squid Horror", effectstest.S293ChasmSkulkerOracle, 1, 1)
		before := promptsByReason(t, game.TriggerOrderReasonReactor)
		effectstest.DrawN(g, me, 1)
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
			t.Errorf("%s must keep the prompt", w.name)
			continue
		}
		if got := promptsByReason(t, game.TriggerOrderReasonReactor) - before; got != 1 {
			t.Errorf("%s: counted %v under reactor, want 1", w.name, got)
		}
	}
}

// The order check sets a LifeWatch row aside on the strength of the
// declaration alone, which is sound only if its AppliesTo matches no life
// change but its controller's gain. Every catalog row that declares one
// is probed with its controller losing life, an opponent gaining and an
// opponent losing, and with damage to each. Rows that match only their
// controller's gain without declaring it are logged: they keep their
// prompts until someone declares them.
func TestLifeWatchRowsMatchOnlyTheirFilter(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	life := func(p uuid.UUID, n int) game.Event {
		return game.Event{Kind: game.EventChangeLife, Target: p, Actor: p, Amount: n, Seq: 1 << 40}
	}
	outside := map[string]game.Event{
		"its controller losing life": life(me.ID, -2),
		"an opponent gaining life":   life(opp.ID, 2),
		"an opponent losing life":    life(opp.ID, -2),
		"no change":                  life(me.ID, 0),
	}
	declared, matchedOwn := 0, 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			watchesLife := false
			for _, k := range r.Watches {
				watchesLife = watchesLife || k == game.EventChangeLife
			}
			if r.LifeWatch != (game.LifeWatch{}) && (!watchesLife || r.AppliesTo == nil) {
				t.Errorf("%s row %d (%s) declares a life watch but watches no life total, or has no AppliesTo", key, i, r.Key)
				continue
			}
			if !watchesLife || r.AppliesTo == nil {
				continue
			}
			src := &game.Card{InstanceID: uuid.New(), Name: key, OracleID: key, Owner: me.ID, Controller: me.ID, Counters: map[string]int{}}
			own, other := false, ""
			g.WithWriteLock(func() {
				own = r.AppliesTo(life(me.ID, 2), src, game.Characteristic{}, g)
				for what, ev := range outside {
					if r.AppliesTo(ev, src, game.Characteristic{}, g) {
						other = what
					}
				}
			})
			switch {
			case r.LifeWatch.YouGain:
				declared++
				if other != "" {
					t.Errorf("%s row %d (%s) declares \"you gain life\" but matches %s", key, i, r.Key, other)
				}
				if own {
					matchedOwn++
				}
			case own && other == "":
				t.Logf("%s row %d (%s) matches only its controller's gain and doesn't declare it", key, i, r.Key)
			}
		}
	}
	if declared < 40 || matchedOwn < declared/2 {
		t.Fatalf("%d declared rows, %d matching their controller's gain: the probe reads the wrong registry or its events are wrong", declared, matchedOwn)
	}
	t.Logf("%d declared rows, %d match a gain on a bare board", declared, matchedOwn)
}
