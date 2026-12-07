package game

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

// dice_modifiers_test.go — #6479 S8-04: the modify window between a die being
// rolled and its result being final (dice_modifiers.go, CR 706.2a, 706.2b).

const diceModOracle = "dice-modifier-oracle-test"

// stubDiceModifiers answers `mods` for every permanent carrying
// diceModOracle (per-test keys "dice-modifier-oracle-test/<n>" answer
// byKey[n]).
func stubDiceModifiers(t *testing.T, byKey map[string][]DiceModifier) {
	t.Helper()
	prev := CatalogDiceModifiers
	t.Cleanup(func() { CatalogDiceModifiers = prev })
	CatalogDiceModifiers = func(key string) []DiceModifier { return byKey[key] }
}

// pushDiceModifier puts a creature with the given subtype and catalog key on
// the battlefield under owner.
func pushDiceModifier(t *testing.T, g *Game, owner *Player, key, subtype string) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	g.WithWriteLock(func() {
		c := NewCard("Modifier "+key, owner.ID)
		c.TypeLine = "Creature — " + subtype
		c.Power, c.Toughness = 1, 1
		c.OracleID = key
		g.Battlefield.PushTop(c)
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == c.InstanceID {
				g.Battlefield.Cards[i].effective = printedEffectiveWith(c)
			}
		}
		id = c.InstanceID
	})
	return id
}

func diceModifyPrompt(g *Game) *PendingChoice {
	var out *PendingChoice
	g.ReadSnapshot(func() {
		for _, c := range g.PendingChoices {
			if c != nil && (c.PickThen == diceModifyKey || c.PickThen == diceModifyMoreKey) {
				cp := *c
				out = &cp
			}
		}
	})
	return out
}

// diceRollEventsFull returns the EventRollDie events emitted since `from`.
func diceRollEventsFull(g *Game, from int) []Event {
	var out []Event
	g.ReadSnapshot(func() {
		for _, ev := range g.Events[from:] {
			if ev.Kind == EventRollDie {
				out = append(out, ev)
			}
		}
	})
	return out
}

// diceTestTail records what a roll's tail was told.
var (
	diceTestTailRef  TailRef
	diceTestTailSeen []TailOutcome
)

func init() {
	diceTestTailRef = RegisterTail("test/dice-modifier-tail", func(_ *Game, o TailOutcome) error {
		diceTestTailSeen = append(diceTestTailSeen, o)
		return nil
	})
}

func rollForModifierTest(t *testing.T, g *Game, r DiceRoll) {
	t.Helper()
	r.Then = KeyedTail{Ref: diceTestTailRef}
	g.WithWriteLock(func() {
		if err := g.RollDiceThenForEffect(r); err != nil {
			t.Fatalf("roll: %v", err)
		}
	})
}

// With no modifier on the battlefield the window asks nothing and the roll is
// the old roll.
func TestDiceModifyWindowAsksNothingWithoutAModifier(t *testing.T) {
	stubDiceModifiers(t, map[string][]DiceModifier{})
	g := newActiveGame(t)
	p := g.Seats[0]
	pushDiceModifier(t, g, p, "unrelated", "Bear")
	from := len(g.Events)
	rollForModifierTest(t, g, DiceRoll{Player: p.ID, Sides: 6, N: 2})
	if diceModifyPrompt(g) != nil {
		t.Fatal("a roll with no modifier asked a question")
	}
	if got := diceRollEventsFull(g, from); len(got) != 2 {
		t.Fatalf("announced %d dice, want 2", len(got))
	}
}

