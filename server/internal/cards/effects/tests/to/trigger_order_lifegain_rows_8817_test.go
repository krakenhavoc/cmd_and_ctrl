package teststo

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_order_lifegain_rows_8817_test.go — #8817. Blech, Spider-Man,
// Heroic Feast, The Destined White Mage and Prize Pig were closures, so a
// life gain with one of them beside another payoff always asked for an
// order. Each no-prompt pair is also run with "always ask", in both orders,
// to show the order changes nothing.

// t8817Card is one permanent of the active player's. Its counters are put
// on before the life gain.
type t8817Card struct {
	name, typeLine string
	power, tough   int
	counters       map[string]int
	tapped         bool
}

var (
	t8817Blech     = t8817Card{name: "Blech, Loafing Pest", typeLine: "Legendary Creature — Pest", power: 3, tough: 4}
	t8817Spider    = t8817Card{name: "Spider-Man, Peter Parker", typeLine: "Legendary Creature — Spider Human Hero", power: 4, tough: 4}
	t8817Feast     = t8817Card{name: "Heroic Feast", typeLine: "Enchantment"}
	t8817Mage      = t8817Card{name: "The Destined White Mage", typeLine: "Legendary Creature — Human Cleric", power: 2, tough: 3}
	t8817Pig       = t8817Card{name: "Prize Pig", typeLine: "Creature — Boar", tough: 3, tapped: true}
	t8817Pridemate = t8817Card{name: "Ajani's Pridemate", typeLine: "Creature — Cat Soldier", power: 2, tough: 2}
	t8817Archangel = t8817Card{name: "Archangel of Thune", typeLine: "Creature — Angel", power: 3, tough: 4}
	t8817Voice     = t8817Card{name: "Voice of the Blessed", typeLine: "Creature — Spirit Cleric", power: 2, tough: 2}
	t8817Healer    = t8817Card{name: "Attended Healer", typeLine: "Creature — Kor Cleric", power: 2, tough: 3}
	t8817Maskwood  = t8817Card{name: "Maskwood Nexus", typeLine: "Artifact"}
	t8817Urborg    = t8817Card{name: "Urborg, Tomb of Yawgmoth", typeLine: "Legendary Land"}
	t8817Flesh     = t8817Card{name: "The Flesh Is Weak", typeLine: "Enchantment"}
)

func t8817Bear(name, typeLine string) t8817Card {
	return t8817Card{name: name, typeLine: typeLine, power: 2, tough: 2}
}

// t8817Party is a Rogue, a Warrior and a Wizard, a full party beside The
// Destined White Mage.
func t8817Party() []t8817Card {
	return []t8817Card{t8817Bear("My Rogue", "Creature — Human Rogue"), t8817Bear("My Warrior", "Creature — Human Warrior"), t8817Bear("My Wizard", "Creature — Human Wizard")}
}

func (c t8817Card) with(kind string, n int) t8817Card {
	c.counters = map[string]int{kind: n}
	return c
}

