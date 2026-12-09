package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ham_sandwich_test.go — S11-05 (#6479): a "may" inside a mana ability, and
// "whenever you untap another non-Food permanent outside of your untap step,
// mill one or more cards, or one or more creatures you control enter".

const (
	hamSandwichOracle = "b4663692-439d-4eb8-9992-9816fd8c03e3"
	voltaicKeyOracle  = "09aeea91-b1dc-443f-a509-4758f052c0a7"
)

func TestHamSandwichIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(hamSandwichOracle)
	if !ok {
		t.Fatal("Ham Sandwich is not registered")
	}
	if spec.Name != "Ham Sandwich" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

func hsGame(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	ham := effectstest.PushCatalogPermanent(g, me.ID, "Ham Sandwich", "Artifact — Food", hamSandwichOracle, false)
	return g, me, ham
}

func hsCard(t *testing.T, g *game.Game, id uuid.UUID) game.Card {
	t.Helper()
	c, ok := effectstest.BattlefieldCard(g, id)
	if !ok {
		t.Fatalf("%s is not on the battlefield", id)
	}
	return c
}

func hsSetTapped(g *game.Game, id uuid.UUID) {
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
}

func hsSetCounters(g *game.Game, id uuid.UUID, counters map[string]int) {
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].Counters = counters
			}
		}
	})
}

func hsRemovePrompt(g *game.Game) *game.PendingChoice {
	var out *game.PendingChoice
	g.WithWriteLock(func() {
		for _, c := range g.PendingChoices {
			if c != nil && c.PickThen == "choose-cards/s82-gap11-k005-ham-sandwich-remove-counter" {
				cp := *c
				out = &cp
			}
		}
	})
	return out
}