// A reroll: the roller is offered it, the die's first result is never
// announced, and the reroll draws from the roll's own stream.
func TestDiceModifyRerollReplacesTheResult(t *testing.T) {
	stubDiceModifiers(t, map[string][]DiceModifier{diceModOracle: {{Label: "Reroller", Reroll: true}}})
	g := newActiveGame(t)
	p := g.Seats[0]
	pushDiceModifier(t, g, p, diceModOracle, "Bear")
	g.SetRNGKeyForTest(testRNGKey())
	from := len(g.Events)
	diceTestTailSeen = nil
	rollForModifierTest(t, g, DiceRoll{Player: p.ID, Sides: 20, N: 1})
	c := diceModifyPrompt(g)
	if c == nil || c.Chooser != p.ID || len(c.PickOptions) != 2 {
		t.Fatalf("prompt %+v, want the roller's, pass plus one reroll", c)
	}
	if got := diceRollEventsFull(g, from); len(got) != 0 {
		t.Fatalf("a die was announced before its result was final: %+v", got)
	}
	first := c.dice.Rolls[0]
	if err := g.ResolveOptionPick(c.ID, p.ID, 1); err != nil {
		t.Fatalf("reroll: %v", err)
	}
	// The reroll is offered again (nothing limits it); pass.
	c2 := diceModifyPrompt(g)
	if c2 == nil {
		t.Fatal("no second offer after a reroll")
	}
	second := c2.dice.Rolls[0]
	if err := g.ResolveOptionPick(c2.ID, p.ID, 0); err != nil {
		t.Fatalf("pass: %v", err)
	}
	got := diceRollEventsFull(g, from)
	if len(got) != 1 || got[0].Amount != second {
		t.Fatalf("announced %+v, want one die showing %d (first roll was %d)", got, second, first)
	}
	if len(diceTestTailSeen) != 1 || diceTestTailSeen[0].Rolls[0] != second {
		t.Fatalf("tail told %+v, want %d", diceTestTailSeen, second)
	}
	modified := 0
	g.ReadSnapshot(func() {
		for _, ev := range g.Events[from:] {
			if ev.Kind == EventDieModified {
				modified++
			}
		}
	})
	if modified != 1 {
		t.Fatalf("%d EventDieModified, want 1", modified)
	}
}

// A conditional reroll (Clam-I-Am's "a 3 on a six-sided die") reaches only a
// die showing that result, on that kind of die, rolled by its controller.
func TestDiceModifyOffersReadTheCondition(t *testing.T) {
	stubDiceModifiers(t, map[string][]DiceModifier{diceModOracle: {{Label: "Clam", Reroll: true, Sides: 6, Result: 3}}})
	g := newActiveGame(t)
	me, them := g.Seats[0], g.Seats[1]
	pushDiceModifier(t, g, me, diceModOracle, "Clamfolk")
	g.WithWriteLock(func() {
		p := diceRollPause{Roll: DiceRoll{Player: me.ID, Sides: 6, N: 3}, Rolls: []int{3, 4, 3}, Stage: diceStageReroll}
		if got := g.diceOffersLocked(&p, me.ID); len(got) != 2 || got[0].die != 0 || got[1].die != 2 {
			t.Errorf("offers %+v, want dice 1 and 3", got)
		}
		p.Roll.Player = them.ID
		if got := g.diceOffersLocked(&p, me.ID); len(got) != 0 {
			t.Errorf("offered on an opponent's roll: %+v", got)
		}
		p.Roll.Player, p.Roll.Sides = me.ID, 20
		if got := g.diceOffersLocked(&p, me.ID); len(got) != 0 {
			t.Errorf("offered on a d20: %+v", got)
		}
		p.Roll.Sides, p.Roll.Planar = 6, true
		if got := g.diceOffersLocked(&p, me.ID); len(got) != 0 {
			t.Errorf("offered on the planar die (CR 706.7): %+v", got)
		}
		p.Roll.Planar, p.Stage = false, diceStageAdjust
		if got := g.diceOffersLocked(&p, me.ID); len(got) != 0 {
			t.Errorf("a reroll offered in the adjust stage (CR 706.2b): %+v", got)
		}
	})
}

// An increase or decrease paid with life, once each turn: the die is
// announced with its natural result and the change beside it, the tail is
// told the change, the life is paid, and the second roll that turn is not
// offered it.
func TestDiceModifyAdjustPaidWithLifeOncePerTurn(t *testing.T) {
	stubDiceModifiers(t, map[string][]DiceModifier{diceModOracle: {{Label: "Night Shift", Amount: 1, OrDecrease: true, Life: 1, OncePerTurn: true}}})
	g := newActiveGame(t)
	p := g.Seats[0]
	pushDiceModifier(t, g, p, diceModOracle, "Bear")
	life := p.Life
	from := len(g.Events)
	diceTestTailSeen = nil
	rollForModifierTest(t, g, DiceRoll{Player: p.ID, Sides: 6, N: 1, Modifier: 2})
	c := diceModifyPrompt(g)
	if c == nil || len(c.PickOptions) != 3 || c.PickOptions[1].LifeCost != 1 {
		t.Fatalf("prompt %+v, want pass, increase, decrease with a life cost", c)
	}
	natural := c.dice.Rolls[0]
	if err := g.ResolveOptionPick(c.ID, p.ID, 2); err != nil { // decrease
		t.Fatalf("decrease: %v", err)
	}
	if c := diceModifyPrompt(g); c != nil {
		t.Fatalf("offered again after a once-each-turn use: %+v", c)
	}
	got := diceRollEventsFull(g, from)
	if len(got) != 1 || got[0].Amount != natural || got[0].Modifier != 1 || got[0].RollResult() != natural+1 {
		t.Fatalf("announced %+v, want natural %d with modifier 2-1", got, natural)
	}
	if len(diceTestTailSeen) != 1 || len(diceTestTailSeen[0].RollAdjust) != 1 || diceTestTailSeen[0].RollAdjust[0] != -1 || diceTestTailSeen[0].RollModifier != 2 {
		t.Fatalf("tail told %+v, want modifier 2 and adjust -1", diceTestTailSeen)
	}
	if p.Life != life-1 {
		t.Fatalf("life %d, want %d", p.Life, life-1)
	}
	rollForModifierTest(t, g, DiceRoll{Player: p.ID, Sides: 6, N: 1})
	if c := diceModifyPrompt(g); c != nil {
		t.Fatalf("a once-each-turn modifier offered on the turn's second roll: %+v", c)
	}
}

