package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_suspended_counters_8477_test.go — #8477, ADR
// 0018's sixtieth amendment. A suspended card in exile was read as
// watching every event, so a suspended Watcher of Hours made each batch
// of +1/+1 counters on the battlefield ask "Watcher of Hours watches
// counters being put on permanents". Its rows see only counters removed
// from itself (TriggeredAbility.CounterWatch.OnSelf), so a batch whose
// counters all go elsewhere is set aside for it.

// suspendInExile puts a card in exile with n time counters.
func suspendInExile(t *testing.T, g *game.Game, owner uuid.UUID, name, oracle string, n int, granted bool) uuid.UUID {
	t.Helper()
	id := uuid.New()
	g.Exile.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Creature — Sphinx", OracleID: oracle,
		Power: 6, Toughness: 6, Owner: owner, Controller: owner, SuspendGranted: granted})
	effectstest.PutCounters(t, g, id, game.CounterTime, n)
	return id
}

// The 8208 batch (a creature token enters under Nesting Dovehawk and
// Impact Tremors: a counter on the Dovehawk beside a ping) with a card
// suspended in exile: printed suspend (Watcher of Hours, whose own row
// surveils as a time counter leaves it), or suspend an effect gave.
func TestASuspendedCardIsNotAReactorToCountersOnTheBattlefield(t *testing.T) {
	for _, c := range []struct {
		name, oracle string
		granted      bool
	}{
		{"Watcher of Hours", effectstest.OracleByName("Watcher of Hours"), false},
		{"Bear", "", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			watcher := suspendInExile(t, g, me.ID, c.name, c.oracle, 6, c.granted)
			hawk := effectstest.B21Push(g, me.ID, "Nesting Dovehawk", "Creature — Bird", nestingDovehawkOracle, 2, 2)
			effectstest.PushCatalogPermanent(g, me.ID, "Impact Tremors", "Enchantment", impactTremorsOracle, false)
			oppLife := opp.Life
			g.WithWriteLock(func() {
				if err := g.CreateTokenForEffect(me.ID, game.Card{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1}, 1); err != nil {
					t.Fatal(err)
				}
			})
			if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
				t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
			}
			effectstest.SettleWithoutPrompts(t, g)
			if got := effectstest.CounterCount(g, hawk, game.CounterPlusOne); got != 1 {
				t.Errorf("Dovehawk has %d counters, want 1", got)
			}
			got := -1
			for _, ex := range g.Exile.Cards {
				if ex.InstanceID == watcher {
					got = ex.Counters[game.CounterTime]
				}
			}
			if got != 6 {
				t.Errorf("the suspended card has %d time counters, want 6", got)
			}
			if opp.Life != oppLife-1 {
				t.Errorf("opponent life %d → %d, want -1", oppLife, opp.Life)
			}
		})
	}
}

// The order check sets a CounterWatch.OnSelf row aside on the strength
// of the declaration alone, which is sound only if its AppliesTo matches
// no counter event on another object. Every catalog row that declares
// it, and suspend's and an exile countdown's last-counter rows, are
// probed with a counter removed from another card and from their own.
func TestCounterWatchRowsMatchOnlyTheirOwnObject(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	other := uuid.New()
	type row struct {
		name string
		t    game.TriggeredAbility
	}
	var rows []row
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for _, r := range d.Triggered {
			if r.CounterWatch.OnSelf {
				rows = append(rows, row{key, r})
			}
		}
	}
	if len(rows) == 0 {
		t.Fatal("no CounterWatch.OnSelf row in the catalog: the probe reads the wrong registry")
	}
	engine := 0
	for _, c := range []game.Card{{SuspendGranted: true}, {ExileCountdown: game.ExileCountdown{Counter: "refine"}}} {
		for _, r := range game.TriggersForCard(c) {
			if r.CounterWatch.OnSelf {
				rows = append(rows, row{"engine countdown", r})
				engine++
			}
		}
	}
	if engine != 2 {
		t.Errorf("%d engine last-counter rows declare CounterWatch.OnSelf, want suspend's and the exile countdown's", engine)
	}
	matchedSelf := 0
	for _, r := range rows {
		if r.t.AppliesTo == nil {
			t.Errorf("%s: CounterWatch.OnSelf with no AppliesTo matches everything", r.name)
			continue
		}
		self := game.Card{InstanceID: uuid.New(), Name: r.name, Owner: me.ID, Controller: me.ID}
		for _, label := range []string{game.CounterTime, game.CounterPlusOne, "refine", "lore"} {
			for _, amount := range []int{0, 1} {
				applies := func(on uuid.UUID) (out bool) {
					g.WithWriteLock(func() {
						out = r.t.AppliesTo(game.Event{Kind: game.EventCounterPlaced, CardID: on, Target: on, Actor: me.ID, Label: label, Amount: amount, Seq: 1 << 40}, &self, game.Characteristic{}, g)
					})
					return out
				}
				if applies(other) {
					t.Errorf("%s declares CounterWatch.OnSelf but matches a %s counter event (amount %d) on another object", r.name, label, amount)
				}
				if applies(self.InstanceID) {
					matchedSelf++
				}
			}
		}
	}
	if matchedSelf == 0 {
		t.Error("no probed row matched a counter event on its own object: the probe is not reaching them")
	}
	t.Logf("%d rows, %d self matches", len(rows), matchedSelf)
}

// The 8298 board (a Bear dies under Cordial Vampire and Blood Artist)
// asks nothing on its own. Cordial Vampire's "each Vampire you control"
// doesn't name the objects its counters go on, so beside a suspended
// Watcher of Hours the check can't rule the card out, and it still asks.
func TestASuspendedCardStillAsksBesideCountersThatDontSayWhere(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	suspendInExile(t, g, me.ID, "Watcher of Hours", effectstest.OracleByName("Watcher of Hours"), 6, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Cordial Vampire", "Creature — Vampire", cordialVampireOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", bloodArtistOracle, false)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear A", 2, 2)
	effectstest.ToMain(t, g)
	if err := g.DestroyPermanentForEffect(bear); err != nil {
		t.Fatal(err)
	}
	ch := settleAnsweringBloodArtist(t, g)
	if ch == nil {
		t.Fatal("counters whose objects aren't described, beside a suspended Watcher of Hours, must ask")
	}
	if ch.TriggerOrderWhy != "Watcher of Hours watches counters being put on permanents." {
		t.Errorf("the prompt says %q", ch.TriggerOrderWhy)
	}
}
