package game

import "testing"

// retarget_new_player_test.go — #5627: "The new target must be a player"
// (Rebound). CR 115.7: "Some effects allow a player to change the
// target(s) of a spell or ability". RetargetOffer.NewTargetPlayer narrows
// the prompt to players, refuses an answer naming a card, and rides a
// restore point.

// A Bolt aimed at a player may move only to another player: the prompt
// offers no creature, a creature is refused, and a player is taken.
func TestRetargetNewTargetMustBeAPlayer(t *testing.T) {
	g := newActiveGame(t)
	retargetSpecs(t)
	advanceTo(t, g, StepPrecombatMain)
	me, opp := g.Seats[0], g.Seats[1]
	bear := pushRetargetCreature(g, opp, "Bear")
	item := castTargeted(t, g, me, retargetBoltOracle, []TargetRef{{Kind: TargetPlayer, ID: opp.ID}})
	g.WithWriteLock(func() {
		if err := g.OfferRetargetForEffect(RetargetOffer{
			ItemID: item.ID, Chooser: opp.ID, Policy: RetargetChangeOne, Reason: "Rebound", NewTargetPlayer: true,
		}); err != nil {
			t.Fatalf("OfferRetargetForEffect: %v", err)
		}
	})
	prompt := findRetargetPrompt(g, opp.ID)
	if prompt == nil {
		t.Fatal("no retarget prompt")
	}
	if len(prompt.PickTargetCards) != 0 {
		t.Errorf("the prompt offers cards %v, want none", prompt.PickTargetCards)
	}
	if !prompt.RetargetNewPlayer || len(prompt.PickTargetPlayers) == 0 {
		t.Fatalf("prompt %+v, want a players-only retarget", prompt)
	}
	if err := g.ResolveRetarget(prompt.ID, opp.ID, []TargetRef{{Kind: TargetCard, ID: bear}}); err == nil {
		t.Error("an answer naming a creature was taken")
	}
	// The flag survives a restore point.
	_, restored := roundTrip(t, g)
	if p := findRetargetPrompt(restored, opp.ID); p == nil || !p.RetargetNewPlayer {
		t.Errorf("restored prompt %+v, want RetargetNewPlayer", p)
	}
	other := me.ID
	if err := g.ResolveRetarget(prompt.ID, opp.ID, []TargetRef{{Kind: TargetPlayer, ID: other}}); err != nil {
		t.Fatalf("ResolveRetarget: %v", err)
	}
	if got := g.StackMeta[item.ID].Targets; len(got) != 1 || got[0].Kind != TargetPlayer || got[0].ID != other {
		t.Errorf("item targets = %+v, want the other player", got)
	}
}

// A spell aimed at a creature with only creatures to move to has no
// player to go to: no prompt is asked (CR 115.7a: a target may be changed
// only to another legal target).
func TestRetargetNewPlayerWithNoPlayerAsksNothing(t *testing.T) {
	g := newActiveGame(t)
	retargetSpecs(t)
	advanceTo(t, g, StepPrecombatMain)
	me, opp := g.Seats[0], g.Seats[1]
	first := pushRetargetCreature(g, opp, "First")
	pushRetargetCreature(g, opp, "Second")
	item := castTargeted(t, g, me, retargetOneOracle, []TargetRef{{Kind: TargetCard, ID: first}})
	g.WithWriteLock(func() {
		if err := g.OfferRetargetForEffect(RetargetOffer{
			ItemID: item.ID, Chooser: opp.ID, Policy: RetargetChangeOne, NewTargetPlayer: true,
		}); err != nil {
			t.Fatalf("OfferRetargetForEffect: %v", err)
		}
	})
	if findRetargetPrompt(g, opp.ID) != nil {
		t.Error("a players-only retarget of a creature-only clause asked a question")
	}
}