// t8817Run has the active player gain n life with cards in play and runs
// the stack out, answering an order as offered or reversed. A target clause
// takes as many of aims as it allows, in their order. It returns the order
// prompts seen, the first one's sentence, and the board as a string.
func t8817Run(t *testing.T, mode game.TriggerOrderMode, reversed bool, n int, aims []string, cards ...t8817Card) (int, string, string) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = mode
		effectstest.AuraSeedLibrary(p, 10)
	}
	byName := map[string]uuid.UUID{}
	for _, c := range cards {
		oracle := ""
		if !strings.HasPrefix(c.name, "My ") {
			if oracle = effectstest.OracleByName(c.name); oracle == "" {
				t.Fatalf("%s is not in the catalog", c.name)
			}
		}
		byName[c.name] = effectstest.B21Push(g, me.ID, c.name, c.typeLine, oracle, c.power, c.tough)
	}
	effectstest.ToMain(t, g)
	g.WithWriteLock(func() {
		for _, c := range cards {
			for kind, k := range c.counters {
				if err := g.AddCounterForEffect(byName[c.name], kind, k); err != nil {
					t.Fatal(err)
				}
			}
			if c.tapped {
				if err := g.TapTargetForEffect(byName[c.name]); err != nil {
					t.Fatal(err)
				}
			}
		}
	})
	effectstest.GainLifeNow(t, g, uuid.Nil, me, n)
	asked, why := 0, ""
	for i := 0; ; i++ {
		if i > 200 {
			t.Fatal("the stack never settled")
		}
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			var err error
			switch c.Kind {
			case game.PendingChoiceTriggerOrder:
				if asked++; asked == 1 {
					why = c.TriggerOrderWhy
				}
				order := slices.Clone(c.TriggerOrderIDs)
				if reversed {
					slices.Reverse(order)
				}
				err = g.ResolveTriggerOrder(c.ID, c.Chooser, order)
			case game.PendingChoicePickTarget:
				var refs []game.TargetRef
				for _, a := range aims {
					if len(refs) < max(c.PickTargetMax, 1) {
						refs = append(refs, game.TargetRef{Kind: game.TargetCard, ID: byName[a]})
					}
				}
				err = g.ResolvePickTargets(c.ID, c.Chooser, refs)
			default:
				t.Fatalf("an unexpected %s prompt", c.Kind)
			}
			if err != nil {
				t.Fatal(err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			break
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	var out []string
	g.ReadSnapshot(func() {
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			kinds := make([]string, 0, len(c.Counters))
			for k, v := range c.Counters {
				if v != 0 {
					kinds = append(kinds, fmt.Sprintf("%s=%d", k, v))
				}
			}
			sort.Strings(kinds)
			out = append(out, fmt.Sprintf("%s %d/%d %v tapped=%v indestructible=%v", c.Name, c.CurrentPower(), c.CurrentToughness(), kinds, c.Tapped,
				slices.Contains(c.Effective().Abilities, "indestructible")))
		}
	})
	sort.Strings(out)
	for i, p := range g.Seats {
		out = append(out, fmt.Sprintf("P%d life %d hand %d", i, p.Life, len(p.Hand.Cards)))
	}
	return asked, why, strings.Join(out, "\n")
}

func TestLifegainRowsBesideAnotherPayoffDoNotAsk8817(t *testing.T) {
	parallelUnlessRace(t)
	pridemate := []string{"Ajani's Pridemate"}
	bat := t8817Bear("My Bat", "Creature — Bat")
	spiderLand := t8817Card{name: "My Web", typeLine: "Land — Spider"}
	for _, tc := range []struct {
		name  string
		gain  int
		aims  []string
		cards []t8817Card
		want  []string // lines the board ends with
	}{
		{"Blech, Pridemate", 1, nil, []t8817Card{t8817Blech, t8817Pridemate, bat, spiderLand}, []string{
			"Blech, Loafing Pest 4/5 [+1/+1=1]", "Ajani's Pridemate 3/3 [+1/+1=1]", "My Bat 3/3 [+1/+1=1]", "My Web 1/1 [+1/+1=1]"}},
		{"Blech, Archangel", 1, nil, []t8817Card{t8817Blech, t8817Archangel, bat}, []string{
			"Blech, Loafing Pest 5/6 [+1/+1=2]", "Archangel of Thune 4/5 [+1/+1=1]", "My Bat 4/4 [+1/+1=2]"}},
		{"Blech, Pridemate, Urborg", 1, nil, []t8817Card{t8817Blech, t8817Pridemate, t8817Urborg}, []string{"Blech, Loafing Pest 4/5 [+1/+1=1]"}},
		{"Blech, a Cat maker", 1, nil, []t8817Card{t8817Blech, t8817Healer}, []string{"Blech, Loafing Pest 4/5 [+1/+1=1]"}},
		{"Spider-Man on Pridemate, Pridemate", 1, pridemate, []t8817Card{t8817Spider, t8817Pridemate}, []string{
			"Ajani's Pridemate 4/4 [+1/+1=2] tapped=false indestructible=true"}},
		{"Spider-Man on Pridemate, Archangel", 1, pridemate, []t8817Card{t8817Spider, t8817Archangel, t8817Pridemate}, []string{
			"Ajani's Pridemate 5/5 [+1/+1=3] tapped=false indestructible=true"}},
		{"Heroic Feast on two, Pridemate", 2, []string{"Ajani's Pridemate", "My Bat"}, []t8817Card{t8817Feast, t8817Pridemate, bat}, []string{
			"Ajani's Pridemate 4/4 [+1/+1=2]", "My Bat 3/3 [+1/+1=1]"}},
		{"Heroic Feast on two, Archangel", 2, []string{"Archangel of Thune", "My Bat"}, []t8817Card{t8817Feast, t8817Archangel, bat}, []string{
			"Archangel of Thune 5/6 [+1/+1=2]", "My Bat 4/4 [+1/+1=2]"}},
		{"White Mage on Pridemate, Pridemate", 1, pridemate, []t8817Card{t8817Mage, t8817Pridemate}, []string{"Ajani's Pridemate 4/4 [+1/+1=2]"}},
		{"White Mage with a full party, Pridemate", 1, pridemate, append(t8817Party(), t8817Mage, t8817Pridemate), []string{"Ajani's Pridemate 6/6 [+1/+1=4]"}},
		{"White Mage with a full party, Archangel", 1, []string{"My Rogue"}, append(t8817Party(), t8817Mage, t8817Archangel), []string{"My Rogue 6/6 [+1/+1=4]"}},
		{"Prize Pig below three, Pridemate", 2, nil, []t8817Card{t8817Pig, t8817Pridemate}, []string{"Prize Pig 0/3 [ribbon=2] tapped=true", "Ajani's Pridemate 3/3 [+1/+1=1]"}},
		{"Prize Pig reaching three, Pridemate", 3, nil, []t8817Card{t8817Pig, t8817Pridemate}, []string{"Prize Pig 0/3 [] tapped=false", "Ajani's Pridemate 3/3 [+1/+1=1]"}},
		{"Prize Pig reaching three, Blech", 3, nil, []t8817Card{t8817Pig, t8817Blech}, []string{"Prize Pig 0/3 [] tapped=false", "Blech, Loafing Pest 4/5 [+1/+1=1]"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			asked, why, got := t8817Run(t, game.TriggerOrderWhenItMatters, false, tc.gain, tc.aims, tc.cards...)
			if asked != 0 {
				t.Fatalf("asked %d times: %q", asked, why)
			}
			for _, w := range tc.want {
				if !strings.Contains(got, w) {
					t.Errorf("no %q in:\n%s", w, got)
				}
			}
			for _, reversed := range []bool{false, true} {
				n, _, end := t8817Run(t, game.TriggerOrderAlways, reversed, tc.gain, tc.aims, tc.cards...)
				if n == 0 {
					t.Error("\"always ask\" did not ask, so this compares nothing")
				}
				if end != got {
					t.Errorf("reversed=%v ends differently:\n%s\nwant:\n%s", reversed, end, got)
				}
			}
		})
	}
}

func TestLifegainRowsBesideAReaderOrWriterStillAsk8817(t *testing.T) {
	parallelUnlessRace(t)
	for _, tc := range []struct {
		name  string
		gain  int
		aims  []string
		cards []t8817Card
		// differs is set when the two orders end differently, which is
		// what the prompt is for. The others are asked about because the
		// check does not try to prove them equal.
		differs bool
	}{
		// Every creature is a Pest: the Cat made first gets a counter.
		{"Blech, a maker of a creature of every type", 1, nil, []t8817Card{t8817Blech, t8817Healer, t8817Maskwood}, true},
		// A counter can turn a creature into something else.
		{"Blech, a type by counters", 1, nil, []t8817Card{t8817Blech, t8817Pridemate, t8817Flesh}, false},
		// The Cat is every party member, so it completes the party.
		{"White Mage, a maker of a creature of every type", 1, []string{"The Destined White Mage"},
			[]t8817Card{t8817Mage, t8817Healer, t8817Maskwood, t8817Bear("My Bear", "Creature — Bear")}, true},
		// The counter carries Voice over four, which gives it flying.
		{"Spider-Man on Voice crossing four", 1, []string{"Voice of the Blessed"}, []t8817Card{t8817Spider, t8817Pridemate, t8817Voice.with(game.CounterPlusOne, 3)}, false},
		{"Heroic Feast on Voice crossing four", 1, []string{"Voice of the Blessed"}, []t8817Card{t8817Feast, t8817Pridemate, t8817Voice.with(game.CounterPlusOne, 3)}, false},
		// Two items change the Pig.
		{"Prize Pig, Spider-Man on it", 1, []string{"Prize Pig"}, []t8817Card{t8817Pig, t8817Spider}, false},
		{"Prize Pig, Archangel's counter on it", 1, nil, []t8817Card{t8817Pig, t8817Archangel}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if asked, _, _ := t8817Run(t, game.TriggerOrderWhenItMatters, false, tc.gain, tc.aims, tc.cards...); asked == 0 {
				t.Fatal("not asked")
			}
			_, _, a := t8817Run(t, game.TriggerOrderAlways, false, tc.gain, tc.aims, tc.cards...)
			_, _, b := t8817Run(t, game.TriggerOrderAlways, true, tc.gain, tc.aims, tc.cards...)
			if tc.differs && a == b {
				t.Errorf("both orders end the same, so this is no reader:\n%s", a)
			}
		})
	}
}

