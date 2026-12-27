package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_decayed_8656_test.go — #8656 (data122, seed
// 12220000): decayed's end-of-combat sacrifice (CR 702.147a) names its
// creature in Params.Object and declares its footprint
// (BodyRef.FootprintOfObject), as Sneak Attack's does (#8214). So the
// sacrifices of a swing of decayed Zombies drain without asking.

// decayedSwing has me attack with n decayed Zombie tokens, answers the
// attack triggers' order if it is asked, and resolves them, so each has
// queued its sacrifice at end of combat.
func decayedSwing(t *testing.T, g *game.Game, me, opp *game.Player, n int) []uuid.UUID {
	t.Helper()
	zombies := effectstest.PushTokens(g, me.ID, game.Card{Name: "Zombie", TypeLine: "Token Creature — Zombie",
		Power: 2, Toughness: 2, Colors: []string{"B"}, Keywords: []string{game.KeywordDecayed}}, n)
	effectstest.DeclareAttack(t, g, opp.ID, zombies...)
	for i := 0; i < 8 && !effectstest.StackFullyEmpty(g); i++ {
		effectstest.AnswerAnyTriggerOrderPrompt(t, g, me.ID)
		effectstest.PassPriorityAroundTable(t, g)
	}
	return zombies
}

func TestDecayedSacrificesDoNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	zombies := decayedSwing(t, g, me, opp, 3)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	for _, z := range zombies {
		if g.Battlefield.Contains(z) {
			t.Errorf("decayed Zombie %s is still on the battlefield", z)
		}
	}
}

// A death watcher sees each Zombie die, so the order shows and the prompt
// stays.
func TestDecayedSacrificesBesideADeathWatcherStillAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
	decayedSwing(t, g, me, opp, 2)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Error("no prompt beside Zulaport Cutthroat, want one")
	} else {
		t.Logf("asked: %q", ch.TriggerOrderWhy)
	}
}

// The attack triggers only schedule those sacrifices, so a swing of
// decayed Zombies gives no prompt, beside another described attack trigger
// either.
func TestDecayedAttackTriggersDoNotAsk(t *testing.T) {
	for _, dragon := range []bool{false, true} {
		b := e8489New(t, 0)
		attackers := effectstest.PushTokens(b.g, b.me.ID, game.Card{Name: "Zombie", TypeLine: "Token Creature — Zombie",
			Power: 2, Toughness: 2, Colors: []string{"B"}, Keywords: []string{game.KeywordDecayed}}, 5)
		if dragon {
			attackers = append(attackers, b.goldspan())
		}
		if c := b.attack(t, nil, attackers...); c != nil {
			t.Fatalf("dragon=%v: asked for an order: %q", dragon, c.TriggerOrderWhy)
		}
		b.settle(t)
		if got := len(b.g.DelayedTriggers); got != 5 {
			t.Errorf("dragon=%v: %d sacrifices scheduled, want 5", dragon, got)
		}
	}
}

// A trigger the check can't describe still asks beside them.
func TestDecayedAttackTriggerBesideAnUndescribedTriggerStillAsks(t *testing.T) {
	b := e8489New(t, 0)
	zombie := b.push("Zombie", "Creature — Zombie", "", 2, 2, game.KeywordDecayed)
	mine := b.push("Plain Legend", "Legendary Creature — Bear", "", 2, 2)
	if c := b.attack(t, []uuid.UUID{mine}, zombie, b.satya()); c == nil {
		t.Fatal("no prompt beside a copy the check refuses")
	}
}
