package heuristic

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// plan_cast_payoff_test.go — #7622: the turn plan casts a permanent that
// pays on each spell the bot casts before the spells it pays on.

func castPayoffPick(t *testing.T, in aiseat.Input, on bool) string {
	t.Helper()
	cfg := DefaultConfig()
	cfg.PlanCastPayoffsFirst = on
	d, err := NewWithConfig(cfg).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return in.Moves[d.Index].Label
}

// withInvocationPayoff is judged-bd04429d-2070-s2 with the cast payoff
// Sunbird's Invocation has declared since #7622, which the frozen view
// predates.
func withInvocationPayoff(t *testing.T, pay protocol.CastPayoffView) aiseat.Input {
	t.Helper()
	in := loadStrengthPosition(t, "judged-bd04429d-2070-s2")
	for i := range in.View.Seats {
		hand := in.View.Seats[i].Hand.Cards
		for k := range hand {
			if hand[k].Name == "Sunbird's Invocation" {
				hand[k].AbilityRows[0].Purpose = &protocol.PurposeView{CastPayoff: &pay}
				return in
			}
		}
	}
	t.Fatal("no Sunbird's Invocation in hand")
	return in
}

func TestInvocationBeforeTheSpellsItPaysOn(t *testing.T) {
	in := withInvocationPayoff(t, protocol.CastPayoffView{FreeCast: true, FromHand: true})
	if got := castPayoffPick(t, in, false); got != "Cast Karn, the Great Creator" {
		t.Fatalf("switch off: %q; this board no longer shows the problem", got)
	}
	if got := castPayoffPick(t, in, true); got != "Cast Sunbird's Invocation" {
		t.Errorf("chose %q, want Sunbird's Invocation first", got)
	}
}

// A payoff that pays on neither Karn nor Jace keeps its place.
func TestCastPayoffOnOtherSpellsKeepsItsPlace(t *testing.T) {
	for _, pay := range []protocol.CastPayoffView{
		{Spells: "instant_or_sorcery", DamageEachOpponent: 2},
		{Spells: "noncreature", MinManaValue: 5, DamageEachOpponent: 2},
	} {
		if got := castPayoffPick(t, withInvocationPayoff(t, pay), true); got != "Cast Karn, the Great Creator" {
			t.Errorf("%+v: chose %q, want Karn first", pay, got)
		}
	}
}

// The new place comes from what the payoff pays on: ahead of a draw it
// pays on, only ahead of the rest otherwise, and never ahead of a sweep
// that would remove it.
func TestCastPayoffClass(t *testing.T) {
	st := &state{me: "me"}
	card := func(typ, cost string, pp *protocol.PurposeView) *planCandidate {
		c := &protocol.CardView{InstanceID: typ + cost, TypeLine: typ, ManaCost: cost, Power: 2, Toughness: 2, Controller: "me"}
		if pp != nil {
			c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Purpose: pp}}
		}
		return &planCandidate{card: c, class: 2, baseClass: 2}
	}
	p := NewWithConfig(DefaultConfig())
	guttersnipe := &protocol.PurposeView{CastPayoff: &protocol.CastPayoffView{Spells: "instant_or_sorcery", DamageEachOpponent: 2}}

	snipe, draw := card("Creature — Goblin Shaman", "{2}{R}", guttersnipe), card("Sorcery", "{R}", nil)
	draw.class, draw.baseClass = 1, 1
	p.orderCastPayoffsFirst(st, []*planCandidate{snipe, draw})
	if snipe.class != 0 || snipe.baseClass != 2 {
		t.Errorf("beside a draw: class %d/%d, want 0/2", snipe.class, snipe.baseClass)
	}

	snipe, bolt := card("Creature — Goblin Shaman", "{2}{R}", guttersnipe), card("Instant", "{R}", nil)
	p.orderCastPayoffsFirst(st, []*planCandidate{snipe, bolt})
	if snipe.class != 1 {
		t.Errorf("beside a burn spell: class %d, want 1", snipe.class)
	}

	snipe, wipe := card("Creature — Goblin Shaman", "{2}{R}", guttersnipe), card("Sorcery", "{2}{W}{W}", nil)
	wipe.card.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}}
	wipe.sweep = true
	p.orderCastPayoffsFirst(st, []*planCandidate{snipe, wipe})
	if snipe.class != 2 {
		t.Errorf("beside a wipe that kills it: class %d, want 2", snipe.class)
	}
}