// The mana ability adds the mana, deals 1 damage to each opponent, and
// asks whether to remove a counter; the answer is a restore point, and a
// permanent with two kinds asks which.
func TestHamSandwichManaAbilityDamagesAndMayRemoveACounter(t *testing.T) {
	g, me, ham := hsGame(t)
	bear := effectstest.B12Creature(g, me.ID, "Counter Bear", "Creature — Bear", 2, 2)
	hsSetCounters(g, bear, map[string]int{"+1/+1": 2, "stun": 1})
	lives := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		lives[p.ID] = p.Life
	}
	pool := me.ManaPool.Total()
	if err := g.ActivateManaAbility(me.ID, ham, 0, game.ManaAbilityParams{Colors: []string{"G"}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if me.ManaPool.Total() != pool+1 {
		t.Errorf("pool %d, want %d", me.ManaPool.Total(), pool+1)
	}
	for _, p := range g.Seats {
		want := lives[p.ID] - 1
		if p.ID == me.ID {
			want = lives[p.ID]
		}
		if p.Life != want {
			t.Errorf("%s at %d, want %d", p.Name, p.Life, want)
		}
	}
	c := hsRemovePrompt(g)
	if c == nil || c.Chooser != me.ID || c.ChooseMin != 0 || len(c.ChooseCards) != 1 || c.ChooseCards[0] != bear {
		t.Fatalf("no may-remove-a-counter question over the Bear: %+v", c)
	}
	restored := effectstest.RestoreRoundTrip(t, g, true)
	if hsRemovePrompt(restored) == nil {
		t.Fatal("the restored table lost the question")
	}
	effectstest.AnswerChooseCards(t, g, me.ID, bear)
	pick := effectstest.LatestOptionPickFor(g, me.ID)
	if pick == nil || len(pick.PickOptions) != 2 {
		t.Fatalf("no counter-kind question: %+v", pick)
	}
	idx := -1
	for i, o := range pick.PickOptions {
		if o.Label == "stun" {
			idx = i
		}
	}
	effectstest.AnswerOptionPick(t, g, me.ID, idx)
	if got := hsCard(t, g, bear).Counters; got["stun"] != 0 || got["+1/+1"] != 2 {
		t.Errorf("counters %v, want the stun counter removed", got)
	}
}

// Declining removes nothing; with no counters nothing is asked.
func TestHamSandwichMayIsDeclinableAndSkippedWithNoCounters(t *testing.T) {
	g, me, ham := hsGame(t)
	if err := g.ActivateManaAbility(me.ID, ham, 0, game.ManaAbilityParams{Colors: []string{"R"}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if hsRemovePrompt(g) != nil {
		t.Fatal("asked with no counters anywhere")
	}

	g2, me2, ham2 := hsGame(t)
	bear := effectstest.B12Creature(g2, me2.ID, "Counter Bear", "Creature — Bear", 2, 2)
	hsSetCounters(g2, bear, map[string]int{"+1/+1": 1})
	if err := g2.ActivateManaAbility(me2.ID, ham2, 0, game.ManaAbilityParams{Colors: []string{"R"}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.AnswerChooseCards(t, g2, me2.ID)
	if got := hsCard(t, g2, bear).Counters["+1/+1"]; got != 1 {
		t.Errorf("%d counters, want 1 after declining", got)
	}
}

// You untapping another non-Food permanent with an effect (Voltaic Key)
// untaps Ham Sandwich; an opponent's untap of your permanent does not.
func TestHamSandwichUntapsWhenYouUntapAnotherPermanent(t *testing.T) {
	g, me, ham := hsGame(t)
	key := effectstest.PushCatalogPermanent(g, me.ID, "Voltaic Key", "Artifact", voltaicKeyOracle, false)
	rock := effectstest.PushCatalogPermanent(g, me.ID, "Rock", "Artifact", "", false)
	hsSetTapped(g, ham)
	hsSetTapped(g, rock)
	effectstest.FloatMana(t, g, me, "{C}")
	if err := g.ActivateCatalogAbility(me.ID, key, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: rock}}}); err != nil {
		t.Fatalf("activate Voltaic Key: %v", err)
	}
	for i := 0; i < 4 && (len(g.StackMeta) > 0 || len(g.PendingTriggers) > 0); i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if hsCard(t, g, rock).Tapped {
		t.Fatal("Voltaic Key did not untap the rock")
	}
	if hsCard(t, g, ham).Tapped {
		t.Error("Ham Sandwich did not untap")
	}

	// An opponent's Voltaic Key untapping my rock: I did not untap it.
	g2, me2, ham2 := hsGame(t)
	opp := effectstest.OpponentOf(g2)
	theirKey := effectstest.PushCatalogPermanent(g2, opp.ID, "Voltaic Key", "Artifact", voltaicKeyOracle, false)
	rock2 := effectstest.PushCatalogPermanent(g2, me2.ID, "Rock", "Artifact", "", false)
	hsSetTapped(g2, ham2)
	hsSetTapped(g2, rock2)
	g2.WithWriteLock(func() {
		if err := g2.UntapTargetForEffectBy(rock2, opp.ID); err != nil {
			t.Fatalf("untap: %v", err)
		}
	})
	_ = theirKey
	for i := 0; i < 3 && (len(g2.StackMeta) > 0 || len(g2.PendingTriggers) > 0); i++ {
		effectstest.PassPriorityAroundTable(t, g2)
	}
	if !hsCard(t, g2, ham2).Tapped {
		t.Error("Ham Sandwich untapped when an opponent untapped my permanent")
	}
}

// Untapping another Food does nothing; your untap step does nothing.
func TestHamSandwichIgnoresFoodAndYourUntapStep(t *testing.T) {
	g, me, ham := hsGame(t)
	food := effectstest.PushCatalogPermanent(g, me.ID, "Other Food", "Artifact — Food", "", false)
	hsSetTapped(g, ham)
	hsSetTapped(g, food)
	g.WithWriteLock(func() {
		if err := g.UntapTargetForEffectBy(food, me.ID); err != nil {
			t.Fatalf("untap: %v", err)
		}
	})
	if n := effectstest.TriggersOnStackFrom(g, ham) + len(g.PendingTriggers); n != 0 {
		t.Errorf("%d triggers for untapping a Food", n)
	}

	// My next untap step untaps a tapped rock and the Ham: no trigger.
	g2, me2, ham2 := hsGame(t)
	rock := effectstest.PushCatalogPermanent(g2, me2.ID, "Rock", "Artifact", "", false)
	hsSetTapped(g2, rock)
	hsSetTapped(g2, ham2)
	seat := g2.Turn.ActiveSeat
	from := len(g2.Events)
	effectstest.AdvanceToUpkeepOfSeat(t, g2, seat)
	untapped := false
	g2.WithWriteLock(func() {
		for _, ev := range g2.Events[from:] {
			if ev.Kind == game.EventUntapCard && ev.CardID == rock {
				untapped = true
				if ev.UntappedBy != me2.ID {
					t.Errorf("the untap step's untap names %v, want the controller", ev.UntappedBy)
				}
			}
		}
	})
	if !untapped {
		t.Fatal("the untap step did not untap the rock")
	}
	if n := effectstest.TriggersOnStackFrom(g2, ham2); n != 0 {
		t.Errorf("%d Ham Sandwich triggers from my untap step", n)
	}
}

// Milling one or more cards, or one or more creatures entering under your
// control, untaps it once per batch.
func TestHamSandwichUntapsOnMillAndOnCreaturesEntering(t *testing.T) {
	g, me, ham := hsGame(t)
	hsSetTapped(g, ham)
	g.WithWriteLock(func() {
		if err := g.MillNForEffect(me.ID, 3); err != nil {
			t.Fatalf("mill: %v", err)
		}
	})
	if n := effectstest.TriggersOnStackFrom(g, ham) + len(g.PendingTriggers); n != 1 {
		t.Fatalf("%d triggers for milling three cards, want 1", n)
	}
	for i := 0; i < 3 && (len(g.StackMeta) > 0 || len(g.PendingTriggers) > 0); i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if hsCard(t, g, ham).Tapped {
		t.Error("Ham Sandwich did not untap after a mill")
	}

	hsSetTapped(g, ham)
	g.WithWriteLock(func() {
		bear := game.Card{Name: "Bear", TypeLine: "Token Creature — Bear", Power: 2, Toughness: 2}
		if err := g.CreateTokenForEffect(me.ID, bear, 2); err != nil {
			t.Fatalf("create: %v", err)
		}
	})
	if n := effectstest.TriggersOnStackFrom(g, ham) + len(g.PendingTriggers); n != 1 {
		t.Fatalf("%d triggers for two creatures entering together, want 1", n)
	}
	for i := 0; i < 3 && (len(g.StackMeta) > 0 || len(g.PendingTriggers) > 0); i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if hsCard(t, g, ham).Tapped {
		t.Error("Ham Sandwich did not untap after creatures entered")
	}
}
