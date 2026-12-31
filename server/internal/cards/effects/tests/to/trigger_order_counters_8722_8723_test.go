package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_order_counters_8722_8723_test.go — the trig101 audit's
// creature-entry prompts where the order can't matter. #8723: a +1/+1
// counter on Pelt Collector or Skyknight Squire read as a change to the
// rules far below their three-counter statics. #8722: a +1/+1 counter tied
// with a pump or another counter on one creature, and with fixed damage
// its source deals.

// t8723Board is t8709Board with each named card at the given count of
// +1/+1 counters.
func t8723Board(t *testing.T, counters map[string]int, names ...string) (*game.Game, *game.Player, map[string]uuid.UUID) {
	t.Helper()
	g, me, ids := t8709Board(t, names...)
	for n, k := range counters {
		if k == 0 {
			continue
		}
		g.WithWriteLock(func() {
			if err := g.AddCounterForEffect(ids[n], game.CounterPlusOne, k); err != nil {
				t.Fatal(err)
			}
		})
	}
	t8709Settle(t, g)
	return g, me, ids
}

// t8723Bears casts a vanilla 3/3 under the active player and settles the
// stack, returning the first order prompt. Its power beats Pelt
// Collector's 1, so Pelt's "if" holds.
func t8723Bears(t *testing.T, g *game.Game) (uuid.UUID, *game.PendingChoice) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Craw Wurm", TypeLine: "Creature — Wurm",
		Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	return id, t8709Settle(t, g)
}

func TestCounterThresholdCardsFarBelowTheirCountDoNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, tc := range []struct {
		name     string
		cards    []string
		counters map[string]int
		ask      bool
		// want is each card's +1/+1 counters after the batch.
		want map[string]int
	}{
		// #8723's done-when: at 0 counters beside Soul Warden, nothing.
		{"pelt at 0 beside warden", []string{"Pelt Collector", "Soul Warden"}, nil, false, map[string]int{"Pelt Collector": 1}},
		{"squire at 0 beside warden", []string{"Skyknight Squire", "Soul Warden"}, nil, false, map[string]int{"Skyknight Squire": 1}},
		{"squire at 1 beside warden", []string{"Skyknight Squire", "Soul Warden"}, map[string]int{"Skyknight Squire": 1}, false, map[string]int{"Skyknight Squire": 2}},
		// Beside Cathars' Crusade the batch adds two: from 0 it stays at 2.
		{"squire at 0 beside crusade", []string{"Skyknight Squire", "Cathars' Crusade"}, nil, false, map[string]int{"Skyknight Squire": 2}},
		// From 2 a counter takes it to three, and its flying and Knight
		// type turn on partway through.
		{"squire at 2 beside warden", []string{"Skyknight Squire", "Soul Warden"}, map[string]int{"Skyknight Squire": 2}, true, nil},
		{"squire at 1 beside crusade", []string{"Skyknight Squire", "Cathars' Crusade"}, map[string]int{"Skyknight Squire": 1}, true, nil},
		// #8723's done-when: Pelt at 2 beside Crusade still asks (its
		// "if" reads the power Crusade changes, and the count crosses).
		{"pelt at 2 beside crusade", []string{"Pelt Collector", "Cathars' Crusade"}, map[string]int{"Pelt Collector": 2}, true, nil},
		// A replacement that adds counters takes the count past what the
		// footprints say: Hardened Scales makes Squire's one counter two.
		{"squire at 1 beside warden under hardened scales", []string{"Skyknight Squire", "Soul Warden", "Hardened Scales"}, map[string]int{"Skyknight Squire": 1}, true, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, _, ids := t8723Board(t, tc.counters, tc.cards...)
			_, ch := t8723Bears(t, g)
			if (ch != nil) != tc.ask {
				why := ""
				if ch != nil {
					why = ch.TriggerOrderWhy
				}
				t.Fatalf("asked %v (%q), want %v", ch != nil, why, tc.ask)
			}
			if ch != nil {
				t.Logf("asked: %q", ch.TriggerOrderWhy)
			}
			for n, k := range tc.want {
				if got := t8709Counters(g, ids[n]); got != k {
					t.Errorf("%s has %d +1/+1 counters, want %d", n, got, k)
				}
			}
		})
	}
}

