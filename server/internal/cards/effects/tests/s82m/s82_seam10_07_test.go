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
	s1007Pippa  = "10d52b6f-8845-4d79-a2db-11456915a177"
	s1007Saga   = "f4226b45-88c5-429f-bec1-6fbee6ef7c55"
	s1007Bookie = "5160e929-48ea-4620-be54-20ea7b6fc964"
	s1007Pokey  = "146fe477-129f-42af-825d-6e524089fd5a"
)

// The j008 cards built: Full, no caveats.
func TestS1007BatchCardsAreRegisteredFull(t *testing.T) {
	for _, id := range []string{s1007Bookie, s1007Pokey} {
		spec, ok := effects.Lookup(id)
		if !ok {
			t.Errorf("%s is not registered", id)
			continue
		}
		if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// What the test tails heard: an uncalled flip's faces and a roll's results.
var (
	s1007Faces []bool
	s1007Rolls []int
)

var (
	s1007FacesTail = effects.CoinFacesTail("test/s10-07-faces", func(_ *effects.Context, faces []bool, _ game.TailOutcome) error {
		s1007Faces = append([]bool(nil), faces...)
		return nil
	})
	s1007RollsTail = effects.CardTail("test/s10-07-rolls", func(_ *effects.Context, o game.TailOutcome) error {
		s1007Rolls = nil
		for i := range o.Rolls {
			s1007Rolls = append(s1007Rolls, effects.DiceResultAt(o, i))
		}
		return nil
	})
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

// s1007Flip has who flip n uncalled coins through the door that can wait.
func s1007Flip(t *testing.T, g *game.Game, who uuid.UUID, n int) {
	t.Helper()
	s1007Faces = nil
	g.WithWriteLock(func() {
		err := g.FlipCoinsThenForEffect(game.UncalledFlip{Player: who, Prefer: effects.HeadsWanted(n),
			Then: game.KeyedTail{Ref: s1007FacesTail, Player: who}})
		if err != nil {
			t.Fatalf("flip: %v", err)
		}
	})
}

// Goblin Bookie rerolls any player's die for {R} and {T}.
func TestS1007BookieRerollsAnyDie(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, them := g.Seats[0], g.Seats[1]
	bookie := effectstest.PushCatalogPermanent(g, me.ID, "Goblin Bookie", "Creature — Goblin", s1007Bookie, false)
	s1007Mana(g, me, "R")
	from := len(g.Events)
	s1007Roll(t, g, them.ID, 6, 1)
	c := s1007Prompt(g, "dice/modify")
	if c == nil || c.Chooser != me.ID || len(c.PickOptions) != 2 || !strings.Contains(c.PickOptions[1].Label, "reroll") || c.PickOptions[1].ManaCost != "{R}" {
		t.Fatalf("prompt %+v, want one reroll for {R}", c)
	}
	s1007Answer(t, g, c, 1)
	if c := s1007Prompt(g, "dice/modify"); c != nil {
		t.Fatalf("offered again once tapped: %+v", c.PickOptions)
	}
	if !s1007Tapped(t, g, bookie) {
		t.Error("Goblin Bookie was not tapped")
	}
	if rolls := s1007Events(g, from, game.EventRollDie); len(rolls) != 1 {
		t.Errorf("announced %+v, want one die", rolls)
	}
	// Tapped, it reflips nothing either.
	s1007Mana(g, me, "R")
	s1007Flip(t, g, them.ID, 1)
	if c := s1007Prompt(g, "coin/reflip"); c != nil {
		t.Fatalf("a tapped Bookie was offered a reflip: %+v", c.PickOptions)
	}
}

// Goblin Bookie reflips any player's uncalled coin: the coin is announced
// once, with its final face, and the rest of the effect is told it.
func TestS1007BookieReflipsAnUncalledCoin(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, them := g.Seats[0], g.Seats[1]
	bookie := effectstest.PushCatalogPermanent(g, me.ID, "Goblin Bookie", "Creature — Goblin", s1007Bookie, false)
	// Without {R} the flip runs straight through.
	s1007Flip(t, g, them.ID, 2)
	if c := s1007Prompt(g, "coin/reflip"); c != nil || len(s1007Faces) != 2 {
		t.Fatalf("prompt %+v, faces %v: want no question and two faces", c, s1007Faces)
	}
	s1007Mana(g, me, "R")
	from := len(g.Events)
	s1007Flip(t, g, them.ID, 2)
	c := s1007Prompt(g, "coin/reflip")
	if c == nil || c.Chooser != me.ID || len(c.PickOptions) != 3 || c.PickOptions[1].ManaCost != "{R}" {
		t.Fatalf("prompt %+v, want a reflip of either coin for {R}", c)
	}
	if s1007Faces != nil || len(s1007Events(g, from, game.EventFlipCoin)) != 0 {
		t.Fatal("the flip finished before the window closed")
	}
	// A restore point holds the paused flip.
	restored := effectstest.RestoreRoundTrip(t, g, true)
	rc := s1007Prompt(restored, "coin/reflip")
	if rc == nil {
		t.Fatal("the reflip question did not survive a restore")
	}
	s1007Answer(t, restored, rc, 2)
	flips := s1007Events(restored, from, game.EventFlipCoin)
	if len(flips) != 2 || len(s1007Faces) != 2 {
		t.Fatalf("flips %+v, faces %v: want two coins announced once", flips, s1007Faces)
	}
	for i, ev := range flips {
		if (ev.Label == "heads") != s1007Faces[i] {
			t.Errorf("coin %d announced %s, tail told %v", i, ev.Label, s1007Faces[i])
		}
	}
	if mods := s1007Events(restored, from, game.EventDieModified); len(mods) != 1 || mods[0].Label != "Goblin Bookie" {
		t.Errorf("modified %+v, want one reflip by the Bookie", mods)
	}
	if !s1007Tapped(t, restored, bookie) {
		t.Error("Goblin Bookie was not tapped")
	}
}

// Goblin Bookie reflips a called coin: the reflip is drawn again and the
// call's continuation sees the final result.
func TestS1007BookieReflipsACalledCoin(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Goblin Bookie", "Creature — Goblin", s1007Bookie, false)
	saga := effectstest.PushCatalogPermanent(g, me.ID, "Saga of Krark Losing His Thumb", "Enchantment — Saga", s1007Saga, false)
	s1007Mana(g, me, "R")
	g.WithWriteLock(func() {
		if err := g.AddCounterByForEffect(me.ID, saga, game.CounterLore, 1); err != nil {
			t.Fatalf("lore: %v", err)
		}
	})
	c := s1007CoinCall(g, me.ID)
	if c == nil {
		t.Fatal("no Flip Ahead call")
	}
	from := len(g.Events)
	if err := g.ResolveCoinCall(c.ID, me.ID, "heads"); err != nil {
		t.Fatalf("call: %v", err)
	}
	r := s1007Prompt(g, "coin/reflip")
	if r == nil || len(r.PickOptions) != 2 {
		t.Fatalf("prompt %+v, want the Bookie's reflip", r)
	}
	s1007Answer(t, g, r, 1)
	flips := s1007Events(g, from, game.EventFlipCoin)
	if len(flips) != 1 || flips[0].Call != "heads" {
		t.Fatalf("flips %+v, want one called coin", flips)
	}
	want := 0
	if flips[0].Won {
		want = 1
	}
	if n := s1007Lore(g, saga); n != want {
		t.Fatalf("lore %d after a coin won=%v, want %d", n, flips[0].Won, want)
	}
}

// Pokey: a coin its controller would flip may be a d20 instead, announced
// as a die (and rerollable), 11 or more heads; a called coin is won when the
// face is the call.
func TestS1007PokeyRollsADieForACoin(t *testing.T) {
	sawWin, sawLoss := false, false
	for i := 0; i < 30 && !(sawWin && sawLoss); i++ {
		g := effectstest.InMainPhase(t)
		me := g.Seats[0]
		effectstest.PushCatalogPermanent(g, me.ID, "Pokey, the Scallywagg", "Legendary Creature — Brushwagg Pirate", s1007Pokey, false)
		saga := effectstest.PushCatalogPermanent(g, me.ID, "Saga of Krark Losing His Thumb", "Enchantment — Saga", s1007Saga, false)
		g.WithWriteLock(func() {
			if err := g.AddCounterByForEffect(me.ID, saga, game.CounterLore, 1); err != nil {
				t.Fatalf("lore: %v", err)
			}
		})
		c := s1007CoinCall(g, me.ID)
		if c == nil {
			t.Fatal("no Flip Ahead call")
		}
		from := len(g.Events)
		if err := g.ResolveCoinCall(c.ID, me.ID, "heads"); err != nil {
			t.Fatalf("call: %v", err)
		}
		q := s1007Prompt(g, "coin/pokey-roll")
		if q == nil || q.Chooser != me.ID || len(q.PickOptions) != 2 {
			t.Fatalf("prompt %+v, want Pokey's d20 question", q)
		}
		s1007Answer(t, g, q, 1)
		rolls := s1007Events(g, from, game.EventRollDie)
		if len(rolls) != 1 || rolls[0].Sides != 20 {
			t.Fatalf("rolled %+v, want one d20", rolls)
		}
		if flips := s1007Events(g, from, game.EventFlipCoin); len(flips) != 0 {
			t.Fatalf("a d20 announced as a flip: %+v", flips)
		}
		heads := rolls[0].RollResult() >= 11
		if heads {
			sawWin = true
			if n := s1007Lore(g, saga); n != 1 {
				t.Fatalf("a %d is heads, the call: lore %d, want 1", rolls[0].RollResult(), n)
			}
		} else {
			sawLoss = true
			if n := s1007Lore(g, saga); n != 0 {
				t.Fatalf("a %d is tails: lore %d, want 0", rolls[0].RollResult(), n)
			}
		}
	}
	if !sawWin || !sawLoss {
		t.Fatalf("won %v, lost %v: want both", sawWin, sawLoss)
	}
	// Declined, the coin is flipped as usual.
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Pokey, the Scallywagg", "Legendary Creature — Brushwagg Pirate", s1007Pokey, false)
	from := len(g.Events)
	s1007Flip(t, g, me.ID, 1)
	q := s1007Prompt(g, "coin/pokey-roll")
	if q == nil {
		t.Fatal("no Pokey question on an uncalled flip")
	}
	s1007Answer(t, g, q, 0)
	if flips := s1007Events(g, from, game.EventFlipCoin); len(flips) != 1 || len(s1007Faces) != 1 {
		t.Fatalf("flips %+v, faces %v: want one coin", flips, s1007Faces)
	}
	// An opponent's flip is not Pokey's business.
	s1007Flip(t, g, g.Seats[1].ID, 1)
	if q := s1007Prompt(g, "coin/pokey-roll"); q != nil {
		t.Fatalf("asked about an opponent's coin: %+v", q)
	}
}

// Pokey: a d20 its controller would roll may be a coin instead: announced
// as a flip, never a die, and its result is 1 or 20. Other dice are left
// alone, and so is a d20 an opponent rolls.
func TestS1007PokeyFlipsACoinForAD20(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, them := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Pokey, the Scallywagg", "Legendary Creature — Brushwagg Pirate", s1007Pokey, false)
	roll := func(who uuid.UUID, sides, n int) {
		s1007Rolls = nil
		g.WithWriteLock(func() {
			if err := g.RollDiceThenForEffect(game.DiceRoll{Player: who, Sides: sides, N: n, Then: game.KeyedTail{Ref: s1007RollsTail, Player: who}}); err != nil {
				t.Fatalf("roll: %v", err)
			}
		})
	}
	roll(me.ID, 6, 1)
	if q := s1007Prompt(g, "dice/pokey-flip"); q != nil || len(s1007Rolls) != 1 {
		t.Fatalf("asked about a d6: %+v", q)
	}
	roll(them.ID, 20, 1)
	if q := s1007Prompt(g, "dice/pokey-flip"); q != nil || len(s1007Rolls) != 1 {
		t.Fatalf("asked about an opponent's d20: %+v", q)
	}
	from := len(g.Events)
	roll(me.ID, 20, 2)
	q := s1007Prompt(g, "dice/pokey-flip")
	if q == nil || q.Chooser != me.ID || len(q.PickOptions) != 3 {
		t.Fatalf("prompt %+v, want 0, 1 or 2 of the d20s", q)
	}
	s1007Answer(t, g, q, 1)
	flips := s1007Events(g, from, game.EventFlipCoin)
	rolls := s1007Events(g, from, game.EventRollDie)
	if len(flips) != 1 || len(rolls) != 1 || len(s1007Rolls) != 2 {
		t.Fatalf("flips %+v, rolls %+v, results %v: want one coin and one die", flips, rolls, s1007Rolls)
	}
	want := 1
	if flips[0].Label == "heads" {
		want = 20
	}
	if s1007Rolls[0] != want || s1007Rolls[1] != rolls[0].RollResult() {
		t.Fatalf("results %v, want [%d %d]", s1007Rolls, want, rolls[0].RollResult())
	}
}
