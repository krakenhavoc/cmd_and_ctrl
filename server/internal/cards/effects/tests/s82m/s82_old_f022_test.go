package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 gap7 batch f022 (#6479): Growth Spurt, GO TO JAIL, Goblin Tutor,
// Inhumaniac, Krark's Other Thumb, Painiac, Poultrygeist, Free-Range Chicken.

const (
	f022GrowthSpurt = "3ed835f6-fb5c-45b6-906b-a5d36bcc3742"
	f022GoToJail    = "68e13ae5-c9fe-45e7-86ae-070b903df429"
	f022GoblinTutor = "b026a2da-59e9-4b26-9094-a1cc2a5b95ff"
	f022Inhumaniac  = "dc65cf70-c3aa-4e3c-82c6-260cbdf5f522"
	f022Thumb       = "20a65583-0ce2-439b-9bce-54f30385e559"
	f022Painiac     = "685c1f37-2519-4fe5-908d-27d359cb5ad9"
	f022Poultry     = "76407853-7103-4010-b198-33a04ece7b23"
	f022Chicken     = "e2177cdd-da89-4f7d-a161-788fa33451f9"
)

func TestF022CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f022GrowthSpurt: "Growth Spurt", f022GoToJail: "GO TO JAIL", f022GoblinTutor: "Goblin Tutor",
		f022Inhumaniac: "Inhumaniac", f022Thumb: "Krark's Other Thumb", f022Painiac: "Painiac",
		f022Poultry: "Poultrygeist", f022Chicken: "Free-Range Chicken",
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

// f022Rolls reads every die rolled after event index `from`.
func f022Rolls(g *game.Game, from int) (out []game.Event) {
	g.WithWriteLock(func() {
		for _, ev := range g.Events[from:] {
			if ev.Kind == game.EventRollDie {
				out = append(out, ev)
			}
		}
	})
	return out
}

// "Roll a six-sided die. Target creature gets +X/+X until end of turn."
func TestGrowthSpurtGivesTheTargetPlusXPlusX(t *testing.T) {
	for i := 0; i < 12; i++ {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
		from := len(g.Events)
		effectstest.CastCatalogSpell(t, g, "Growth Spurt", "Instant", f022GrowthSpurt, []game.TargetRef{{Kind: game.TargetCard, ID: bear}})
		if got := f022Rolls(g, from); len(got) != 0 {
			t.Fatalf("rolled %v on cast", got)
		}
		effectstest.PassPriorityAroundTable(t, g)
		rolls := f022Rolls(g, from)
		if len(rolls) != 1 || rolls[0].Sides != 6 {
			t.Fatalf("rolled %v, want one d6", rolls)
		}
		c := effectstest.CardByID(g, bear)
		if x := rolls[0].Amount; c.CurrentPower() != 2+x || c.CurrentToughness() != 2+x {
			t.Fatalf("Bear is %d/%d after a %d, want %d/%d", c.CurrentPower(), c.CurrentToughness(), x, 2+x, 2+x)
		}
	}
}

// "If you roll a 1, Goblin Tutor has no effect. Otherwise, search for the
// indicated card": 2 Goblin Tutor, 3 enchantment, 4 artifact, 5 creature,
// 6 instant or sorcery.
func TestGoblinTutorSearchesForTheIndicatedCard(t *testing.T) {
	seen := map[int]bool{}
	for i := 0; i < 200 && len(seen) < 6; i++ {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		for _, c := range []struct{ name, typ string }{
			{"Goblin Tutor", "Land"}, {"Test Enchantment", "Enchantment"}, {"Test Artifact", "Artifact"},
			{"Test Beast", "Creature — Beast"}, {"Test Sorcery", "Sorcery"}, {"Test Plains", "Basic Land — Plains"},
		} {
			effectstest.TopLibraryCard(me, c.name, c.typ)
		}
		from := len(g.Events)
		effectstest.CastCatalogSpell(t, g, "Goblin Tutor", "Instant", f022GoblinTutor, nil)
		effectstest.PassPriorityAroundTable(t, g)
		rolls := f022Rolls(g, from)
		if len(rolls) != 1 || rolls[0].Sides != 6 {
			t.Fatalf("rolled %v, want one d6", rolls)
		}
		r := rolls[0].Amount
		seen[r] = true
		p := effectstest.SearchChoiceFor(g, me.ID)
		if r == 1 {
			if p != nil {
				t.Fatal("searched on a 1")
			}
			continue
		}
		if p == nil {
			t.Fatalf("no search after a %d", r)
		}
		want := map[int]string{2: "Goblin Tutor", 3: "Test Enchantment", 4: "Test Artifact", 5: "Test Beast", 6: "Test Sorcery"}[r]
		for _, name := range []string{"Goblin Tutor", "Test Enchantment", "Test Artifact", "Test Beast", "Test Sorcery", "Test Plains"} {
			offered := effectstest.SearchOptionNamed(g, p, name) != uuid.Nil
			if offered != (name == want) {
				t.Errorf("roll %d: %s offered=%v, want only %s", r, name, offered, want)
			}
		}
		effectstest.AnswerSearchNamed(t, g, me.ID, want)
		if !effectstest.HandHasNamed(me, want) {
			t.Errorf("roll %d: %s is not in hand", r, want)
		}
	}
	if len(seen) < 6 {
		t.Fatalf("only saw rolls %v in 60 games", seen)
	}
}

func f022Upkeep(t *testing.T, g *game.Game, who *game.Player) {
	t.Helper()
	for i, s := range g.Seats {
		if s.ID == who.ID {
			effectstest.AdvanceToUpkeepOf(t, g, i)
			return
		}
	}
	t.Fatal("seat not found")
}

// Inhumaniac: 3 or 4 one counter, 5 or higher two, 1 removes them all.
func TestInhumaniacRollsAtUpkeep(t *testing.T) {
	seen := map[int]bool{}
	for i := 0; i < 200 && len(seen) < 6; i++ {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		c := effectstest.B12Push(g, me.ID, "Inhumaniac", "Creature — Brainiac", f022Inhumaniac, 1, 1)
		g.WithWriteLock(func() { _ = g.AddCounterForEffect(c, game.CounterPlusOne, 3) })
		from := len(g.Events)
		// the controller's next upkeep (not this turn's)
		effectstest.AdvanceToUpkeepOfSeat(t, g, g.Turn.ActiveSeat)
		effectstest.PassPriorityAroundTable(t, g)
		rolls := f022Rolls(g, from)
		if len(rolls) != 1 || rolls[0].Sides != 6 {
			t.Fatalf("rolled %v, want one d6", rolls)
		}
		r := rolls[0].Amount
		seen[r] = true
		want := map[int]int{1: 0, 2: 3, 3: 4, 4: 4, 5: 5, 6: 5}[r]
		if n := effectstest.CounterCount(g, c, game.CounterPlusOne); n != want {
			t.Errorf("after a %d: %d counters, want %d", r, n, want)
		}
	}
}

// Painiac: +X/+0 until end of turn for the roll.
func TestPainiacGetsPlusXPlusZero(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	c := effectstest.B12Push(g, me.ID, "Painiac", "Creature — Brainiac", f022Painiac, 0, 3)
	from := len(g.Events)
	effectstest.AdvanceToUpkeepOfSeat(t, g, g.Turn.ActiveSeat)
	effectstest.PassPriorityAroundTable(t, g)
	rolls := f022Rolls(g, from)
	if len(rolls) != 1 || rolls[0].Sides != 6 {
		t.Fatalf("rolled %v, want one d6", rolls)
	}
	card := effectstest.CardByID(g, c)
	if card.CurrentPower() != rolls[0].Amount || card.CurrentToughness() != 3 {
		t.Errorf("Painiac is %d/%d after a %d, want %d/3", card.CurrentPower(), card.CurrentToughness(), rolls[0].Amount, rolls[0].Amount)
	}
}

// Poultrygeist: whenever a creature dies, you may roll: a 1 sacrifices it,
// otherwise a +1/+1 counter.
func TestPoultrygeistRollsWhenACreatureDies(t *testing.T) {
	seen := map[bool]bool{}
	for i := 0; i < 60 && len(seen) < 2; i++ {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		pg := effectstest.B12Push(g, me.ID, "Poultrygeist", "Creature — Bird Spirit", f022Poultry, 1, 1)
		bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
		from := len(g.Events)
		effectstest.KillCreature(t, g, me.ID, bear)
		effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
		effectstest.PassPriorityAroundTable(t, g)
		rolls := f022Rolls(g, from)
		if len(rolls) != 1 || rolls[0].Sides != 6 {
			t.Fatalf("rolled %v, want one d6", rolls)
		}
		one := rolls[0].Amount == 1
		seen[one] = true
		if one && g.Battlefield.Contains(pg) {
			t.Error("rolled a 1 and kept the Poultrygeist")
		}
		if !one && effectstest.CounterCount(g, pg, game.CounterPlusOne) != 1 {
			t.Errorf("rolled %d and has %d counters", rolls[0].Amount, effectstest.CounterCount(g, pg, game.CounterPlusOne))
		}
	}
}

func TestPoultrygeistDecliningRollsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	pg := effectstest.B12Push(g, me.ID, "Poultrygeist", "Creature — Bird Spirit", f022Poultry, 1, 1)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	from := len(g.Events)
	effectstest.KillCreature(t, g, me.ID, bear)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if got := f022Rolls(g, from); len(got) != 0 || effectstest.CounterCount(g, pg, game.CounterPlusOne) != 0 {
		t.Errorf("declined but rolled %v / counters %d", got, effectstest.CounterCount(g, pg, game.CounterPlusOne))
	}
}