// Any player's roll: the roller passes first, then the modifier's controller
// is asked; tapping the permanent is the cost, so it is offered once.
func TestDiceModifyAnyPlayerTapSelf(t *testing.T) {
	stubDiceModifiers(t, map[string][]DiceModifier{diceModOracle: {{Label: "Squirrel", Amount: 1, AnyPlayer: true, TapSelf: true}}})
	g := newActiveGame(t)
	roller, other := g.Seats[0], g.Seats[1]
	sq := pushDiceModifier(t, g, other, diceModOracle, "Squirrel")
	from := len(g.Events)
	rollForModifierTest(t, g, DiceRoll{Player: roller.ID, Sides: 6, N: 1})
	c := diceModifyPrompt(g)
	if c == nil || c.Chooser != other.ID || len(c.PickOptions) != 2 {
		t.Fatalf("prompt %+v, want the squirrel's controller's", c)
	}
	if err := g.ResolveOptionPick(c.ID, other.ID, 1); err != nil {
		t.Fatalf("increase: %v", err)
	}
	if c := diceModifyPrompt(g); c != nil {
		t.Fatalf("a tapped creature offered its tap again: %+v", c)
	}
	got := diceRollEventsFull(g, from)
	if len(got) != 1 || got[0].Modifier != 1 {
		t.Fatalf("announced %+v, want a +1", got)
	}
	g.ReadSnapshot(func() {
		if c := findBattlefieldCard(g, sq); c == nil || !c.Tapped {
			t.Error("the squirrel was not tapped")
		}
	})
}

// Rerolls come before increases (CR 706.2b): with both on the battlefield, the
// reroll is asked first and the increase after it.
func TestDiceModifyRerollsBeforeIncreases(t *testing.T) {
	stubDiceModifiers(t, map[string][]DiceModifier{
		diceModOracle:       {{Label: "Plus", Amount: 1, RemoveCounter: CounterPlusOne}},
		diceModOracle + "2": {{Label: "Wall", Reroll: true, AnyPlayer: true, TapSubtype: "Wall"}},
	})
	g := newActiveGame(t)
	p := g.Seats[0]
	plus := pushDiceModifier(t, g, p, diceModOracle, "Squirrel")
	wall := pushDiceModifier(t, g, p, diceModOracle+"2", "Wall")
	g.WithWriteLock(func() { findBattlefieldCard(g, plus).Counters = map[string]int{CounterPlusOne: 2} })
	rollForModifierTest(t, g, DiceRoll{Player: p.ID, Sides: 6, N: 1})
	c := diceModifyPrompt(g)
	if c == nil || len(c.PickOptions) != 2 || c.dice.Stage != diceStageReroll {
		t.Fatalf("prompt %+v, want the reroll stage first", c)
	}
	if err := g.ResolveOptionPick(c.ID, p.ID, 1); err != nil {
		t.Fatalf("reroll: %v", err)
	}
	c = diceModifyPrompt(g)
	if c == nil || c.dice.Stage != diceStageAdjust {
		t.Fatalf("prompt %+v, want the increase stage once the only Wall is tapped", c)
	}
	if err := g.ResolveOptionPick(c.ID, p.ID, 1); err != nil {
		t.Fatalf("increase: %v", err)
	}
	c = diceModifyPrompt(g)
	if c == nil {
		t.Fatal("the second counter's increase was not offered")
	}
	if err := g.ResolveOptionPick(c.ID, p.ID, 1); err != nil {
		t.Fatalf("increase: %v", err)
	}
	if c := diceModifyPrompt(g); c != nil {
		t.Fatalf("offered with no counter left: %+v", c)
	}
	g.ReadSnapshot(func() {
		if w := findBattlefieldCard(g, wall); !w.Tapped {
			t.Error("the Wall was not tapped")
		}
		if n := findBattlefieldCard(g, plus).Counters[CounterPlusOne]; n != 0 {
			t.Errorf("%d counters left, want 0", n)
		}
	})
}

