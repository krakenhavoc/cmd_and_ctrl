package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_order_lifegain_8709_test.go — #8709 (the trig100 audit of
// lifegain and drain triggers). Enduring Tenacity, Archangel of Thune and
// Heliod, Sun-Crowned had no footprint, and Voice of the Blessed's counter
// statics read as rules, so a life gain beside another payoff asked for an
// order that changes nothing.

// t8709Board is a four-seat game with every seat on "when it matters",
// the named catalog cards under the active player in their main phase.
func t8709Board(t *testing.T, names ...string) (*game.Game, *game.Player, map[string]uuid.UUID) {
	t.Helper()
	g, me := t8616Game(t)
	ids := map[string]uuid.UUID{}
	for _, n := range names {
		o := effectstest.OracleByName(n)
		if o == "" {
			t.Fatalf("no catalog row for %s", n)
		}
		ids[n] = effectstest.PushCatalogPermanent(g, me.ID, n, "Creature — Cleric", o, false)
	}
	effectstest.ToMain(t, g)
	return g, me, ids
}

// t8709Gain has me gain n life and settles the stack (t8709Settle).
func t8709Gain(t *testing.T, g *game.Game, me *game.Player, n int) *game.PendingChoice {
	t.Helper()
	effectstest.GainLifeNow(t, g, uuid.Nil, me, n)
	return t8709Settle(t, g)
}

// t8709Settle resolves the stack, each "target opponent" aimed at the
// next seat and each other target the first offered, and returns the
// first order prompt.
func t8709Settle(t *testing.T, g *game.Game) *game.PendingChoice {
	t.Helper()
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	var first *game.PendingChoice
	for i := 0; i < 64; i++ {
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			var err error
			switch c.Kind {
			case game.PendingChoiceTriggerOrder:
				if first == nil {
					cp := *c
					first = &cp
				}
				err = g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs)
			case game.PendingChoicePickTarget:
				if len(c.PickTargetPlayers) > 0 {
					err = g.ResolvePickTarget(c.ID, c.Chooser, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID})
				} else {
					err = g.ResolvePickTarget(c.ID, c.Chooser, game.TargetRef{Kind: game.TargetCard, ID: c.PickTargetCards[0]})
				}
			default:
				t.Fatalf("a %q prompt this test cannot answer", c.Kind)
			}
			if err != nil {
				t.Fatalf("answering %q: %v", c.Kind, err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return first
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	t.Fatal("the stack did not settle")
	return nil
}

func t8709Counters(g *game.Game, id uuid.UUID) int {
	return effectstest.CardByID(g, id).Counters[game.CounterPlusOne]
}

// The audit's pairs: each gain of 3 life beside another payoff. Neither
// order changes a life total or a counter, so none asks.
func TestLifegainPayoffPairsDoNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, tc := range []struct {
		pair     [2]string
		oppLife  int            // the next seat's life after the batch
		counters map[string]int // +1/+1 counters on each of the pair
	}{
		{[2]string{"Enduring Tenacity", "Ajani's Pridemate"}, 37, map[string]int{"Ajani's Pridemate": 1}},
		{[2]string{"Enduring Tenacity", "Sanguine Bond"}, 34, nil},
		{[2]string{"Enduring Tenacity", "Marauding Blight-Priest"}, 36, nil},
		{[2]string{"Archangel of Thune", "Sanguine Bond"}, 37, map[string]int{"Archangel of Thune": 1}},
		{[2]string{"Archangel of Thune", "Epicure of Blood"}, 39, map[string]int{"Archangel of Thune": 1, "Epicure of Blood": 1}},
		{[2]string{"Archangel of Thune", "Enduring Tenacity"}, 37, map[string]int{"Archangel of Thune": 1, "Enduring Tenacity": 1}},
		// Two +1/+1 counter items on one creature sum the same either way.
		{[2]string{"Archangel of Thune", "Ajani's Pridemate"}, 40, map[string]int{"Archangel of Thune": 1, "Ajani's Pridemate": 2}},
		{[2]string{"Archangel of Thune", "Karlov of the Ghost Council"}, 40, map[string]int{"Archangel of Thune": 1, "Karlov of the Ghost Council": 3}},
		{[2]string{"Archangel of Thune", "Archangel of Thune"}, 40, nil},
		{[2]string{"Heliod, Sun-Crowned", "Sanguine Bond"}, 37, nil},
		{[2]string{"Heliod, Sun-Crowned", "Dina, Soul Steeper"}, 39, nil},
		{[2]string{"Voice of the Blessed", "Ajani's Pridemate"}, 40, map[string]int{"Voice of the Blessed": 1, "Ajani's Pridemate": 1}},
		{[2]string{"Voice of the Blessed", "Sanguine Bond"}, 37, map[string]int{"Voice of the Blessed": 1}},
		{[2]string{"Voice of the Blessed", "Epicure of Blood"}, 39, map[string]int{"Voice of the Blessed": 1}},
	} {
		t.Run(tc.pair[0]+"+"+tc.pair[1], func(t *testing.T) {
			g, me, ids := t8709Board(t, tc.pair[0], tc.pair[1])
			if ch := t8709Gain(t, g, me, 3); ch != nil {
				t.Fatalf("asked: %q", ch.TriggerOrderWhy)
			}
			if got := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].Life; got != tc.oppLife {
				t.Errorf("the opponent is at %d, want %d", got, tc.oppLife)
			}
			for name, want := range tc.counters {
				if got := t8709Counters(g, ids[name]); got != want {
					t.Errorf("%s has %d +1/+1 counters, want %d", name, got, want)
				}
			}
		})
	}
}

