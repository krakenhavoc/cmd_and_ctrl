package testss82m

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam10_07_test.go — S10-07's cards (#6479, gap10 batch j008 and the
// Q27 cards Pippa, Duchess of Dice and Saga of Krark Losing His Thumb).
// Every roll and flip goes through the engine's door and every answer
// through the prompt a player would see.

const (
	s1007Pippa = "10d52b6f-8845-4d79-a2db-11456915a177"
	s1007Saga  = "f4226b45-88c5-429f-bec1-6fbee6ef7c55"
)

// s1007Q27 lists the Q27 cards: built on their reading, named in's one caveat.
func TestS1007Q27CardsAreFullWithTheirReading(t *testing.T) {
	for _, id := range []string{s1007Pippa, s1007Saga} {
		spec, ok := effects.Lookup(id)
		if !ok {
			t.Errorf("%s is not registered", id)
			continue
		}
		if spec.Completeness != effects.CompletenessFull || !spec.CaveatIsReading || len(spec.Caveats) != 1 {
			t.Errorf("%s: completeness %s, caveats %v; want the Q27 reading as its one caveat", spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func s1007Mana(g *game.Game, p *game.Player, colors ...string) {
	g.WithWriteLock(func() {
		for _, c := range colors {
			p.ManaPool.AddMana(game.ManaToken{Color: c})
		}
	})
}

// s1007Prompt is the open option pick whose key starts with prefix, or nil.
func s1007Prompt(g *game.Game, prefix string) *game.PendingChoice {
	var out *game.PendingChoice
	g.ReadSnapshot(func() {
		for _, c := range g.PendingChoices {
			if c != nil && strings.HasPrefix(c.PickThen, prefix) {
				cp := *c
				out = &cp
			}
		}
	})
	return out
}

func s1007Answer(t *testing.T, g *game.Game, c *game.PendingChoice, i int) {
	t.Helper()
	if err := g.ResolveOptionPick(c.ID, c.Chooser, i); err != nil {
		t.Fatalf("answer %d to %q: %v", i, c.Reason, err)
	}
}

func s1007Roll(t *testing.T, g *game.Game, who uuid.UUID, sides, n int) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.RollDiceThenForEffect(game.DiceRoll{Player: who, Sides: sides, N: n}); err != nil {
			t.Fatalf("roll: %v", err)
		}
	})
}

func s1007Events(g *game.Game, from int, kind game.EventKind) []game.Event {
	var out []game.Event
	g.ReadSnapshot(func() {
		for _, ev := range g.Events[from:] {
			if ev.Kind == kind {
				out = append(out, ev)
			}
		}
	})
	return out
}

func s1007Tapped(t *testing.T, g *game.Game, id uuid.UUID) bool {
	t.Helper()
	c, ok := effects.BattlefieldCardForEffect(g, id)
	if !ok {
		t.Fatalf("%v is not on the battlefield", id)
	}
	return c.Tapped
}

// Pippa's first ability rolls a d6 and makes a green Die token whose power
// and toughness are the result.
func TestS1007PippaMakesADieTheSizeOfTheRoll(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	pippa := effectstest.PushCatalogPermanent(g, me.ID, "Pippa, Duchess of Dice", "Legendary Creature — Human Noble", s1007Pippa, false)
	s1007Mana(g, me, "G", "C", "C")
	from := len(g.Events)
	if err := g.ActivateCatalogAbility(me.ID, pippa, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	rolls := s1007Events(g, from, game.EventRollDie)
	if len(rolls) != 1 || rolls[0].Sides != 6 {
		t.Fatalf("rolled %+v, want one d6", rolls)
	}
	var die *game.Card
	g.ReadSnapshot(func() {
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.Name == "Die" && c.IsToken() {
				cp := *c
				die = &cp
			}
		}
	})
	if die == nil {
		t.Fatal("no Die token")
	}
	want := rolls[0].RollResult()
	if die.Power != want || die.Toughness != want || len(die.Colors) != 1 || die.Colors[0] != "G" || !die.HasSubtype("Die") || die.Controller != me.ID {
		t.Fatalf("Die %+v, want a green %d/%d Die of mine", die, want, want)
	}
}

// Pippa's second ability rerolls any player's die in the modify window for
// {2}{U} and {T}; tapped or summoning-sick, it is not offered.
func TestS1007PippaRerollsAnyDie(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, them := g.Seats[0], g.Seats[1]
	pippa := effectstest.PushCatalogPermanent(g, me.ID, "Pippa, Duchess of Dice", "Legendary Creature — Human Noble", s1007Pippa, false)
	// Without {2}{U} nothing is offered.
	s1007Roll(t, g, them.ID, 20, 1)
	if c := s1007Prompt(g, "dice/modify"); c != nil {
		t.Fatalf("offered with no mana: %+v", c.PickOptions)
	}
	s1007Mana(g, me, "U", "C", "C")
	from := len(g.Events)
	s1007Roll(t, g, them.ID, 20, 1)
	c := s1007Prompt(g, "dice/modify")
	if c == nil || c.Chooser != me.ID || len(c.PickOptions) != 2 || !strings.Contains(c.PickOptions[1].Label, "reroll") || c.PickOptions[1].ManaCost != "{2}{U}" {
		t.Fatalf("prompt %+v, want Pippa's controller offered one reroll for {2}{U}", c)
	}
	s1007Answer(t, g, c, 1)
	if c := s1007Prompt(g, "dice/modify"); c != nil {
		t.Fatalf("offered again once tapped: %+v", c.PickOptions)
	}
	if !s1007Tapped(t, g, pippa) {
		t.Error("Pippa was not tapped")
	}
	if mods := s1007Events(g, from, game.EventDieModified); len(mods) != 1 || mods[0].Label != "Pippa, Duchess of Dice" {
		t.Errorf("modified %+v, want one reroll by Pippa", mods)
	}
	if rolls := s1007Events(g, from, game.EventRollDie); len(rolls) != 1 || rolls[0].Actor != them.ID {
		t.Errorf("announced %+v, want the opponent's one die", rolls)
	}
	// A summoning-sick Pippa can't pay {T} (CR 302.6).
	sick := effectstest.PushCatalogPermanent(g, me.ID, "Pippa, Duchess of Dice", "Legendary Creature — Human Noble", s1007Pippa, true)
	s1007Mana(g, me, "U", "C", "C")
	s1007Roll(t, g, them.ID, 20, 1)
	if c := s1007Prompt(g, "dice/modify"); c != nil {
		t.Fatalf("a summoning-sick Pippa was offered: %+v", c.PickOptions)
	}
	_ = sick
}

// s1007CoinCall is the open coin call of `who`, or nil.
func s1007CoinCall(g *game.Game, who uuid.UUID) *game.PendingChoice {
	var out *game.PendingChoice
	g.ReadSnapshot(func() {
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceCoinCall && c.Chooser == who {
				cp := *c
				out = &cp
			}
		}
	})
	return out
}

