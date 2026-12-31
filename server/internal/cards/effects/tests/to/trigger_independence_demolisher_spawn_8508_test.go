package teststo

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_demolisher_spawn_8508_test.go — #8508 (the data113
// audit): Demolisher Spawn's delirium pump was a closure with no footprint,
// so it asked "The game can't yet compare Demolisher Spawn's trigger" beside
// Winter's "mill three cards" on every shared attack. It now declares the
// attackers it pumps and the graveyard it counts.

// t8508Settle runs the stack out, answering every "you may" and every "you
// may pay" yes. It answers a trigger-order prompt with the order offered, or
// with that order reversed, and returns how many there were.
func t8508Settle(t *testing.T, g *game.Game, reverse bool) (orders int, why string) {
	t.Helper()
	for i := 0; i < 96; i++ {
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			var err error
			switch c.Kind {
			case game.PendingChoiceTriggerOrder:
				orders++
				why = c.TriggerOrderWhy
				ids := append([]uuid.UUID(nil), c.TriggerOrderIDs...)
				if reverse {
					for a, b := 0, len(ids)-1; a < b; a, b = a+1, b-1 {
						ids[a], ids[b] = ids[b], ids[a]
					}
				}
				err = g.ResolveTriggerOrder(c.ID, c.Chooser, ids)
			case game.PendingChoiceTriggerPrompt:
				err = g.ResolveTriggerPrompt(c.ID, c.Chooser, true)
			case game.PendingChoicePayUnless:
				err = g.ResolvePayUnless(c.ID, c.Chooser, true)
			case game.PendingChoicePickTarget:
				// The permanent named Dummy, or the next seat.
				target := game.TargetRef{Kind: game.TargetPlayer, ID: g.Seats[1].ID}
				for _, card := range g.Battlefield.Cards {
					if card.Name == "Dummy" {
						target = game.TargetRef{Kind: game.TargetCard, ID: card.InstanceID}
					}
				}
				err = g.ResolvePickTarget(c.ID, c.Chooser, target)
			case game.PendingChoiceSurveil:
				err = g.ResolveSurveil(c.ID, c.Chooser, nil, c.ScryCards)
			case game.PendingChoiceChooseCards:
				err = g.ResolveChooseCards(c.ID, c.Chooser, nil)
			default:
				t.Fatalf("a %q prompt this test does not answer: %+v", c.Kind, c)
			}
			if err != nil {
				t.Fatalf("answering %q: %v", c.Kind, err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return orders, why
		}
		if err := g.PassPriority(); err != nil && !strings.Contains(err.Error(), "choice") {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	t.Fatal("the stack never settled")
	return orders, why
}

// t8508State is everything the two orders of a batch are compared on: each
// player's life, hand, library, graveyard and mana, and each permanent.
func t8508State(g *game.Game) string {
	var out []string
	g.ReadSnapshot(func() {
		for i, p := range g.Seats {
			var yard, hand []string
			for _, c := range p.Graveyard.Cards {
				yard = append(yard, c.Name)
			}
			for _, c := range p.Hand.Cards {
				hand = append(hand, c.Name)
			}
			sort.Strings(yard)
			sort.Strings(hand)
			out = append(out, fmt.Sprintf("seat %d life %d library %d mana %d hand %v graveyard %v", i, p.Life, p.Library.Size(), p.ManaPool.Total(), hand, yard))
		}
		var perms []string
		for _, c := range g.Battlefield.Cards {
			e := c.Effective()
			perms = append(perms, fmt.Sprintf("%s under %v %d/%d damage %d tapped %v counters %v attacking %v", c.Name, seatOf(g, c.Controller), e.Power, e.Toughness, c.DamageMarked, c.Tapped, c.Counters, c.AttackingTarget != uuid.Nil))
		}
		sort.Strings(perms)
		out = append(out, perms...)
	})
	return strings.Join(out, "\n")
}

func seatOf(g *game.Game, id uuid.UUID) int {
	for i, p := range g.Seats {
		if p.ID == id {
			return i
		}
	}
	return -1
}

// t8508WantBatch wants two or more triggers waiting for a target or for a
// place on the stack, or on it already.
func t8508WantBatch(t *testing.T, g *game.Game) {
	t.Helper()
	n := len(g.PendingTriggers) + len(g.StackMeta)
	for _, c := range g.PendingChoices {
		if c.Kind == game.PendingChoicePickTarget {
			n++
		}
	}
	if n < 2 {
		t.Fatalf("%d triggers, want a batch", n)
	}
}

// t8508Table is a fresh game in my main phase with every seat's
// trigger-order setting at mode and six instants on top of my library.
func t8508Table(t *testing.T, mode game.TriggerOrderMode) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = mode
	}
	for i := 0; i < 6; i++ {
		effectstest.B02TopOfLibrary(me, "Library Card", "Instant")
	}
	return g, me
}

// t8508SameBothWays builds one batch three times. In "when it matters" mode
// it must not ask. Asked every time instead, the order offered and its
// reverse must both give the state the unasked batch gave. It returns that
// state.
func t8508SameBothWays(t *testing.T, build func(t *testing.T, mode game.TriggerOrderMode) *game.Game) string {
	t.Helper()
	run := func(mode game.TriggerOrderMode, reverse bool) (string, int) {
		g := build(t, mode)
		t8508WantBatch(t, g)
		orders, _ := t8508Settle(t, g, reverse)
		return t8508State(g), orders
	}
	got, orders := run(game.TriggerOrderWhenItMatters, false)
	if orders != 0 {
		t.Errorf("asked for an order %d times, want none", orders)
	}
	for _, reverse := range []bool{false, true} {
		other, asked := run(game.TriggerOrderAlways, reverse)
		if asked == 0 {
			t.Error("Always ask did not ask: the comparison proves nothing")
		}
		if other != got {
			t.Errorf("the order shows (reversed %v):\n%s\n--- without the prompt:\n%s", reverse, other, got)
		}
	}
	return got
}

// t8508Asks builds a batch and wants exactly one order prompt, whose
// sentence holds why.
func t8508Asks(t *testing.T, why string, build func(t *testing.T, mode game.TriggerOrderMode) *game.Game) string {
	t.Helper()
	g := build(t, game.TriggerOrderWhenItMatters)
	t8508WantBatch(t, g)
	if orders, got := t8508Settle(t, g, false); orders != 1 || !strings.Contains(got, why) {
		t.Errorf("asked for an order %d times (%q), want once saying %q", orders, got, why)
	}
	return t8508State(g)
}

// t8508Graveyard puts one card of each type line into p's graveyard.
func t8508Graveyard(p *game.Player, typeLines ...string) {
	for _, tl := range typeLines {
		effectstest.PushGraveyardPermanent(p, "Grave "+tl, tl, "{1}")
	}
}

var t8508FourTypes = []string{"Artifact", "Enchantment", "Creature — Bear", "Land"}

// t8508SpawnAttack has Demolisher Spawn, a 2/2 and the extra attackers
// attack, with the four types in my graveyard when they are given, and
// leaves the attack triggers waiting. setup places the rest of the board.
func t8508SpawnAttack(t *testing.T, mode game.TriggerOrderMode, grave []string, setup func(g *game.Game, me *game.Player), extra ...string) *game.Game {
	t.Helper()
	g, me := t8508Table(t, mode)
	opp := g.Seats[1]
	t8508Graveyard(me, grave...)
	attackers := []uuid.UUID{
		effectstest.B12Push(g, me.ID, "Demolisher Spawn", "Enchantment Creature — Horror", effectstest.OracleByName("Demolisher Spawn"), 7, 7),
		effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2),
	}
	for _, n := range extra {
		o := effectstest.OracleByName(n)
		if o == "" {
			t.Fatalf("no catalog row for %s", n)
		}
		attackers = append(attackers, effectstest.B12Push(g, me.ID, n, "Creature — Human", o, 3, 3))
	}
	if setup != nil {
		setup(g, me)
	}
	effectstest.DeclareAttack(t, g, opp.ID, attackers...)
	return g
}

