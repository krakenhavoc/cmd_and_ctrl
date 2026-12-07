package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// seam8_05_entry_rolls_test.go — S8-05 (#6479): "as this permanent enters,
// roll <dice>" for any entry (game/entry_roll.go), and the g015 cards.

const (
	s805JumboImp    = "d27845b2-8bd3-4d29-bbe2-f2b2091d1b61"
	s805Temp        = "f7461c8f-eec1-4335-813e-1a6d25976137"
	s805Impersonate = "ed416b99-681a-4c83-8c4c-335766766d16"
	s805Jammer      = "f1325784-47f3-4a47-ae57-1d658525d460"
)

func TestSeam8_05CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		s805JumboImp:    "Jumbo Imp",
		s805Temp:        "Temp of the Damned",
		s805Impersonate: "Elvish Impersonators",
		s805Jammer:      "Hammer Jammer",
		s805Legac:       "Red and Black Legac",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// s805PutOntoBattlefield returns a card from its owner's graveyard to the
// battlefield: an entry that is not a cast.
func s805PutOntoBattlefield(t *testing.T, g *game.Game, p *game.Player, name, typeLine, oracle string, power, toughness int) uuid.UUID {
	t.Helper()
	id := uuid.New()
	p.Graveyard.PushTop(game.Card{
		InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle,
		PrintedPTKnown: true, Power: power, Toughness: toughness, Owner: p.ID, Controller: p.ID,
	})
	var err error
	g.WithWriteLock(func() { _, err = g.ReturnToBattlefieldForEffect(id, p.ID, false) })
	if err != nil {
		t.Fatalf("put %s onto the battlefield: %v", name, err)
	}
	g.RunStateChecksForTest()
	return id
}

// Cast, the Imp rolls one d6 as it resolves and enters with that many
// +1/+1 counters.
func TestJumboImpCastRollsAndEntersWithThatManyCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	from := len(g.Events)
	imp := effectstest.CastFromHandForTest(t, g, me, "Jumbo Imp", "Creature — Imp", "{2}{B}", s805JumboImp, game.CastSpellParams{})
	if got := effectstest.S5682Rolls(t, g, from, me.ID, imp, 6); len(got) != 0 {
		t.Fatalf("rolled %v while the spell was on the stack", got)
	}
	effectstest.PassPriorityAroundTable(t, g)
	rolls := effectstest.S5682Rolls(t, g, from, me.ID, imp, 6)
	if len(rolls) != 1 {
		t.Fatalf("rolled %v, want one d6", rolls)
	}
	if !g.Battlefield.Contains(imp) {
		t.Fatal("the Imp is not on the battlefield")
	}
	if n := effectstest.CounterCount(g, imp, "+1/+1"); n != rolls[0] {
		t.Errorf("%d counters, want %d", n, rolls[0])
	}
	if !effectstest.HasEffectiveKeyword(t, g, imp, "flying") {
		t.Error("no flying")
	}
}

// Put onto the battlefield without being cast, it still rolls: the clause
// prints a fixed die, not X.
func TestJumboImpPutOntoTheBattlefieldStillRolls(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	from := len(g.Events)
	imp := s805PutOntoBattlefield(t, g, me, "Jumbo Imp", "Creature — Imp", s805JumboImp, 0, 0)
	rolls := effectstest.S5682Rolls(t, g, from, me.ID, imp, 6)
	if len(rolls) != 1 {
		t.Fatalf("rolled %v, want one d6", rolls)
	}
	if !g.Battlefield.Contains(imp) || effectstest.CounterCount(g, imp, "+1/+1") != rolls[0] {
		t.Fatalf("on the battlefield %v with %d counters, want %d", g.Battlefield.Contains(imp), effectstest.CounterCount(g, imp, "+1/+1"), rolls[0])
	}
}

// The end step removes a d6 of counters, never more than it has; the
// upkeep adds a d6 of them.
func TestJumboImpUpkeepAddsAndEndStepRemoves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	imp := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Jumbo Imp", TypeLine: "Creature — Imp", OracleID: s805JumboImp,
		PrintedPTKnown: true, Counters: map[string]int{"+1/+1": 9}, Owner: me.ID, Controller: me.ID,
	})
	effectstest.AdvanceToEndStep(t, g)
	from := len(g.Events)
	effectstest.PassPriorityAroundTable(t, g)
	down := effectstest.S5682Rolls(t, g, from, me.ID, imp, 6)
	if len(down) != 1 || effectstest.CounterCount(g, imp, "+1/+1") != 9-down[0] {
		t.Fatalf("end step rolled %v, %d counters; want 9 less the roll", down, effectstest.CounterCount(g, imp, "+1/+1"))
	}
	before := effectstest.CounterCount(g, imp, "+1/+1")
	from = len(g.Events)
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	effectstest.PassPriorityAroundTable(t, g)
	up := effectstest.S5682Rolls(t, g, from, me.ID, imp, 6)
	if len(up) != 1 || effectstest.CounterCount(g, imp, "+1/+1") != before+up[0] {
		t.Fatalf("upkeep rolled %v, %d counters; want %d plus the roll", up, effectstest.CounterCount(g, imp, "+1/+1"), before)
	}
}

