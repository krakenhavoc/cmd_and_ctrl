package game

import (
	"testing"

	"github.com/google/uuid"
)

// trigger_player_reads_test.go — #7660: a condition that reads a life
// total or a hand size conflicts with what can break it, and nothing
// else.

func playersCond(reads ...FootprintPlayerRead) FootprintStep {
	return FootprintStep{Kind: FootprintCondition, Cond: FootprintCondPlayers, PlayerReads: reads}
}

// heldAccess resolves steps for an item of mine whose outermost "if"
// holds, as triggerAccessLocked does, with the opponent as the actor of
// its event.
func (f condFixture) heldAccess(t *testing.T, held bool, steps ...FootprintStep) triggerAccess {
	t.Helper()
	item := f.item()
	item.Trigger = &TriggerContext{Event: Event{Actor: f.opp.ID}}
	a := newTriggerAccess(item.Controller)
	for i, s := range steps {
		a.condHolds = held && i == 0
		if !f.g.addFootprintStepLocked(&a, item, s, nil) {
			t.Fatalf("the check refused %+v", s)
		}
	}
	return a
}

func TestAPlayerConditionConflictsWithWhatCanBreakIt(t *testing.T) {
	gainTwo := FootprintStep{Kind: FootprintGainLife, N: 2}
	drain := FootprintStep{Kind: FootprintLoseLifeEachOpponent, N: 1}
	pingMe := FootprintStep{Kind: FootprintDamageController, N: 1}
	mill := FootprintStep{Kind: FootprintMill, N: 1}
	token := FootprintStep{Kind: FootprintCreateToken, N: 1}
	life := func(of FootprintPlayers, by FootprintBrokenBy) FootprintPlayerRead {
		return FootprintPlayerRead{Fact: FootprintLifeTotal, Of: of, BrokenBy: by}
	}
	hand := func(of FootprintPlayers, by FootprintBrokenBy) FootprintPlayerRead {
		return FootprintPlayerRead{Fact: FootprintHandSize, Of: of, BrokenBy: by}
	}
	rise, fall, either := FootprintBrokenByRise, FootprintBrokenByFall, FootprintBrokenByEither
	for _, c := range []struct {
		name  string
		held  bool
		read  FootprintPlayerRead
		other FootprintStep
		asks  bool
	}{
		{"5 or less life, a gain", true, life(FootprintYou, rise), gainTwo, true},
		{"5 or less life, damage to me", true, life(FootprintYou, rise), pingMe, false},
		{"5 or less life, a drain of the opponents", true, life(FootprintYou, rise), drain, false},
		{"5 or less life, a draw", true, life(FootprintYou, rise), drawOne, false},
		{"5 or less life, a token", true, life(FootprintYou, rise), token, false},
		{"40 or more life, a gain", true, life(FootprintYou, fall), gainTwo, false},
		{"40 or more life, damage to me", true, life(FootprintYou, fall), pingMe, true},
		{"exactly 1 life, a gain", true, life(FootprintYou, either), gainTwo, true},
		{"exactly 1 life, damage to me", true, life(FootprintYou, either), pingMe, true},
		{"an opponent's life, my gain", true, life(FootprintOpponents, either), gainTwo, false},
		{"an opponent's life, a drain", true, life(FootprintOpponents, fall), drain, true},
		{"each player's life, my gain", true, life(FootprintEachPlayer, either), gainTwo, true},
		{"that player's life, a drain", true, life(FootprintThatPlayer, fall), drain, true},
		{"that player's life, my gain", true, life(FootprintThatPlayer, either), gainTwo, false},
		{"no cards in hand, a draw", true, hand(FootprintYou, rise), drawOne, true},
		{"no cards in hand, a gain", true, hand(FootprintYou, rise), gainTwo, false},
		{"no cards in hand, a mill", true, hand(FootprintYou, rise), mill, false},
		{"seven or more cards in hand, a draw", true, hand(FootprintYou, fall), drawOne, false},
		{"an opponent's hand, my draw", true, hand(FootprintOpponents, either), drawOne, false},
		{"each player's hand, my draw", true, hand(FootprintEachPlayer, either), drawOne, true},
		// Not holding now, the condition could be made true, so the
		// direction buys nothing.
		{"5 or less life not yet, damage to me", false, life(FootprintYou, rise), pingMe, true},
		{"seven or more cards not yet, a draw", false, hand(FootprintYou, fall), drawOne, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newCondFixture(t)
			// The guarded step makes a token, which ties with none of
			// the others.
			a := f.heldAccess(t, c.held, playersCond(c.read), token)
			if a.boardReads {
				t.Error("a player condition read the board")
			}
			want := TriggerOrderReason("")
			if c.asks {
				want = TriggerOrderReasonCondition
			}
			if r := f.conflict(a, f.heldAccess(t, false, c.other)); r != want {
				t.Errorf("%q, want %q", r, want)
			}
		})
	}
}

