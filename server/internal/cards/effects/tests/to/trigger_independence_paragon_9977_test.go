package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_paragon_9977_test.go — #9977: Nykthos Paragon's
// "you may put that many +1/+1 counters on each creature you control. Do
// this only once each turn" declares its footprint (effects.OnceEachTurn,
// game.FootprintCondOnceEachTurn), so beside Ajani's Pridemate after one
// gain the batch doesn't ask. Two Paragon triggers from two gains tie on
// the once-each-turn tally (CR 603.2h) and still ask.

const t9977ParagonOracle = "367ac7e2-5056-48f3-a296-87d6cb1f7b54"

func t9977PushParagon(g *game.Game, me *game.Player) {
	effectstest.B12Push(g, me.ID, "Nykthos Paragon", "Enchantment Creature — Human Soldier", t9977ParagonOracle, 4, 6)
}

// t9977Gains puts the Paragon and a Bear on my side, Ajani's Pridemate too
// when pridemate is set, and fires one gain of each amount in one batch.
func t9977Gains(pridemate bool, amounts ...int) t146Board {
	return t146Board{setup: func(_ *testing.T, g *game.Game, me *game.Player) (func(), uuid.UUID) {
		if pridemate {
			pushPridemate(g, me.ID)
		}
		bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		t9977PushParagon(g, me)
		return func() {
			g.WithWriteLock(func() {
				for _, n := range amounts {
					_ = g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, n)
				}
			})
		}, bear
	}}
}

func TestNykthosParagonBesidePridemateAfterOneGainDoesNotAsk(t *testing.T) {
	b := t9977Gains(true, 3)
	asked, quiet, why := t146Play(t, b, "")
	if asked {
		t.Fatalf("asked: %q", why)
	}
	for _, want := range []string{
		"Bear (token false) seat 0 [Creature] [Bear] 2/2 [] counters map[+1/+1:3]",
		"Ajani's Pridemate (token false) seat 0 [Creature] [Cat Soldier] 1/1 [] counters map[+1/+1:4]",
	} {
		if !strings.Contains(quiet, want) {
			t.Errorf("missing %q:\n%s", want, quiet)
		}
	}
	for _, mode := range []string{"offered", "reversed"} {
		askedAlways, final, _ := t146Play(t, b, mode)
		if !askedAlways {
			t.Fatalf("%s: always ask did not ask, so the orders are not compared", mode)
		}
		if final != quiet {
			t.Errorf("the %s order gives another game:\n%s\n\nskipped:\n%s", mode, final, quiet)
		}
	}
}

// Two gains of different sizes: whichever Paragon trigger resolves first
// puts its counters, so the order decides 3 or 2 on each creature.
func TestTwoNykthosParagonTriggersInOneBatchStillAsk(t *testing.T) {
	for _, pridemate := range []bool{false, true} {
		b := t9977Gains(pridemate, 3, 2)
		asked, _, why := t146Play(t, b, "")
		if !asked {
			t.Fatalf("pridemate %v: no prompt, though the order picks which gain's counters go on", pridemate)
		}
		if !pridemate && !strings.Contains(why, "once-each-turn") {
			t.Errorf("the sentence names something else: %q", why)
		}
		_, offered, _ := t146Play(t, b, "offered")
		_, reversed, _ := t146Play(t, b, "reversed")
		if offered == reversed {
			t.Errorf("pridemate %v: both orders give one game, so the probe proves nothing:\n%s", pridemate, offered)
		}
	}
}

// Only once each turn: a second gain later in the turn makes no trigger.
func TestNykthosParagonPutsCountersOnlyOnceEachTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	t9977PushParagon(g, me)
	effectstest.ToMain(t, g)
	for range 2 {
		g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 2) })
		g.RunStateChecksForTest()
		for range 32 {
			if len(g.PendingChoices) > 0 {
				ch := g.PendingChoices[0]
				if ch.Kind != game.PendingChoiceTriggerPrompt {
					t.Fatalf("a %q prompt opened", ch.Kind)
				}
				if err := g.ResolveTriggerPrompt(ch.ID, ch.Chooser, true); err != nil {
					t.Fatal(err)
				}
				continue
			}
			if effectstest.StackFullyEmpty(g) {
				break
			}
			if err := g.PassPriority(); err != nil {
				t.Fatal(err)
			}
		}
	}
	if n := effectstest.CounterCount(g, bear, game.CounterPlusOne); n != 2 {
		t.Errorf("the Bear has %d counters, want 2: the first gain's alone", n)
	}
}

// Two gains of one size: either trigger puts the same counters, so the
// order shows nothing.
func TestTwoNykthosParagonTriggersOfOneSizeDoNotAsk(t *testing.T) {
	b := t9977Gains(false, 2, 2)
	asked, quiet, why := t146Play(t, b, "")
	if asked {
		t.Fatalf("asked: %q", why)
	}
	if !strings.Contains(quiet, "Bear (token false) seat 0 [Creature] [Bear] 2/2 [] counters map[+1/+1:2]") {
		t.Errorf("no Bear with two counters:\n%s", quiet)
	}
}