// One Prize Pig's triggers for different amounts are not copies of one
// trigger: 3 then 1 leaves a ribbon, 1 then 3 leaves none.
func TestOnePrizePigAsksOnlyForDifferentAmounts8817(t *testing.T) {
	run := func(reversed bool, gains ...int) (asked, ribbons int) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		me.TriggerOrder = game.TriggerOrderWhenItMatters
		pig := effectstest.B21Push(g, me.ID, t8817Pig.name, t8817Pig.typeLine, effectstest.OracleByName(t8817Pig.name), 0, 3)
		effectstest.ToMain(t, g)
		g.WithWriteLock(func() {
			for _, n := range gains {
				if err := g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, n); err != nil {
					t.Fatal(err)
				}
			}
		})
		for i := 0; i < 100 && (len(g.PendingChoices) > 0 || !effectstest.StackFullyEmpty(g)); i++ {
			if len(g.PendingChoices) == 0 {
				if err := g.PassPriority(); err != nil {
					t.Fatal(err)
				}
				continue
			}
			c := g.PendingChoices[0]
			if c.Kind != game.PendingChoiceTriggerOrder {
				t.Fatalf("an unexpected %s prompt", c.Kind)
			}
			asked++
			order := slices.Clone(c.TriggerOrderIDs)
			if reversed {
				slices.Reverse(order)
			}
			if err := g.ResolveTriggerOrder(c.ID, c.Chooser, order); err != nil {
				t.Fatal(err)
			}
		}
		return asked, effectstest.CardByID(g, pig).Counters["ribbon"]
	}
	asked, a := run(false, 3, 1)
	_, b := run(true, 3, 1)
	if asked != 1 || a+b != 1 {
		t.Errorf("gains of 3 and 1: asked %d times, ribbons %d and %d, want one prompt and one ribbon in one order only", asked, a, b)
	}
	if asked, n := run(false, 1, 1); asked != 0 || n != 2 {
		t.Errorf("gains of 1 and 1: asked %d times, %d ribbons, want no prompt and two", asked, n)
	}
}