// Only the outermost "if" is known to hold: one inside it reads both
// ways.
func TestAnInnerPlayerConditionReadsBothWays(t *testing.T) {
	f := newCondFixture(t)
	seven := playersCond(FootprintPlayerRead{Fact: FootprintHandSize, Of: FootprintYou, BrokenBy: FootprintBrokenByFall})
	a := f.heldAccess(t, true, cond(FootprintCondNotStartingPlayer, 0), seven, gainOne)
	if r := f.conflict(a, f.heldAccess(t, false, drawOne)); r != TriggerOrderReasonCondition {
		t.Errorf("%q, want %q", r, TriggerOrderReasonCondition)
	}
}

// A board condition can read a life total besides the battlefield.
func TestABoardConditionCanAlsoReadALifeTotal(t *testing.T) {
	f := newCondFixture(t)
	s := cond(FootprintCondBoard, 0)
	s.PlayerReads = []FootprintPlayerRead{{Fact: FootprintLifeTotal, Of: FootprintYou, BrokenBy: FootprintBrokenByFall}}
	a := f.heldAccess(t, true, s, drawOne)
	for _, c := range []struct {
		other FootprintStep
		want  TriggerOrderReason
	}{
		{gainOne, ""},
		{FootprintStep{Kind: FootprintDamageController, N: 1}, TriggerOrderReasonCondition},
		{FootprintStep{Kind: FootprintCreateToken, N: 1}, TriggerOrderReasonCondition},
	} {
		if r := f.conflict(a, f.heldAccess(t, false, c.other)); r != c.want {
			t.Errorf("%s: %q, want %q", c.other.Kind, r, c.want)
		}
	}
}

// A player the batch can take out of the game is no longer one of the
// players a comparison counts.
func TestAPlayerConditionAsksBesideALossThatCanEliminate(t *testing.T) {
	f := newCondFixture(t)
	a := f.heldAccess(t, true, playersCond(FootprintPlayerRead{Fact: FootprintHandSize, Of: FootprintOpponents, BrokenBy: FootprintBrokenByRise}), gainOne)
	b := f.heldAccess(t, false, FootprintStep{Kind: FootprintLoseLifeEachOpponent, N: 1})
	statics := func() layerStatics { return layerStatics{} }
	if w := f.g.accessesConflictLocked(&b, &a, map[uuid.UUID]bool{f.opp.ID: true}, statics); w.reason != TriggerOrderReasonElimination {
		t.Errorf("%q, want %q", w.reason, TriggerOrderReasonElimination)
	}
	if w := f.g.accessesConflictLocked(&b, &a, map[uuid.UUID]bool{}, statics); w.reason != "" {
		t.Errorf("with nobody at risk: %q, want no conflict", w.reason)
	}
}

func TestAnUnreadablePlayerConditionIsRefused(t *testing.T) {
	f := newCondFixture(t)
	good := FootprintPlayerRead{Fact: FootprintLifeTotal, Of: FootprintYou}
	that := good
	that.Of = FootprintThatPlayer
	monarch := playersCond(good)
	monarch.Cond = FootprintCondMonarch
	for name, s := range map[string]FootprintStep{
		"no reads":                     playersCond(),
		"an unknown fact":              playersCond(FootprintPlayerRead{Fact: "poison", Of: FootprintYou}),
		"unknown players":              playersCond(FootprintPlayerRead{Fact: FootprintLifeTotal, Of: "nobody"}),
		"that player with no event":    playersCond(that),
		"reads on another condition":   monarch,
		"an unknown read after a good": playersCond(good, FootprintPlayerRead{}),
	} {
		if _, ok := f.access(t, s, drawOne); ok {
			t.Errorf("%s: the check must refuse it", name)
		}
	}
}