const t8508Winter = "Winter, Cynical Opportunist"

// The issue's batch: Demolisher Spawn's pump beside Winter's "mill three
// cards". Four types are in the graveyard, so the mill can't change the
// answer, and it touches no attacker.
func TestDemolisherSpawnBesideWintersMillDoesNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	state := t8508SameBothWays(t, func(t *testing.T, mode game.TriggerOrderMode) *game.Game {
		return t8508SpawnAttack(t, mode, t8508FourTypes, nil, t8508Winter)
	})
	for _, want := range []string{"Bear under 0 6/6", t8508Winter + " under 0 7/7", "Demolisher Spawn under 0 7/7"} {
		if !strings.Contains(state, want) {
			t.Errorf("no %q in\n%s", want, state)
		}
	}
}

// Delirium broke after the attack (the graveyard lost its land in
// response): the mill first can bring it back, so the order shows.
func TestDemolisherSpawnWithoutDeliriumBesideAMillAsks(t *testing.T) {
	g, me := t8508Table(t, game.TriggerOrderWhenItMatters)
	effectstest.B02TopOfLibrary(me, "Milled Land", "Land")
	t8508Graveyard(me, t8508FourTypes...)
	// The land leaves while the triggers wait, before they are ordered:
	// an attack watcher that empties it would be a third item, so the
	// test takes it out between the harvest and the drain.
	spawn := effectstest.B12Push(g, me.ID, "Demolisher Spawn", "Enchantment Creature — Horror", effectstest.OracleByName("Demolisher Spawn"), 7, 7)
	winter := effectstest.B12Push(g, me.ID, t8508Winter, "Creature — Human", effectstest.OracleByName(t8508Winter), 3, 3)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.InstanceID == spawn || c.InstanceID == winter {
				c.AttackingTarget = g.Seats[1].ID
			}
		}
		for _, id := range []uuid.UUID{spawn, winter} {
			g.EmitEvent(game.Event{Kind: game.EventAttack, CardID: id, Actor: me.ID, Target: g.Seats[1].ID})
		}
		for _, c := range me.Graveyard.Cards {
			if c.Name == "Grave Land" {
				if err := g.ExileCardForEffect(c.InstanceID); err != nil {
					t.Fatal(err)
				}
				break
			}
		}
	})
	if orders, why := t8508Settle(t, g, false); orders != 1 || !strings.Contains(why, `checks its "if" again`) {
		t.Errorf("asked %d times (%q), want 1: the mill can make delirium true again", orders, why)
	}
}

