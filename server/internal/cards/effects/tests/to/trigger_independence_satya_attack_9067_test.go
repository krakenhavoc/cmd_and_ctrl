package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_satya_attack_9067_test.go — #9067: Satya, Aetherflux Genius says
// nothing about what its token attacks, so its controller chooses as the
// trigger resolves (CR 508.4). The trigger-order rows of #8489 still hold
// with that choice made, and a batch that could change it asks.

func (b *e8489Board) planeswalker(controller uuid.UUID) uuid.UUID {
	id := effectstest.M3cb1Push(b.g, controller, game.Card{Name: "Teferi", TypeLine: "Legendary Planeswalker — Teferi"})
	b.g.WithWriteLock(func() {
		for i := range b.g.Battlefield.Cards {
			if c := &b.g.Battlefield.Cards[i]; c.InstanceID == id {
				c.Counters = map[string]int{game.CounterLoyalty: 4}
			}
		}
	})
	return id
}

func TestSatyasTokenAttacksWhatItsControllerChooses(t *testing.T) {
	for _, tc := range []struct {
		name   string
		skip   int
		target func(b *e8489Board) uuid.UUID
	}{
		{"the player Satya attacks", 0, func(b *e8489Board) uuid.UUID { return b.opp.ID }},
		{"another player", 1, func(b *e8489Board) uuid.UUID { return b.others()[0] }},
		{"the last player", 2, func(b *e8489Board) uuid.UUID { return b.others()[1] }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := e8489New(t, 0)
			b.planeswalker(b.opp.ID)
			if c := b.attack(t, []uuid.UUID{b.push("Mine", "Creature — Bear", "", 2, 2)}, b.satya()); c != nil {
				t.Fatalf("one trigger asked for an order: %q", c.TriggerOrderWhy)
			}
			effectstest.PassPriorityAroundTable(t, b.g)
			if got := effectstest.EnergyOf(b.me); got != 0 {
				t.Errorf("energy %d before the token is made, want 0", got)
			}
			effectstest.SendTokensAt(t, b.g, b.me.ID, tc.skip)
			copies := effectstest.S46Tokens(b.g, b.me.ID, "Mine")
			if want := tc.target(b); len(copies) != 1 || !copies[0].Tapped || copies[0].AttackingTarget != want {
				t.Errorf("copies %+v, want one, tapped and attacking %s", copies, want)
			}
			if got := effectstest.EnergyOf(b.me); got != 2 {
				t.Errorf("energy %d, want 2", got)
			}
			if n := len(b.g.DelayedTriggers); n != 1 {
				t.Errorf("%d delayed triggers, want the end-step sacrifice", n)
			}
		})
	}
}

// Declining every player leaves the planeswalker, the last thing offered.
func TestSatyasTokenCanAttackAPlaneswalker(t *testing.T) {
	b := e8489New(t, 0)
	walker := b.planeswalker(b.opp.ID)
	b.attack(t, []uuid.UUID{b.push("Mine", "Creature — Bear", "", 2, 2)}, b.satya())
	effectstest.PassPriorityAroundTable(t, b.g)
	for i := 0; i < 3; i++ {
		ask := effectstest.PayAmountPrompt(b.g, b.me.ID)
		if ask == nil {
			t.Fatalf("question %d was not asked", i+1)
		}
		if err := b.g.ResolvePayAmount(ask.ID, b.me.ID, 0); err != nil {
			t.Fatal(err)
		}
	}
	if copies := effectstest.S46Tokens(b.g, b.me.ID, "Mine"); len(copies) != 1 || copies[0].AttackingTarget != walker {
		t.Errorf("copies %+v, want one attacking the planeswalker", copies)
	}
}

// others are the opponents Satya doesn't attack, in seat order.
func (b *e8489Board) others() (out []uuid.UUID) {
	for _, ref := range b.g.AttackTargetsForEffect(b.me.ID) {
		if ref.Kind == game.AttackTargetPlayer && ref.ID != b.opp.ID {
			out = append(out, ref.ID)
		}
	}
	return out
}

// Both orders of Satya beside Goldspan's Treasure offer the same choice and
// end alike, so the skip of #8489 is still right.
func TestSatyaBesideATreasureEndsAlikeInBothOrders(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		b := e8489New(t, 0)
		b.me.TriggerOrder = game.TriggerOrderAlways
		dragon := b.goldspan()
		c := b.attack(t, []uuid.UUID{dragon}, b.satya(), dragon)
		if c == nil {
			t.Fatal("no order prompt with the setting on always")
		}
		order := append([]uuid.UUID(nil), c.TriggerOrderIDs...)
		if reverse {
			order[0], order[1] = order[1], order[0]
		}
		if err := b.g.ResolveTriggerOrder(c.ID, b.me.ID, order); err != nil {
			t.Fatal(err)
		}
		// The question stays open after the trigger has left the stack.
		for i := 0; i < 8 && (len(b.g.PendingChoices) > 0 || !effectstest.StackFullyEmpty(b.g)); i++ {
			if effectstest.PayAmountPrompt(b.g, b.me.ID) != nil {
				effectstest.SendTokensAt(t, b.g, b.me.ID, 1)
				continue
			}
			effectstest.PassPriorityAroundTable(t, b.g)
		}
		copies := effectstest.S46Tokens(b.g, b.me.ID, "Goldspan Dragon")
		if len(copies) != 1 || copies[0].AttackingTarget != b.others()[0] || b.treasures() != 1 || effectstest.EnergyOf(b.me) != 2 {
			t.Errorf("reverse=%v: copies %+v, %d Treasures, %d energy", reverse, copies, b.treasures(), effectstest.EnergyOf(b.me))
		}
	}
}

// The choice is made as Satya's trigger resolves, so a card drawn first
// could change it.
func TestSatyasChoiceBesideADrawAsks(t *testing.T) {
	b := e8489New(t, 0)
	b.planeswalker(b.me.ID)
	mine := b.push("Mine", "Creature — Bear", "", 2, 2)
	historian := b.push("Historian of Zhalfir", "Creature — Human Wizard", "87e9065d-814a-47fa-9e92-19fb6fd6d78c", 3, 3)
	c := b.attack(t, []uuid.UUID{mine}, b.satya(), historian)
	if c == nil {
		t.Fatal("Satya's choice beside a draw did not ask")
	}
	if want := "Satya's pick is made as it resolves"; !strings.Contains(c.TriggerOrderWhy, want) {
		t.Errorf("asked because %q, want %q", c.TriggerOrderWhy, want)
	}
}