// With fewer counters than the end step's roll, it loses them all and dies
// as a 0/0 (CR 704.5f).
func TestJumboImpEndStepRemovesNoMoreThanItHas(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	imp := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Jumbo Imp", TypeLine: "Creature — Imp", OracleID: s805JumboImp,
		PrintedPTKnown: true, Counters: map[string]int{"+1/+1": 1}, Owner: me.ID, Controller: me.ID,
	})
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if g.Battlefield.Contains(imp) || !me.Graveyard.Contains(imp) {
		t.Error("the Imp with its last counter removed did not die")
	}
}

// Elvish Impersonators: two d6, the first its base power and the second its
// base toughness, however it enters; a +1/+1 counter lands on top.
func TestElvishImpersonatorsBasePowerAndToughnessAreTheTwoResults(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	from := len(g.Events)
	elf := s805PutOntoBattlefield(t, g, me, "Elvish Impersonators", "Creature — Elves", s805Impersonate, 0, 0)
	rolls := effectstest.S5682Rolls(t, g, from, me.ID, elf, 6)
	if len(rolls) != 2 {
		t.Fatalf("rolled %v, want two d6", rolls)
	}
	c := effectstest.CardByID(g, elf)
	if c.CurrentPower() != rolls[0] || c.CurrentToughness() != rolls[1] {
		t.Fatalf("the Impersonators are %+v, want %d/%d", c, rolls[0], rolls[1])
	}
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(elf, "+1/+1", 1); err != nil {
			t.Fatalf("counter: %v", err)
		}
	})
	c = effectstest.CardByID(g, elf)
	if c.CurrentPower() != rolls[0]+1 || c.CurrentToughness() != rolls[1]+1 {
		t.Errorf("with a +1/+1 counter %d/%d, want %d/%d", c.CurrentPower(), c.CurrentToughness(), rolls[0]+1, rolls[1]+1)
	}
}

// With Squid Fire Knight's shield on the caster, the entry roll asks the
// shield's controller which die to ignore before the Impersonators enter
// (CR 614.12a). The open question is a restore point; the two kept dice,
// in the order rolled, are its base power and toughness.
func TestElvishImpersonatorsEntryRollWaitsForTheIgnoredRollAcrossARestore(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	elf := effectstest.CastFromHandForTest(t, g, me, "Elvish Impersonators", "Creature — Elves", "{3}{G}", s805Impersonate, game.CastSpellParams{})
	s5682Shield(t, g, opp.ID, me.ID)
	from := len(g.Events)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SfkPrompt(g, "dice/ignore-roll")
	if c == nil || c.Chooser != opp.ID {
		t.Fatalf("no roll-to-ignore question for the shield's controller: %+v", c)
	}
	dice := effectstest.SfkRolls(t, c)
	if len(dice) != 3 {
		t.Fatalf("%d dice rolled, want 3", len(dice))
	}
	if g.Battlefield.Contains(elf) {
		t.Fatal("the Impersonators entered before their dice were settled")
	}
	restored := effectstest.RestoreRoundTrip(t, g, true)
	rc := effectstest.SfkPrompt(restored, "dice/ignore-roll")
	if rc == nil || !effectstest.SameInts(effectstest.SfkRolls(t, rc), dice) {
		t.Fatalf("the restored question: %+v, want dice %v", rc, dice)
	}
	effectstest.SfkAnswer(t, restored, rc, opp.ID, 0)
	restored.SettleResolution()
	kept := dice[1:]
	if got := effectstest.S5682Rolls(t, restored, from, me.ID, elf, 6); !effectstest.SameInts(got, kept) {
		t.Fatalf("announced %v, want the kept rolls %v", got, kept)
	}
	if !restored.Battlefield.Contains(elf) {
		t.Fatal("the Impersonators did not enter once their dice were settled")
	}
	e := effectstest.CardByID(restored, elf)
	if e.CurrentPower() != kept[0] || e.CurrentToughness() != kept[1] {
		t.Errorf("%d/%d, want %d/%d", e.CurrentPower(), e.CurrentToughness(), kept[0], kept[1])
	}
}