// "Pay {1} to reroll one or more dice": the mana is paid as the option is
// chosen, the other dice are picked, and they are rerolled together.
func TestDiceModifySeveralForOneManaPayment(t *testing.T) {
	stubDiceModifiers(t, map[string][]DiceModifier{diceModOracle: {{Label: "Monitor", Reroll: true, Several: true, OncePerTurn: true, Mana: "{1}"}}})
	g := newActiveGame(t)
	p := g.Seats[0]
	pushDiceModifier(t, g, p, diceModOracle, "Human")
	rollForModifierTest(t, g, DiceRoll{Player: p.ID, Sides: 6, N: 3})
	if c := diceModifyPrompt(g); c != nil {
		t.Fatalf("offered with no mana: %+v", c)
	}
	g.WithWriteLock(func() { p.ManaPool.AddMana(ManaToken{Color: "C"}) })
	diceTestTailSeen = nil
	rollForModifierTest(t, g, DiceRoll{Player: p.ID, Sides: 6, N: 3})
	c := diceModifyPrompt(g)
	if c == nil || len(c.PickOptions) != 4 || c.PickOptions[1].ManaCost != "{1}" {
		t.Fatalf("prompt %+v, want pass plus one option per die costing {1}", c)
	}
	before := append([]int(nil), c.dice.Rolls...)
	if err := g.ResolveOptionPick(c.ID, p.ID, 1); err != nil {
		t.Fatalf("pay: %v", err)
	}
	if p.ManaPool.Total() != 0 {
		t.Fatal("the {1} was not paid")
	}
	c = diceModifyPrompt(g)
	if c == nil || c.PickThen != diceModifyMoreKey || len(c.PickOptions) != 3 {
		t.Fatalf("prompt %+v, want the other two dice offered", c)
	}
	if err := g.ResolveOptionPick(c.ID, p.ID, 2); err != nil { // die 3
		t.Fatalf("add die 3: %v", err)
	}
	c = diceModifyPrompt(g)
	if c == nil || c.PickThen != diceModifyMoreKey || len(c.PickOptions) != 2 {
		t.Fatalf("prompt %+v, want die 2 still offered", c)
	}
	if err := g.ResolveOptionPick(c.ID, p.ID, 0); err != nil {
		t.Fatalf("reroll now: %v", err)
	}
	if c := diceModifyPrompt(g); c != nil {
		t.Fatalf("a once-each-turn modifier offered again: %+v", c)
	}
	if len(diceTestTailSeen) != 1 || diceTestTailSeen[0].Rolls[1] != before[1] {
		t.Fatalf("tail told %+v, want die 2 (%v) untouched", diceTestTailSeen, before)
	}
}

// A paused window is a restore point: the new pause fields round-trip.
func TestDiceModifyPauseRoundTrips(t *testing.T) {
	p := &diceRollPause{
		Roll: DiceRoll{Player: uuid.New(), Sides: 6, N: 2}, Rolls: []int{2, 5},
		Stage: diceStageAdjust, Adjust: []int{0, -1}, Passed: []uuid.UUID{uuid.New()},
		Several: &diceSeveral{Card: uuid.New(), Slot: 1, Dice: []int{0}},
	}
	b, err := json.Marshal(snapshotDiceRollPause(p))
	if err != nil {
		t.Fatal(err)
	}
	var s diceRollPauseSnapshot
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	got := restoreDiceRollPause(&s)
	if got.Stage != p.Stage || len(got.Adjust) != 2 || got.Adjust[1] != -1 || len(got.Passed) != 1 || got.Passed[0] != p.Passed[0] ||
		got.Several == nil || got.Several.Card != p.Several.Card || got.Several.Slot != 1 || len(got.Several.Dice) != 1 {
		t.Fatalf("round trip %+v, want %+v", got, p)
	}
}

// The card's own "ignore the lowest" compares results with the window's
// changes.
func TestKeepAllButLowestAdjusted(t *testing.T) {
	kept, adj := keepAllButLowestAdjusted([]int{3, 4}, []int{2, 0}, 1)
	if len(kept) != 1 || kept[0] != 3 || adj[0] != 2 {
		t.Fatalf("kept %v %v, want the 3+2", kept, adj)
	}
}