// #8722: Cathars' Crusade beside a +1/+1 counter, a pump, or fixed damage
// from the creature it also puts a counter on.
func TestCrusadeBesideCountersPumpsAndFixedDamageDoesNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, tc := range []struct {
		other string
		// counters is the other card's +1/+1 counters after the batch,
		// and power its power.
		counters, power int
		oppLife         int
	}{
		{"Champion of Lambholt", 2, 3, 40},
		{"Boss's Chauffeur", 2, 3, 40},
		{"Celebrity Fencer", 2, 3, 40},
		{"Griffin Protector", 1, 3, 40},
		{"Beast-Kin Ranger", 1, 3, 40},
		{"Witty Roastmaster", 1, 2, 39},
		{"Agate Instigator", 1, 2, 39},
	} {
		t.Run(tc.other, func(t *testing.T) {
			g, _, ids := t8723Board(t, nil, "Cathars' Crusade", tc.other)
			bears, ch := t8723Bears(t, g)
			if ch != nil {
				t.Fatalf("asked: %q", ch.TriggerOrderWhy)
			}
			if got := t8709Counters(g, ids[tc.other]); got != tc.counters {
				t.Errorf("%s has %d +1/+1 counters, want %d", tc.other, got, tc.counters)
			}
			if got := t8709Counters(g, bears); got != 1 {
				t.Errorf("the entering creature has %d +1/+1 counters, want 1", got)
			}
			var power int
			g.WithWriteLock(func() {
				c, _ := g.LookupCardForEffect(ids[tc.other])
				power = c.CurrentPower()
			})
			if power != tc.power {
				t.Errorf("%s has power %d, want %d", tc.other, power, tc.power)
			}
			if got := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].Life; got != tc.oppLife {
				t.Errorf("the next seat is at %d, want %d", got, tc.oppLife)
			}
		})
	}
}

// The Great Henge's counter on the entering creature and its draw beside
// Crusade's counter on that creature: the creature gets two either way.
func TestGreatHengeBesideCrusadeDoesNotAsk(t *testing.T) {
	g, me, _ := t8723Board(t, nil, "Cathars' Crusade", "The Great Henge")
	hand := len(me.Hand.Cards)
	bears, ch := t8723Bears(t, g)
	if ch != nil {
		t.Fatalf("asked: %q", ch.TriggerOrderWhy)
	}
	if got := t8709Counters(g, bears); got != 2 {
		t.Errorf("the entering creature has %d counters, want 2", got)
	}
	if got := len(me.Hand.Cards); got != hand+1 {
		t.Errorf("hand went from %d to %d, want the Henge's one draw", hand, got)
	}
}

// What still asks: Marauding Raptor's 2 damage to the entering creature
// beside Crusade (the counter decides whether it survives), and a board
// static that grants keywords to creatures with counters beside a damage
// source that gets one.
func TestCrusadeBesideDamageThatCanSeeTheCounterStillAsks(t *testing.T) {
	parallelUnlessRace(t)
	g, _, _ := t8723Board(t, nil, "Cathars' Crusade", "Marauding Raptor")
	if _, ch := t8723Bears(t, g); ch == nil {
		t.Error("Marauding Raptor beside Crusade: no prompt")
	}
	// Syphon Sliver grants lifelink: the check doesn't read which
	// creatures a keyword grant reaches, so a damage source that gets a
	// counter keeps the prompt.
	g, _, _ = t8723Board(t, nil, "Cathars' Crusade", "Witty Roastmaster", "Syphon Sliver")
	if _, ch := t8723Bears(t, g); ch == nil {
		t.Error("Witty Roastmaster beside Crusade under Syphon Sliver: no prompt")
	}
}