// Kozilek in the library: milled, it shuffles the graveyard away above the
// Spawn's trigger, and the pump finds no delirium.
func TestDemolisherSpawnBesideAMillThatCanShuffleTheGraveyardAsks(t *testing.T) {
	t8508Asks(t, `checks its "if" again`, func(t *testing.T, mode game.TriggerOrderMode) *game.Game {
		return t8508SpawnAttack(t, mode, t8508FourTypes, func(g *game.Game, me *game.Player) {
			me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Kozilek, Butcher of Truth", TypeLine: "Legendary Creature — Eldrazi",
				OracleID: effectstest.OracleByName("Kozilek, Butcher of Truth"), Owner: me.ID, Controller: me.ID})
		}, t8508Winter)
	})
}

// A token another trigger puts onto the battlefield attacking is pumped
// only if it is there first: Soaring Lightbringer's Glimmer.
func TestDemolisherSpawnBesideAnAttackingTokenAsks(t *testing.T) {
	t8508Asks(t, `permanents entering the battlefield`, func(t *testing.T, mode game.TriggerOrderMode) *game.Game {
		return t8508SpawnAttack(t, mode, t8508FourTypes, func(g *game.Game, me *game.Player) {
			effectstest.B12Push(g, me.ID, "Soaring Lightbringer", "Enchantment Creature — Bird Glimmer", t82LightbringerOracle, 4, 5)
		})
	})
}

// Beside a pump the check can't describe (Honored Crop-Captain's own
// closure), it still asks.
func TestDemolisherSpawnBesideAnUndescribedPumpAsks(t *testing.T) {
	t8508Asks(t, `compare Honored Crop-Captain's trigger`, func(t *testing.T, mode game.TriggerOrderMode) *game.Game {
		return t8508SpawnAttack(t, mode, t8508FourTypes, nil, "Honored Crop-Captain")
	})
}

// A watcher of cards being milled still makes the batch ask.
func TestDemolisherSpawnBesideAMillWithAWatcherAsks(t *testing.T) {
	t8508Asks(t, `Syr Konrad watches`, func(t *testing.T, mode game.TriggerOrderMode) *game.Game {
		return t8508SpawnAttack(t, mode, t8508FourTypes, func(g *game.Game, me *game.Player) {
			pushByName(t, g, me, "Syr Konrad, the Grim", "Legendary Creature — Human Knight")
		}, t8508Winter)
	})
}