// The same shield on an entry that is not a cast: the entry is frozen
// behind the question and resumes when it is answered.
func TestJumboImpReanimatedEntryWaitsForTheIgnoredRoll(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	s5682Shield(t, g, opp.ID, me.ID)
	from := len(g.Events)
	imp := s805PutOntoBattlefield(t, g, me, "Jumbo Imp", "Creature — Imp", s805JumboImp, 0, 0)
	c := effectstest.SfkPrompt(g, "dice/ignore-roll")
	if c == nil {
		// An entry that cannot pause settles the roll unasked: the die the
		// shield added is the one ignored.
		rolls := effectstest.S5682Rolls(t, g, from, me.ID, imp, 6)
		if len(rolls) != 1 || effectstest.CounterCount(g, imp, "+1/+1") != rolls[0] {
			t.Fatalf("settled unasked: rolls %v, %d counters", rolls, effectstest.CounterCount(g, imp, "+1/+1"))
		}
		return
	}
	dice := effectstest.SfkRolls(t, c)
	if g.Battlefield.Contains(imp) {
		t.Fatal("the Imp entered before its die was settled")
	}
	effectstest.SfkAnswer(t, g, c, opp.ID, 1)
	g.RunStateChecksForTest()
	if !g.Battlefield.Contains(imp) || effectstest.CounterCount(g, imp, "+1/+1") != dice[0] {
		t.Fatalf("on the battlefield %v with %d counters, want %d", g.Battlefield.Contains(imp), effectstest.CounterCount(g, imp, "+1/+1"), dice[0])
	}
}

// Temp of the Damned enters with a d6 of funk counters; each upkeep removes
// one, and with none left it is sacrificed.
func TestTempOfTheDamnedFunkCountersAndSacrifice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	from := len(g.Events)
	temp := s805PutOntoBattlefield(t, g, me, "Temp of the Damned", "Creature — Zombie", s805Temp, 3, 3)
	rolls := effectstest.S5682Rolls(t, g, from, me.ID, temp, 6)
	if len(rolls) != 1 || effectstest.CounterCount(g, temp, "funk") != rolls[0] {
		t.Fatalf("rolled %v, %d funk counters", rolls, effectstest.CounterCount(g, temp, "funk"))
	}
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(temp, "funk", -(rolls[0] - 1)); err != nil {
			t.Fatalf("counter: %v", err)
		}
	})
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(temp) || effectstest.CounterCount(g, temp, "funk") != 0 {
		t.Fatalf("after removing the last counter: on the battlefield %v, %d counters", g.Battlefield.Contains(temp), effectstest.CounterCount(g, temp, "funk"))
	}
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(temp) || !me.Graveyard.Contains(temp) {
		t.Error("with no funk counter to remove, it was not sacrificed")
	}
}

// Hammer Jammer: whenever you roll a die, its +1/+1 counters become that
// die's result.
func TestHammerJammerCountersBecomeEachRoll(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	from := len(g.Events)
	jam := s805PutOntoBattlefield(t, g, me, "Hammer Jammer", "Creature — Goblin Warrior", s805Jammer, 0, 0)
	rolls := effectstest.S5682Rolls(t, g, from, me.ID, jam, 6)
	if len(rolls) != 1 || effectstest.CounterCount(g, jam, "+1/+1") != rolls[0] {
		t.Fatalf("rolled %v, %d counters", rolls, effectstest.CounterCount(g, jam, "+1/+1"))
	}
	if len(g.Stack.Cards) != 0 {
		t.Fatal("its own entry roll triggered it")
	}
	var got []int
	g.WithWriteLock(func() {
		got, _ = g.RollDiceForEffect(game.RandomDraw{Player: me.ID, Source: uuid.New()}, 20, 1)
	})
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterCount(g, jam, "+1/+1"); len(got) != 1 || n != got[0] {
		t.Errorf("after rolling %v it has %d counters", got, n)
	}
}

// --- Red and Black Legac ----------------------------------------------

const s805Legac = "47fb3947-92e7-40d9-9874-03b4b9c50500"

func s805CastLegac(t *testing.T, g *game.Game, me *game.Player, pool ...string) uuid.UUID {
	t.Helper()
	g.WithWriteLock(func() {
		for _, c := range pool {
			me.ManaPool.AddMana(game.ManaToken{Color: c})
		}
	})
	legac := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{
			InstanceID: legac, Name: "Red and Black Legac", TypeLine: "Creature — Lizard", ManaCost: "{1}{B/R}",
			OracleID: s805Legac, Power: 2, Toughness: 1, PrintedPTKnown: true, Owner: me.ID, Controller: me.ID,
		})
	})
	if err := g.CastSpell(me.ID, legac, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return legac
}

