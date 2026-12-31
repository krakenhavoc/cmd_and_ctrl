package teststo

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_extort_copy_10333_test.go — #10333 (trig200, seed
// 200305 T9–12): once Ondu Spiritdancer made a token copy of Life
// Insurance, every spell its controller cast asked for the order of the
// two extorts, "The game can't yet compare Life Insurance's trigger with
// the others". The extort row is now source-blind (effects.sourceBlindStep:
// a MayPay of the controller's mana whose paid step is the drain), so the
// two copies of it are one offer queued twice (ADR 0018's #1968
// amendment) and don't ask, whatever the board does to the payment.

// t10333Table puts Life Insurance and a token copy of it under me, and
// the named permanents beside them.
func t10333Table(t *testing.T, cards ...[2]string) (*game.Game, *game.Player) {
	t.Helper()
	g, me := t8680Table(t, append([][2]string{t8680LifeInsurance}, cards...)...)
	id := g.Battlefield.Cards[0].InstanceID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Life Insurance" {
			id = c.InstanceID
		}
	}
	g.WithWriteLock(func() {
		if err := (effects.CreateTokenCopy{Controller: me.ID, Copy: id, N: 1}).Apply(effects.NewContext(g, nil)); err != nil {
			t.Fatalf("CreateTokenCopy: %v", err)
		}
	})
	copies := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Life Insurance" && c.IsToken() {
			copies++
		}
	}
	if copies != 1 {
		t.Fatalf("%d token copies of Life Insurance, want 1", copies)
	}
	return g, me
}

func TestExtortBesideItsTokenCopysExtortDoesNotAsk(t *testing.T) {
	g, me := t10333Table(t)
	if c := t8680CastFirstPrompt(t, g, me); c != nil {
		t.Fatalf("the batch asked: %q", c.TriggerOrderWhy)
	}
}

// Badgermole Cub's triggered mana ability makes the payment one the check
// can't describe (addMayPayManaLocked), which is what the audit's board
// had. Two copies of one offer still commute.
func TestExtortBesideItsTokenCopyDoesNotAskBesideAManaTrigger(t *testing.T) {
	g, me := t10333Table(t, [2]string{"Badgermole Cub", "Creature — Badger Mole"})
	if c := t8680CastFirstPrompt(t, g, me); c != nil {
		t.Fatalf("the batch asked: %q", c.TriggerOrderWhy)
	}
}

// A third trigger that draws makes the batch more than copies of one
// ability: resolved first, the draw shows the payer a card before either
// offer, so the order shows and it asks, for that reason.
func TestExtortAndItsCopyStillAskBesideADraw(t *testing.T) {
	g, me := t10333Table(t, t8680Archmage)
	c := t8680CastFirstPrompt(t, g, me)
	if c == nil {
		t.Fatal("no prompt beside Archmage of Runes, want one")
	}
	if strings.Contains(c.TriggerOrderWhy, "can't yet compare") {
		t.Errorf("asked because a row is undescribed: %q", c.TriggerOrderWhy)
	}
}

// The registry reads the extort row as source-blind, and a may-pay whose
// payment isn't the controller's own mana is not.
func TestExtortRowIsSourceBlind(t *testing.T) {
	ex := effects.Extort("Life Insurance")
	if !effects.SourceBlindRow(ex) {
		t.Error("extort is not source-blind")
	}
	other := ex
	other.Effect = effects.Do(effects.MayPay{Cost: "{W/B}", LifeCost: 1, Then: effects.ExtortDrain})
	if effects.SourceBlindRow(other) {
		t.Error("a may-pay with a life cost is source-blind")
	}
}