// s1007Call answers who's open coin call with heads and reports whether the
// coin was won.
func s1007Call(t *testing.T, g *game.Game, who uuid.UUID) bool {
	t.Helper()
	c := s1007CoinCall(g, who)
	if c == nil {
		t.Fatal("no coin call")
	}
	from := len(g.Events)
	if err := g.ResolveCoinCall(c.ID, who, "heads"); err != nil {
		t.Fatalf("call: %v", err)
	}
	flips := s1007Events(g, from, game.EventFlipCoin)
	if len(flips) != 1 {
		t.Fatalf("flipped %+v, want one coin", flips)
	}
	return flips[0].Won
}

func s1007Lore(g *game.Game, id uuid.UUID) int {
	n := -1
	g.ReadSnapshot(func() { n = effectstest.LoreCountersOn(g, id) })
	return n
}

func s1007Chapters(g *game.Game, from int, saga uuid.UUID) []int {
	var out []int
	for _, ev := range s1007Events(g, from, game.EventSagaChapter) {
		if ev.CardID == saga {
			out = append(out, ev.Amount)
		}
	}
	return out
}

// Flip Ahead: each lore counter its controller would put on it is a coin
// call. Won, the counter goes on and the next chapter triggers; lost, no
// counter, and the current chapter triggers again.
func TestS1007SagaFlipAheadWinsAndLoses(t *testing.T) {
	won, lost := 0, 0
	for i := 0; i < 24 && (won == 0 || lost == 0); i++ {
		g := effectstest.InMainPhase(t)
		me := g.Seats[0]
		saga := effectstest.PushCatalogPermanent(g, me.ID, "Saga of Krark Losing His Thumb", "Enchantment — Saga", s1007Saga, false)
		g.WithWriteLock(func() {
			for j := range g.Battlefield.Cards {
				if c := &g.Battlefield.Cards[j]; c.InstanceID == saga {
					c.Counters = map[string]int{game.CounterLore: 1}
				}
			}
		})
		from := len(g.Events)
		g.WithWriteLock(func() {
			if err := g.AddCounterByForEffect(me.ID, saga, game.CounterLore, 1); err != nil {
				t.Fatalf("lore: %v", err)
			}
		})
		if n := s1007Lore(g, saga); n != 1 {
			t.Fatalf("lore %d before the flip, want 1", n)
		}
		if ch := s1007Chapters(g, from, saga); len(ch) != 0 {
			t.Fatalf("chapters %v before the flip", ch)
		}
		if s1007Call(t, g, me.ID) {
			won++
			if n := s1007Lore(g, saga); n != 2 {
				t.Fatalf("won: lore %d, want 2", n)
			}
			if ch := s1007Chapters(g, from, saga); len(ch) != 1 || ch[0] != 2 {
				t.Fatalf("won: chapters %v, want [2]", ch)
			}
		} else {
			lost++
			if n := s1007Lore(g, saga); n != 1 {
				t.Fatalf("lost: lore %d, want 1", n)
			}
			if ch := s1007Chapters(g, from, saga); len(ch) != 1 || ch[0] != 1 {
				t.Fatalf("lost: chapters %v, want chapter I again", ch)
			}
		}
		if c := s1007CoinCall(g, me.ID); c != nil {
			t.Fatal("a second call for one counter")
		}
	}
	if won == 0 || lost == 0 {
		t.Fatalf("won %d, lost %d: want both", won, lost)
	}
}