func s805CounterKindPrompt(g *game.Game) *game.PendingChoice {
	var out *game.PendingChoice
	g.WithWriteLock(func() {
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceEntryCounterKind {
				cp := *c
				out = &cp
			}
		}
	})
	return out
}

func TestRedAndBlackLegacBlackManaGivesADeathtouchCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	legac := s805CastLegac(t, g, me, "B", "B")
	if effectstest.CounterCount(g, legac, game.CounterDeathtouch) != 1 || effectstest.CounterCount(g, legac, game.CounterFirstStrike) != 0 {
		t.Fatalf("counters %v, want one deathtouch counter", effectstest.CardByID(g, legac).Counters)
	}
	if !effectstest.HasEffectiveKeyword(t, g, legac, "deathtouch") {
		t.Error("no deathtouch")
	}
}

func TestRedAndBlackLegacRedManaGivesAFirstStrikeCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	legac := s805CastLegac(t, g, me, "R", "R")
	if effectstest.CounterCount(g, legac, game.CounterFirstStrike) != 1 || effectstest.CounterCount(g, legac, game.CounterDeathtouch) != 0 {
		t.Fatalf("counters %v, want one first strike counter", effectstest.CardByID(g, legac).Counters)
	}
}

// Both colours spent: its controller chooses which one counter, before it
// enters, and a restore while the question is open keeps it.
func TestRedAndBlackLegacBothColoursAsksWhichOneCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	legac := s805CastLegac(t, g, me, "B", "R")
	c := s805CounterKindPrompt(g)
	if c == nil || c.Chooser != me.ID {
		t.Fatalf("no counter-kind question for the caster: %+v", c)
	}
	if g.Battlefield.Contains(legac) {
		t.Fatal("it entered before the counter was chosen")
	}
	restored := effectstest.RestoreRoundTrip(t, g, true)
	rc := s805CounterKindPrompt(restored)
	if rc == nil {
		t.Fatal("the question did not survive a restore")
	}
	if err := restored.ResolveEntryCounterKind(rc.ID, me.ID, 1); err != nil {
		t.Fatalf("answer: %v", err)
	}
	restored.SettleResolution()
	if !restored.Battlefield.Contains(legac) {
		t.Fatal("it did not enter")
	}
	if effectstest.CounterCount(restored, legac, game.CounterFirstStrike) != 1 || effectstest.CounterCount(restored, legac, game.CounterDeathtouch) != 0 {
		t.Errorf("counters %v, want the chosen first strike counter only", effectstest.CardByID(restored, legac).Counters)
	}
}

// Put onto the battlefield without being cast, no mana was spent: no
// counter.
func TestRedAndBlackLegacNotCastGetsNoCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	legac := s805PutOntoBattlefield(t, g, me, "Red and Black Legac", "Creature — Lizard", s805Legac, 2, 1)
	if n := len(effectstest.CardByID(g, legac).Counters); n != 0 {
		t.Errorf("counters %v, want none", effectstest.CardByID(g, legac).Counters)
	}
}

// The upkeep coin: with deathtouch, heads makes a Treasure; with neither
// deathtouch nor haste, nothing ever does.
func TestRedAndBlackLegacUpkeepCoin(t *testing.T) {
	for _, tc := range []struct {
		name     string
		counters map[string]int
	}{
		{"deathtouch", map[string]int{game.CounterDeathtouch: 1}},
		{"haste", map[string]int{game.CounterHaste: 1}},
		{"neither", map[string]int{game.CounterFirstStrike: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			seat := g.Turn.ActiveSeat
			me := g.Seats[seat]
			effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
				InstanceID: uuid.New(), Name: "Red and Black Legac", TypeLine: "Creature — Lizard", OracleID: s805Legac,
				Power: 2, Toughness: 1, Counters: tc.counters, Owner: me.ID, Controller: me.ID,
			})
			from := len(g.Events)
			effectstest.AdvanceToUpkeepOf(t, g, seat)
			effectstest.PassPriorityAroundTable(t, g)
			var heads []bool
			g.WithWriteLock(func() {
				for _, ev := range g.Events[from:] {
					if ev.Kind == game.EventFlipCoin && ev.Actor == me.ID {
						heads = append(heads, ev.Label == "heads")
					}
				}
			})
			if len(heads) != 1 {
				t.Fatalf("flipped %v, want one coin", heads)
			}
			want := 0
			if (heads[0] && tc.name == "deathtouch") || (!heads[0] && tc.name == "haste") {
				want = 1
			}
			treasures := 0
			for _, c := range g.Battlefield.Cards {
				if c.Name == "Treasure" && c.Controller == me.ID {
					treasures++
				}
			}
			if treasures != want {
				t.Errorf("heads %v: %d Treasures, want %d", heads[0], treasures, want)
			}
		})
	}
}
