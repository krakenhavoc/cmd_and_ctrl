package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_counters_on_self_8208_test.go — #8208: a
// "whenever you put one or more +1/+1 counters on this creature" row
// (Purpose.Fires FiresCountersOnSelf) doesn't react to a batch whose
// counters all go on other permanents.

const (
	exemplarOfLightOracle = "9ad730b5-8950-4215-9319-387e2970dd22"
	nestingDovehawkOracle = "fe8fc442-ed17-40b2-8624-69f2eed3f9be"
	impactTremorsOracle   = "9242cd3e-1a71-4700-8182-9c1005616033"
)

// The audit's batch: a creature token enters under Nesting Dovehawk
// ("put a +1/+1 counter on this creature") and Impact Tremors, beside
// Exemplar of Light. The counter goes on the Dovehawk.
func TestExemplarOfLightIsNotAReactorToAnotherCreaturesCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	exemplar := effectstest.B21Push(g, me.ID, "Exemplar of Light", "Creature — Angel", exemplarOfLightOracle, 3, 3)
	hawk := effectstest.B21Push(g, me.ID, "Nesting Dovehawk", "Creature — Bird", nestingDovehawkOracle, 2, 2)
	effectstest.PushCatalogPermanent(g, me.ID, "Impact Tremors", "Enchantment", impactTremorsOracle, false)
	oppLife, hand := opp.Life, len(me.Hand.Cards)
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
	if got := effectstest.CounterCount(g, exemplar, game.CounterPlusOne); got != 0 {
		t.Errorf("Exemplar has %d counters, want 0", got)
	}
	if opp.Life != oppLife-1 || len(me.Hand.Cards) != hand {
		t.Errorf("opponent life %d → %d (want -1), hand %d → %d (want no draw)", oppLife, opp.Life, hand, len(me.Hand.Cards))
	}
}

// A batch that puts a counter on Exemplar itself still asks for its
// draw row: my gain triggers Exemplar's own counter and Ajani's
// Pridemate's.
func TestACounterOnExemplarItselfStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B21Push(g, me.ID, "Exemplar of Light", "Creature — Angel", exemplarOfLightOracle, 3, 3)
	pushPridemate(g, me.ID)
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 2) })
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil {
		t.Fatal("a counter on Exemplar of Light itself can trigger its draw, and the order wasn't asked")
	}
	if !strings.Contains(ch.TriggerOrderWhy, "Exemplar of Light") {
		t.Logf("asked for another reason: %q", ch.TriggerOrderWhy)
	}
}

// The order check sets a FiresCountersOnSelf row aside on the strength
// of the declaration alone, which is sound only if its AppliesTo matches
// no counter put on another permanent. Every catalog row that declares
// it is probed with a +1/+1 counter put on another creature by its
// controller, and on itself.
func TestCountersOnSelfRowsMatchOnlyTheirFilter(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	other := effectstest.B21Push(g, me.ID, "Bear", "Creature — Bear", "", 2, 2)
	seen, matchedSelf := 0, 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			if r.Purpose.Fires != game.FiresCountersOnSelf {
				continue
			}
			seen++
			if r.AppliesTo == nil {
				t.Errorf("%s row %d: FiresCountersOnSelf with no AppliesTo matches everything", key, i)
				continue
			}
			self := effectstest.B21Push(g, me.ID, key, "Creature — Shapeshifter", "", 1, 1)
			src, _ := g.LookupCardForEffect(self)
			applies := func(on uuid.UUID) (out bool) {
				g.WithWriteLock(func() {
					out = r.AppliesTo(game.Event{Kind: game.EventCounterPlaced, CardID: on, Target: on, Actor: me.ID, Label: game.CounterPlusOne, Amount: 1, Seq: 1 << 40}, &src, game.Characteristic{}, g)
				})
				return out
			}
			if applies(other) {
				t.Errorf("%s row %d declares FiresCountersOnSelf but matches a counter put on another creature", key, i)
			}
			if applies(self) {
				matchedSelf++
			}
		}
	}
	if seen == 0 {
		t.Fatal("no FiresCountersOnSelf row in the catalog: the probe reads the wrong registry")
	}
	t.Logf("%d rows, %d match a counter put on themselves", seen, matchedSelf)
}