// A lore counter another player puts on it is not one "you" would put.
func TestS1007SagaFlipAheadIsOnlyItsController(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, them := g.Seats[0], g.Seats[1]
	saga := effectstest.PushCatalogPermanent(g, me.ID, "Saga of Krark Losing His Thumb", "Enchantment — Saga", s1007Saga, false)
	g.WithWriteLock(func() {
		if err := g.AddCounterByForEffect(them.ID, saga, game.CounterLore, 1); err != nil {
			t.Fatalf("lore: %v", err)
		}
	})
	if n := s1007Lore(g, saga); n != 1 {
		t.Fatalf("lore %d, want 1", n)
	}
	if s1007CoinCall(g, me.ID) != nil {
		t.Fatal("Flip Ahead replaced an opponent's lore counter")
	}
}

// The precombat main phase's lore counter is replaced too: the turn-based
// action does not wait, and the call is asked.
func TestS1007SagaFlipAheadOnTheTurnBasedAction(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	saga := effectstest.PushCatalogPermanent(g, me.ID, "Saga of Krark Losing His Thumb", "Enchantment — Saga", s1007Saga, false)
	g.WithWriteLock(func() {
		for j := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[j]; c.InstanceID == saga {
				c.Counters = map[string]int{game.CounterLore: 1}
			}
		}
	})
	for i := 0; i < 400; i++ {
		if g.Turn.Step == game.StepPrecombatMain && g.Turn.ActiveSeat == 0 && i > 0 {
			break
		}
		if s1007CoinCall(g, me.ID) != nil {
			break
		}
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("advance: %v", err)
		}
	}
	if s1007CoinCall(g, me.ID) == nil {
		t.Fatal("no Flip Ahead call at the precombat main phase")
	}
	if n := s1007Lore(g, saga); n != 1 {
		t.Fatalf("lore %d while the call is open, want 1", n)
	}
	s1007Call(t, g, me.ID)
}

