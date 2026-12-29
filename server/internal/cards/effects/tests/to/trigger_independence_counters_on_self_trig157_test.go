package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_counters_on_self_trig157_test.go — trig157's
// audit. Rows that see only counters put on or removed from their own
// object didn't declare CounterWatch.OnSelf (#8477): vanishing's "when
// the last is removed, sacrifice it" (Deep Forest Hermit), the per-counter
// helper WheneverACounterIsPutOnThis (Fathom Mage) and the closures
// written out per card (Benthic Biomancer). So a batch putting counters
// on another permanent asked "Deep Forest Hermit watches counters being
// put on permanents". The 8208 batch (a creature token enters under
// Nesting Dovehawk and Impact Tremors: a counter on the Dovehawk beside
// a ping) now settles beside each of them.
func TestASelfOnlyCounterWatcherIsNotAReactorToCountersElsewhere(t *testing.T) {
	for _, c := range []struct {
		name, typeLine string
		power, tough   int
		time           int
	}{
		{"Deep Forest Hermit", "Creature — Elf Druid", 1, 1, 2},
		{"Benthic Biomancer", "Creature — Merfolk Wizard Mutant", 1, 1, 0},
		{"Fathom Mage", "Creature — Human Wizard", 1, 1, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			watcher := effectstest.B21Push(g, me.ID, c.name, c.typeLine, effectstest.OracleByName(c.name), c.power, c.tough)
			if c.time > 0 {
				effectstest.PutCounters(t, g, watcher, game.CounterTime, c.time)
			}
			hawk := effectstest.B21Push(g, me.ID, "Nesting Dovehawk", "Creature — Bird", nestingDovehawkOracle, 2, 2)
			effectstest.PushCatalogPermanent(g, me.ID, "Impact Tremors", "Enchantment", impactTremorsOracle, false)
			oppLife := opp.Life
			hand := len(me.Hand.Cards)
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
			if got := effectstest.CounterCount(g, watcher, game.CounterTime); got != c.time {
				t.Errorf("%s has %d time counters, want %d", c.name, got, c.time)
			}
			if len(me.Hand.Cards) != hand {
				t.Errorf("hand %d → %d: the watcher fired", hand, len(me.Hand.Cards))
			}
			if opp.Life != oppLife-1 {
				t.Errorf("opponent life %d → %d, want -1", oppLife, opp.Life)
			}
		})
	}
}

// A counter the batch puts on the watcher itself still asks: a 3/3
// token entering beside Fathom Mage evolves it (a +1/+1 counter on the
// Mage, whose draw then triggers) beside Impact Tremors' ping.
func TestASelfOnlyCounterWatcherStillAsksForItsOwnCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B21Push(g, me.ID, "Fathom Mage", "Creature — Human Wizard", effectstest.OracleByName("Fathom Mage"), 1, 1)
	effectstest.PushCatalogPermanent(g, me.ID, "Impact Tremors", "Enchantment", impactTremorsOracle, false)
	effectstest.ToMain(t, g)
	g.WithWriteLock(func() {
		if err := g.CreateTokenForEffect(me.ID, game.Card{Name: "Beast", TypeLine: "Token Creature — Beast", Power: 3, Toughness: 3}, 1); err != nil {
			t.Fatal(err)
		}
	})
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("evolve's counter on Fathom Mage beside a ping didn't ask: the Mage's draw watches it")
	}
}

// Every catalog row that watches counters being put, declares neither
// CounterWatch.OnSelf nor FiresCountersOnSelf, and matches a counter
// event on its own object but none on another, should declare
// effects.CountersOnSelfOnly: otherwise every batch putting a counter
// anywhere asks beside it. The probe puts and removes several kinds of
// counter, by either player, on the row's object and on another one.
// A row whose predicate needs more of the board than the probe builds
// (vanishing's "the last is removed" reads the count before) matches
// neither and is not judged here.
func TestUndeclaredCounterRowsAreNotSelfOnly(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	probed := 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			if r.CounterWatch.OnSelf || r.Purpose.Fires == game.FiresCountersOnSelf || r.AppliesTo == nil {
				continue
			}
			watches := false
			for _, k := range r.Watches {
				watches = watches || k == game.EventCounterPlaced
			}
			if !watches {
				continue
			}
			probed++
			self := game.Card{InstanceID: uuid.New(), Name: key, TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID,
				Counters: map[string]int{game.CounterTime: 1, game.CounterPlusOne: 1}}
			other := uuid.New()
			onSelf, onOther := 0, 0
			for _, label := range []string{game.CounterTime, game.CounterPlusOne, game.CounterMinusOne, "lore", "charge", "oil"} {
				for _, amount := range []int{0, 1, 2} {
					for _, actor := range []uuid.UUID{me.ID, opp.ID} {
						applies := func(on uuid.UUID) (out bool) {
							g.WithWriteLock(func() {
								out = r.AppliesTo(game.Event{Kind: game.EventCounterPlaced, CardID: on, Target: on, Actor: actor, Label: label, Amount: amount, Seq: 1 << 40}, &self, game.Characteristic{}, g)
							})
							return out
						}
						if applies(other) {
							onOther++
						}
						if applies(self.InstanceID) {
							onSelf++
						}
					}
				}
			}
			if onSelf > 0 && onOther == 0 {
				t.Errorf("%s row %d matches counters only on its own object but doesn't declare effects.CountersOnSelfOnly", key, i)
			}
		}
	}
	if probed == 0 {
		t.Fatal("no undeclared counter row probed: the probe reads the wrong registry")
	}
	t.Logf("%d undeclared counter rows probed", probed)
}