// Krark's Other Thumb: a die becomes two dice, its controller ignores one.
func TestKrarksOtherThumbRollsTwoAndIgnoresOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	thumb := effectstest.PushCatalogPermanent(g, me.ID, "Krark's Other Thumb", "Legendary Artifact", f022Thumb, false)
	from := len(g.Events)
	g.WithWriteLock(func() {
		if err := g.RollDiceThenForEffect(game.DiceRoll{Player: me.ID, Source: thumb, Sides: 20, N: 1}); err != nil {
			t.Fatal(err)
		}
	})
	c := effectstest.SfkPrompt(g, "dice/ignore-roll")
	if c == nil || c.Chooser != me.ID {
		t.Fatalf("no roll-to-ignore question for the roller: %+v", c)
	}
	dice := effectstest.SfkRolls(t, c)
	if len(dice) != 2 {
		t.Fatalf("%d dice rolled, want 2", len(dice))
	}
	if got := f022Rolls(g, from); len(got) != 0 {
		t.Fatalf("announced %v before one was ignored", got)
	}
	effectstest.SfkAnswer(t, g, c, me.ID, 0)
	got := f022Rolls(g, from)
	if len(got) != 1 || got[0].Amount != dice[1] {
		t.Fatalf("announced %v, want the kept roll %d", got, dice[1])
	}
}