// s1007CardPool is the catalog's card pool, cut to the cards a test names.
type s1007CardPool struct{ cards []game.Card }

func (p s1007CardPool) CatalogCardFacts() []game.CatalogCardFacts {
	out := make([]game.CatalogCardFacts, 0, len(p.cards))
	for _, c := range p.cards {
		out = append(out, game.FactsOfCatalogCard(c))
	}
	return out
}

func (p s1007CardPool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	for _, c := range p.cards {
		if c.OracleID == oracleID {
			return c, true
		}
	}
	return game.Card{}, false
}

// Chapter II makes a token copy of Krark, the Thumbless and of Krark's
// Thumb; chapter III's loser loses a quarter of their life, rounded up.
func TestS1007SagaChaptersTwoAndThree(t *testing.T) {
	prev := game.CatalogCardPool
	game.CatalogCardPool = s1007CardPool{cards: []game.Card{
		{Name: "Krark, the Thumbless", OracleID: "18e421c0-2879-4ad8-b027-397f168dfbc2", TypeLine: "Legendary Creature — Goblin Wizard", ManaCost: "{1}{R}", Colors: []string{"R"}, Power: 2, Toughness: 2},
		{Name: "Krark's Thumb", OracleID: "a97c8482-775c-4f11-9872-25b4f9bfcb1a", TypeLine: "Legendary Artifact", ManaCost: "{2}"},
	}}
	t.Cleanup(func() { game.CatalogCardPool = prev })
	g := effectstest.NewTwoSeatCatalogGame(t)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	me, them := g.Seats[0], g.Seats[1]
	if g.Turn.ActiveSeat != 0 {
		me, them = them, me
	}
	saga := effectstest.PushCatalogPermanent(g, me.ID, "Saga of Krark Losing His Thumb", "Enchantment — Saga", s1007Saga, false)
	g.WithWriteLock(func() {
		for j := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[j]; c.InstanceID == saga {
				c.Counters = map[string]int{game.CounterLore: 1}
			}
		}
	})
	// An opponent's counter is not replaced: chapter II.
	g.WithWriteLock(func() {
		if err := g.AddCounterByForEffect(them.ID, saga, game.CounterLore, 1); err != nil {
			t.Fatalf("lore: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	var krark, thumb int
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.IsToken() && c.Controller == me.ID && c.Name == "Krark, the Thumbless" {
				krark++
			}
			if c.IsToken() && c.Controller == me.ID && c.Name == "Krark's Thumb" {
				thumb++
			}
		}
	})
	if krark != 1 || thumb != 1 {
		t.Fatalf("tokens: %d Krark, %d Thumb; want one of each", krark, thumb)
	}
	g.WithWriteLock(func() {
		me.Life, them.Life = 40, 37
		if err := g.AddCounterByForEffect(them.ID, saga, game.CounterLore, 1); err != nil {
			t.Fatalf("lore: %v", err)
		}
	})
	for i := 0; i < 16 && s1007CoinCall(g, me.ID) == nil; i++ {
		if c := effectstest.LatestPickTarget(g, me.ID); c != nil {
			effectstest.PickPlayer(t, g, me.ID, them.ID)
			continue
		}
		if err := g.PassPriority(); err != nil {
			break
		}
	}
	// Krark's Thumb flips two coins and keeps a won one.
	if s1007Call(t, g, me.ID) {
		if me.Life != 40 || them.Life != 37-10 {
			t.Fatalf("won: life %d/%d, want 40/27", me.Life, them.Life)
		}
	} else if me.Life != 30 || them.Life != 37 {
		t.Fatalf("lost: life %d/%d, want 30/37", me.Life, them.Life)
	}
}
