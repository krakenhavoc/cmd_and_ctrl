package teststo

import (
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_beastmaster_trig180_test.go — #10049: Beastmaster
// Ascension's "you may put a quest counter on it" beside another attack
// trigger asked for an order (trig154's audit, seed 154304 T9). Its +5/+5
// anthem reads its own quest count, so any write to it was a rules change.
// A batch that can't carry the count to seven leaves the anthem as it was,
// and the order can't show.

// t180Beastmaster puts Beastmaster Ascension with quest counters, Hellrider
// (at home) and two Bears under seat 0, attacks seat 1 with the Bears and
// settles combat, answering each "you may" with yes and each order prompt
// as offered. It returns the first order prompt and the Ascension.
func t180Beastmaster(t *testing.T, quest int) (*game.Game, *game.PendingChoice, uuid.UUID, int) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	asc := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Beastmaster Ascension", TypeLine: "Enchantment",
		OracleID: effectstest.B04BeastmasterAscensionOracle, Owner: me.ID, Controller: me.ID,
		Counters: map[string]int{"quest": quest},
	})
	effectstest.PushCatalogPermanent(g, me.ID, "Hellrider", "Creature — Devil", effectstest.OracleByName("Hellrider"), false)
	a := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	b := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	life := opp.Life
	effectstest.DeclareAttack(t, g, opp.ID, a, b)
	var first *game.PendingChoice
	for i := 0; i < 64; i++ {
		answered := false
		for _, c := range g.PendingChoices {
			if c == nil {
				continue
			}
			switch c.Kind {
			case game.PendingChoiceTriggerOrder:
				if first == nil {
					cp := *c
					first = &cp
				}
				if err := g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs); err != nil {
					t.Fatalf("order: %v", err)
				}
				answered = true
			case game.PendingChoiceTriggerPrompt:
				if err := g.ResolveTriggerPrompt(c.ID, c.Chooser, true); err != nil {
					t.Fatalf("may: %v", err)
				}
				answered = true
			}
			if answered {
				break
			}
		}
		if answered {
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return g, first, asc, life
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	t.Fatal("the attack triggers never settled")
	return nil, nil, uuid.Nil, 0
}

func t180Quest(g *game.Game, id uuid.UUID) int {
	n := 0
	g.WithWriteLock(func() {
		if c, ok := g.LookupCardForEffect(id); ok {
			n = c.Counters["quest"]
		}
	})
	return n
}

// At no counters, two quest counters can't reach seven: beside
// Hellrider's two pings the batch doesn't ask, and both counters land.
func TestBeastmasterAscensionFarFromSevenDoesNotAsk(t *testing.T) {
	g, ch, asc, life := t180Beastmaster(t, 0)
	if ch != nil {
		t.Fatalf("Beastmaster Ascension at 0 beside Hellrider asked: %q", ch.TriggerOrderWhy)
	}
	if got := t180Quest(g, asc); got != 2 {
		t.Errorf("Beastmaster Ascension has %d quest counters, want 2", got)
	}
	if opp := g.Seats[1]; opp.Life != life-2 {
		t.Errorf("seat 1 life %d → %d, want Hellrider's two pings", life, opp.Life)
	}
}

// At six, the batch's counters switch the anthem on partway through: it
// still asks.
func TestBeastmasterAscensionAtSixStillAsks(t *testing.T) {
	_, ch, _, _ := t180Beastmaster(t, 6)
	if ch == nil {
		t.Fatal("Beastmaster Ascension at 6 beside Hellrider must ask: its counters reach seven")
	}
}

// Every AnthemWhileOwnCounter static is on or off by its source's count
// alone: off for every creature of its controller's below the count, and
// the same for each at the count as six past it.
func TestAnthemWhileOwnCounterStaticsSwitchOnlyAtTheirCount(t *testing.T) {
	declared := 0
	for _, spec := range effects.All() {
		for i, st := range spec.Static {
			if st.AnthemWhileOwnCounter == "" {
				continue
			}
			declared++
			n := st.AnthemWhileOwnCounterAtLeast
			if n < 2 {
				t.Errorf("%s static %d declares AnthemWhileOwnCounter with a count of %d, want 2 or more", spec.Name, i, n)
				continue
			}
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			src := effectstest.PushCatalogPermanent(g, me.ID, spec.Name, "Enchantment", spec.OracleID, false)
			bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
			theirs := effectstest.PushVanillaCreature(g, g.Seats[1].ID, "Bear", 2, 2)
			at := func(k int) []game.Characteristic {
				var out []game.Characteristic
				g.WithWriteLock(func() {
					var source *game.Card
					for j := range g.Battlefield.Cards {
						if c := &g.Battlefield.Cards[j]; c.InstanceID == src {
							c.Counters = map[string]int{st.AnthemWhileOwnCounter: k}
							source = c
						}
					}
					for _, id := range []uuid.UUID{src, bear, theirs} {
						for j := range g.Battlefield.Cards {
							c := &g.Battlefield.Cards[j]
							if c.InstanceID != id {
								continue
							}
							got := game.Characteristic{Types: []string{"Creature"}, Power: 2, Toughness: 2}
							if st.AppliesTo(c, g, source) {
								st.Apply(&got, c, g, source)
							}
							out = append(out, got)
						}
					}
				})
				return out
			}
			off, below, on, past := at(0), at(n-1), at(n), at(n+6)
			if !reflect.DeepEqual(off, below) {
				t.Errorf("%s static %d: differs at 0 and %d counters, below its %d: %v, %v", spec.Name, i, n-1, n, off, below)
			}
			if reflect.DeepEqual(below, on) {
				t.Errorf("%s static %d: the same at %d and %d counters: it doesn't switch at its count", spec.Name, i, n-1, n)
			}
			if !reflect.DeepEqual(on, past) {
				t.Errorf("%s static %d: differs at %d and %d counters: %v, %v", spec.Name, i, n, n+6, on, past)
			}
		}
	}
	if declared == 0 {
		t.Error("no AnthemWhileOwnCounter static: the test has lost sight of Beastmaster Ascension")
	}
}