// An opponent's roll is left alone.
func TestKrarksOtherThumbLeavesOpponentsRollsAlone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	thumb := effectstest.PushCatalogPermanent(g, me.ID, "Krark's Other Thumb", "Legendary Artifact", f022Thumb, false)
	from := len(g.Events)
	g.WithWriteLock(func() {
		if err := g.RollDiceThenForEffect(game.DiceRoll{Player: opp.ID, Source: thumb, Sides: 20, N: 1}); err != nil {
			t.Fatal(err)
		}
	})
	if c := effectstest.SfkPrompt(g, "dice/ignore-roll"); c != nil {
		t.Fatal("asked to ignore an opponent's roll")
	}
	if got := f022Rolls(g, from); len(got) != 1 {
		t.Errorf("rolled %v, want the opponent's one die", got)
	}
}

// Free-Range Chicken: doubles grow it; a total that repeats this turn
// sacrifices it.
func TestFreeRangeChickenDoublesGrowAndARepeatedTotalSacrifices(t *testing.T) {
	sawGrow, sawDeath := false, false
	for game1 := 0; game1 < 40 && !(sawGrow && sawDeath); game1++ {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		c := effectstest.B12Push(g, me.ID, "Free-Range Chicken", "Creature — Bird", f022Chicken, 3, 3)
		power := 3
		var totals []int
		for act := 0; act < 10; act++ {
			from := len(g.Events)
			if err := g.ActivateCatalogAbility(me.ID, c, 0, game.ActivateAbilityParams{}); err != nil {
				t.Fatalf("activate: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			rolls := f022Rolls(g, from)
			if len(rolls) != 2 {
				t.Fatalf("rolled %v, want two d6", rolls)
			}
			a, b := rolls[0].Amount, rolls[1].Amount
			if a == b {
				power += a
				sawGrow = true
			}
			repeat := false
			for _, x := range totals {
				if x == a+b {
					repeat = true
				}
			}
			totals = append(totals, a+b)
			if repeat {
				sawDeath = true
				if g.Battlefield.Contains(c) {
					t.Fatalf("total %d repeated %v and the Chicken lives", a+b, totals)
				}
				break
			}
			if !g.Battlefield.Contains(c) {
				t.Fatalf("the Chicken died without a repeated total: %v", totals)
			}
			if got := effectstest.CardByID(g, c).CurrentPower(); got != power {
				t.Fatalf("power %d after totals %v, want %d", got, totals, power)
			}
		}
	}
	if !sawGrow || !sawDeath {
		t.Fatalf("grow=%v death=%v: did not see both outcomes", sawGrow, sawDeath)
	}
}

// GO TO JAIL: exile until it leaves; at the exiled card's owner's upkeep
// that player rolls two dice and doubles sacrifice the enchantment.
func TestGoToJailExilesAndRollsAtTheOwnersUpkeep(t *testing.T) {
	sawDoubles, sawNot := false, false
	for i := 0; i < 80 && !(sawDoubles && sawNot); i++ {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
		bear := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
		jail := effectstest.CastCatalogSpell(t, g, "GO TO JAIL", "Enchantment", f022GoToJail, nil)
		effectstest.PassPriorityAroundTable(t, g)
		if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
			effectstest.PickCard(t, g, me.ID, bear)
			effectstest.PassPriorityAroundTable(t, g)
		}
		if !effectstest.InExile(g, bear) {
			t.Fatal("the creature was not exiled")
		}
		from := len(g.Events)
		f022Upkeep(t, g, opp)
		effectstest.PassPriorityAroundTable(t, g)
		rolls := f022Rolls(g, from)
		if len(rolls) != 2 || rolls[0].Sides != 6 || rolls[0].Actor != opp.ID || rolls[1].Actor != opp.ID {
			t.Fatalf("rolled %v, want two d6 by the exiled card's owner", rolls)
		}
		if rolls[0].Amount == rolls[1].Amount {
			sawDoubles = true
			back := false
			for _, c := range g.Battlefield.Cards {
				back = back || (c.Name == "Their Bear" && c.Owner == opp.ID)
			}
			if g.Battlefield.Contains(jail) || !back {
				t.Fatalf("doubles: jail on bf=%v, creature back=%v", g.Battlefield.Contains(jail), back)
			}
		} else {
			sawNot = true
			if !g.Battlefield.Contains(jail) || g.Battlefield.Contains(bear) {
				t.Fatal("no doubles but the enchantment left")
			}
			// the next player's upkeep, who owns nothing in exile, rolls nothing
			for _, s := range g.Seats {
				if s.ID != me.ID && s.ID != opp.ID {
					before := len(g.Events)
					f022Upkeep(t, g, s)
					effectstest.PassPriorityAroundTable(t, g)
					for _, r := range f022Rolls(g, before) {
						if r.Actor == s.ID {
							t.Fatalf("a bystander rolled at their own upkeep: %v", r.Actor)
						}
					}
					break
				}
			}
		}
	}
	if !sawDoubles || !sawNot {
		t.Fatalf("doubles=%v not=%v", sawDoubles, sawNot)
	}
}