// Two Voices: each puts its counter on itself, one apiece.
func TestTwoVoicesOfTheBlessedEachGetOneCounter(t *testing.T) {
	g, me := t8616Game(t)
	o := effectstest.OracleByName("Voice of the Blessed")
	a := effectstest.PushCatalogPermanent(g, me.ID, "Voice of the Blessed", "Creature — Spirit Cleric", o, false)
	b := effectstest.PushCatalogPermanent(g, me.ID, "Voice of the Blessed", "Creature — Spirit Cleric", o, false)
	effectstest.ToMain(t, g)
	if ch := t8709Gain(t, g, me, 2); ch != nil {
		t.Fatalf("two Voices asked: %q", ch.TriggerOrderWhy)
	}
	if t8709Counters(g, a) != 1 || t8709Counters(g, b) != 1 {
		t.Errorf("counters %d and %d, want one each", t8709Counters(g, a), t8709Counters(g, b))
	}
}

// Heliod's counter lands on the creature or enchantment it targets.
func TestHeliodBesideAPayoffPutsItsCounterOnItsTarget(t *testing.T) {
	g, me, ids := t8709Board(t, "Heliod, Sun-Crowned", "Ajani's Pridemate")
	if ch := t8709Gain(t, g, me, 1); ch != nil {
		t.Fatalf("asked: %q", ch.TriggerOrderWhy)
	}
	if got := t8709Counters(g, ids["Heliod, Sun-Crowned"]) + t8709Counters(g, ids["Ajani's Pridemate"]); got != 2 {
		t.Errorf("%d +1/+1 counters between the two, want Pridemate's one and Heliod's one", got)
	}
}

// At three +1/+1 counters Voice's own trigger gives it flying and
// vigilance partway through the batch, so the order may matter and the
// prompt stays.
func TestVoiceOfTheBlessedCrossingFourCountersStillAsks(t *testing.T) {
	g, me, ids := t8709Board(t, "Voice of the Blessed", "Ajani's Pridemate")
	voice := ids["Voice of the Blessed"]
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(voice, game.CounterPlusOne, 3); err != nil {
			t.Fatal(err)
		}
	})
	ch := t8709Gain(t, g, me, 1)
	if ch == nil {
		t.Fatal("Voice crossing four counters did not ask")
	}
	if !strings.Contains(ch.TriggerOrderWhy, "Voice of the Blessed") {
		t.Errorf("the prompt says %q, want it to name Voice of the Blessed", ch.TriggerOrderWhy)
	}
	if got := t8709Counters(g, voice); got != 4 {
		t.Errorf("Voice has %d counters, want 4", got)
	}
}

// Archangel of Thune puts its counter on Voice too, by an amount the check
// doesn't bound, so beside Voice it keeps asking.
// Archangel's counter on each creature adds one to Voice, and Voice's own
// another (#8723's countersAddedTo): from two counters the batch reaches
// four and Voice gains flying partway through, so it asks; from none it
// reaches two, and the order changes nothing.
func TestArchangelOfThuneBesideVoiceStillAsks(t *testing.T) {
	g, me, ids := t8709Board(t, "Voice of the Blessed", "Archangel of Thune")
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(ids["Voice of the Blessed"], game.CounterPlusOne, 2); err != nil {
			t.Fatal(err)
		}
	})
	t8709Settle(t, g)
	if t8709Gain(t, g, me, 1) == nil {
		t.Fatal("Archangel beside Voice at two counters did not ask")
	}
	g, me, ids = t8709Board(t, "Voice of the Blessed", "Archangel of Thune")
	if ch := t8709Gain(t, g, me, 1); ch != nil {
		t.Fatalf("Archangel beside Voice at no counters asked: %q", ch.TriggerOrderWhy)
	}
	if got := t8709Counters(g, ids["Voice of the Blessed"]); got != 2 {
		t.Errorf("Voice has %d counters, want 2", got)
	}
}

// An Enduring Tenacity trigger saved before #8709 froze no amount; it
// still drains the life its event gained.
func TestEnduringTenacityTriggerWithoutAFrozenAmountDrainsWhatWasGained(t *testing.T) {
	g, me, _ := t8709Board(t, "Enduring Tenacity")
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.GainLifeNow(t, g, uuid.Nil, me, 3)
	for i := 0; i < 16 && len(g.PendingChoices) == 0; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	c := g.PendingChoices[0]
	if c.Kind != game.PendingChoicePickTarget {
		t.Fatalf("a %q prompt, want Tenacity's target", c.Kind)
	}
	if err := g.ResolvePickTarget(c.ID, c.Chooser, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); err != nil {
		t.Fatal(err)
	}
	zeroed := 0
	g.WithWriteLock(func() {
		for _, it := range g.StackMeta {
			if strings.HasPrefix(it.Label, "Enduring Tenacity") {
				it.Params.Amount = 0
				zeroed++
			}
		}
	})
	if zeroed != 1 {
		t.Fatalf("%d Tenacity items on the stack, want 1", zeroed)
	}
	if ch := t8709Settle(t, g); ch != nil {
		t.Fatalf("asked: %q", ch.TriggerOrderWhy)
	}
	if opp.Life != 37 {
		t.Errorf("the opponent is at %d, want 37", opp.Life)
	}
}
