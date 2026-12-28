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

// trigger_order_dies_return_entry_8297_test.go — #8297. A persist or
// undying return is read together with the returning card's own "When this
// enters" trigger, so Wrath of God over Kitchen Finks and Blood Artist asks
// for no order. Each no-prompt board is also run with "always ask", in both
// orders, to show the order changes nothing, and the boards that must ask
// are pinned.

// t8297Card is one permanent the active player controls. A name starting
// with "My " has no catalog row.
type t8297Card struct {
	name, typeLine string
	power, tough   int
	keywords       []string
	owner, control int // seats, counted from the active player
}

func (c t8297Card) with(keyword string) t8297Card {
	c.keywords = append(slices.Clone(c.keywords), keyword)
	return c
}

func (c t8297Card) ownedBy(seat int) t8297Card {
	c.owner = seat
	return c
}

func (c t8297Card) under(seat int) t8297Card {
	c.owner, c.control = seat, seat
	return c
}

func t8297Creature(name, sub string, power, tough int) t8297Card {
	return t8297Card{name: name, typeLine: "Creature — " + sub, power: power, tough: tough}
}

var (
	t8297Finks     = t8297Creature("Kitchen Finks", "Ouphe", 3, 2)
	t8297Messenger = t8297Creature("Geralf's Messenger", "Zombie", 3, 2)
	t8297Redcap    = t8297Creature("Murderous Redcap", "Goblin Assassin", 2, 2)
	t8297Artist    = t8297Creature("Blood Artist", "Vampire", 0, 1)
	t8297Reaper    = t8297Creature("Midnight Reaper", "Zombie Knight", 3, 2)
	t8297Wolf      = t8297Creature("Young Wolf", "Wolf", 1, 1)
	t8297Bear      = t8297Creature("My Bear", "Bear", 2, 2)
)

func t8297Enchantment(name string) t8297Card { return t8297Card{name: name, typeLine: "Enchantment"} }

// t8297Order puts a batch's items in an order.
type t8297Order func(g *game.Game, ids []uuid.UUID) []uuid.UUID

func t8297Offered(_ *game.Game, ids []uuid.UUID) []uuid.UUID { return ids }

func t8297Reversed(_ *game.Game, ids []uuid.UUID) []uuid.UUID {
	out := slices.Clone(ids)
	slices.Reverse(out)
	return out
}

// t8297Split puts the dies-returns before the other items, or after them.
func t8297Split(returnsFirst bool) t8297Order {
	return func(g *game.Game, ids []uuid.UUID) []uuid.UUID {
		returns := map[uuid.UUID]bool{}
		g.ReadSnapshot(func() {
			for _, it := range g.PendingTriggers {
				if it != nil && strings.HasSuffix(it.Body, "/return") {
					returns[it.ID] = true
				}
			}
		})
		out := slices.Clone(ids)
		slices.SortStableFunc(out, func(a, b uuid.UUID) int {
			switch {
			case returns[a] == returns[b]:
				return 0
			case returns[a] == returnsFirst:
				return -1
			}
			return 1
		})
		return out
	}
}

type t8297Board struct {
	life    int // the active player's, 0 for the usual total
	oppLife int // the next player's, the one every target pick names
	cards   []t8297Card
}

func t8297On(cards ...t8297Card) t8297Board { return t8297Board{cards: cards} }

// t8297Run casts Wrath of God over the board and runs the stack out,
// answering an order prompt with order. It returns the order prompts
// the active player saw, the first one's sentence, and the end state.
func t8297Run(t *testing.T, mode game.TriggerOrderMode, order t8297Order, b t8297Board) (int, string, string) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	seat := func(n int) *game.Player { return g.Seats[(g.Turn.ActiveSeat+n)%len(g.Seats)] }
	me, opp := seat(0), seat(1)
	for _, p := range g.Seats {
		p.TriggerOrder = mode
	}
	for _, c := range b.cards {
		oracle := ""
		if !strings.HasPrefix(c.name, "My ") {
			if oracle = effectstest.OracleByName(c.name); oracle == "" {
				t.Fatalf("%s is not in the catalog", c.name)
			}
		}
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: c.name, TypeLine: c.typeLine, OracleID: oracle, Power: c.power, Toughness: c.tough,
			Keywords: c.keywords, Owner: seat(c.owner).ID, Controller: seat(c.control).ID,
		})
	}
	effectstest.ToMain(t, g)
	if b.life > 0 {
		me.Life = b.life
	}
	if b.oppLife > 0 {
		opp.Life = b.oppLife
	}
	effectstest.CastCatalogSpell(t, g, "Wrath of God", "Sorcery", effectstest.WrathOfGodOracle, nil)
	asked, why := 0, ""
	for i := 0; ; i++ {
		if i > 400 {
			t.Fatal("the stack never settled")
		}
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			var err error
			switch c.Kind {
			case game.PendingChoiceTriggerOrder:
				if c.Chooser == me.ID {
					if asked++; asked == 1 {
						why = c.TriggerOrderWhy
					}
				}
				err = g.ResolveTriggerOrder(c.ID, c.Chooser, order(g, c.TriggerOrderIDs))
			case game.PendingChoicePickTarget:
				err = g.ResolvePickTarget(c.ID, c.Chooser, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID})
			case game.PendingChoiceScry:
				err = g.ResolveScry(c.ID, c.Chooser, c.ScryCards, nil)
			case game.PendingChoiceSurveil:
				err = g.ResolveSurveil(c.ID, c.Chooser, c.ScryCards, nil)
			default:
				// A prompt of a board that already asked for its order.
				if asked == 0 {
					t.Fatalf("an unexpected %s prompt", c.Kind)
				}
				return asked, why, ""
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
			out = append(out, fmt.Sprintf("%s %d/%d +%d -%d tapped=%v", c.Name, c.CurrentPower(), c.CurrentToughness(),
				c.Counters[game.CounterPlusOne], c.Counters[game.CounterMinusOne], c.Tapped))
		}
	})
	sort.Strings(out)
	for i := range g.Seats {
		p := seat(i)
		var yard []string
		for _, c := range p.Graveyard.Cards {
			yard = append(yard, c.Name)
		}
		sort.Strings(yard)
		out = append(out, fmt.Sprintf("P%d life %d hand %d library %d out=%v graveyard %v", i, p.Life, len(p.Hand.Cards), len(p.Library.Cards), p.Eliminated, yard))
	}
	return asked, why, strings.Join(out, "\n")
}

func TestADiesReturnWithItsOwnEntryTriggerDoesNotAsk8297(t *testing.T) {
	const undying, persist = game.KeywordUndying, game.KeywordPersist
	for _, tc := range []struct {
		name  string
		board t8297Board
		want  []string
	}{
		// Two drains, a gain of 2.
		{"Finks, Blood Artist", t8297On(t8297Finks, t8297Artist), []string{"Kitchen Finks 2/1 +0 -1", "P0 life 44", "P1 life 38"}},
		{"Finks, Young Wolf", t8297On(t8297Finks, t8297Wolf), []string{"Kitchen Finks 2/1", "Young Wolf 2/2 +1", "P0 life 42"}},
		{"Finks, Reaper", t8297On(t8297Finks, t8297Reaper), []string{"Kitchen Finks 2/1", "P0 life 40"}},
		// Three deaths and a gain, with the total too high to matter.
		{"Finks, Reaper, Blood Artist", t8297On(t8297Finks, t8297Reaper, t8297Artist), []string{"P0 life 42", "P1 life 37"}},
		// Sanguine Bond outlives the wipe. Its trigger off each gain is
		// read as part of the batch (#8553).
		{"Finks, Blood Artist, Sanguine Bond", t8297On(t8297Finks, t8297Artist, t8297Enchantment("Sanguine Bond")), []string{"P0 life 44", "P1 life 34"}},
		{"Finks, Reaper at 5", t8297Board{life: 5, cards: []t8297Card{t8297Finks, t8297Reaper}}, []string{"P0 life 5"}},
		{"Messenger, Blood Artist", t8297On(t8297Messenger, t8297Artist), []string{"Geralf's Messenger 4/3 +1 -0 tapped=true", "P0 life 42", "P1 life 36"}},
		// The other opponent can't be targeted in any order (#8440).
		{"Messenger, Blood Artist, a hexproof opponent", t8297On(t8297Messenger, t8297Artist, t8297Enchantment("Leyline of Sanctity").under(2)),
			[]string{"Geralf's Messenger 4/3 +1 -0 tapped=true", "P0 life 42", "P1 life 36"}},
		{"Messenger, Finks", t8297On(t8297Messenger, t8297Finks), []string{"Geralf's Messenger 4/3", "Kitchen Finks 2/1", "P0 life 42", "P1 life 38"}},
		{"two Messengers, Blood Artist", t8297On(t8297Messenger, t8297Messenger, t8297Artist), []string{"P0 life 43", "P1 life 33"}},
		// An undying creature that draws, beside a drain and a gain.
		{"Omenspeaker, Blood Artist", t8297On(t8297Creature("Omenspeaker", "Human Wizard", 1, 3).with(undying), t8297Artist), []string{"Omenspeaker 2/4 +1", "P0 life 42"}},
		{"Elvish Visionary, Blood Artist", t8297On(t8297Creature("Elvish Visionary", "Elf Shaman", 1, 1).with(undying), t8297Artist),
			[]string{"Elvish Visionary 2/2 +1", "P0 life 42 hand 9 library 11"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			asked, why, got := t8297Run(t, game.TriggerOrderWhenItMatters, t8297Offered, tc.board)
			t.Logf("\n%s", got)
			if asked != 0 {
				t.Fatalf("asked %d times: %q", asked, why)
			}
			for _, w := range tc.want {
				if !strings.Contains(got, w) {
					t.Errorf("no %q in:\n%s", w, got)
				}
			}
			for i, order := range []t8297Order{t8297Offered, t8297Reversed, t8297Split(true), t8297Split(false)} {
				n, _, end := t8297Run(t, game.TriggerOrderAlways, order, tc.board)
				if n == 0 {
					t.Error("\"always ask\" did not ask, so this compares nothing")
				}
				if end != got {
					t.Errorf("order %d ends differently:\n%s\nwant:\n%s", i, end, got)
				}
			}
		})
	}
}

func (c t8297Card) only(keyword string) t8297Card {
	c.keywords = []string{keyword}
	return c
}

func TestADiesReturnWhoseEntryTriggerCanShowStillAsks8297(t *testing.T) {
	const undying, persist = game.KeywordUndying, game.KeywordPersist
	finksAndArtist := func(more ...t8297Card) t8297Board {
		return t8297On(append([]t8297Card{t8297Finks, t8297Artist}, more...)...)
	}
	for _, tc := range []struct {
		name  string
		board t8297Board
		// differs is set when the two orders end differently. The others
		// are asked about because the check does not prove them equal.
		differs bool
	}{
		// The two Reaper triggers leave 1 life, so no order kills here. The
		// owner's decision keeps this board asking: a player can respond
		// while the gain is still to come (entryGainNearLethalLocked).
		{"Finks, Reaper at 3", t8297Board{life: 3, cards: []t8297Card{t8297Finks, t8297Reaper}}, false},
		{"Finks, Reaper, a Bear at 3", t8297Board{life: 3, cards: []t8297Card{t8297Finks, t8297Reaper, t8297Bear}}, true},
		{"Finks, Reaper at 2", t8297Board{life: 2, cards: []t8297Card{t8297Finks, t8297Reaper}}, true},
		{"Redcap, Blood Artist", t8297On(t8297Redcap, t8297Artist), false},
		{"a scry on entry, Reaper draws from the same library", t8297On(t8297Creature("Omenspeaker", "Human Wizard", 1, 3).with(undying), t8297Reaper), false},
		{"Messenger, Reaper shows a card before the pick", t8297On(t8297Messenger, t8297Reaper), false},
		{"Messenger, an opponent the batch can take out", t8297Board{oppLife: 3, cards: []t8297Card{t8297Messenger, t8297Artist}}, false},
		{"Panharmonicon", finksAndArtist(t8297Card{name: "Panharmonicon", typeLine: "Artifact"}), false},
		{"Torpor Orb", finksAndArtist(t8297Card{name: "Torpor Orb", typeLine: "Artifact"}), false},
		{"Doubling Season kills it again", finksAndArtist(t8297Enchantment("Doubling Season")), false},
		{"Night of Souls' Betrayal and a death watcher", t8297On(t8297Finks, t8297Reaper, t8297Enchantment("Night of Souls' Betrayal"), t8297Enchantment("Dictate of Erebos").under(1)), false},
		// The same two, for a persist creature with no trigger of its own.
		{"a plain persist creature, Doubling Season", t8297On(t8297Bear.with(persist), t8297Artist, t8297Enchantment("Doubling Season")), false},
		{"a plain persist creature, Night of Souls' Betrayal", t8297On(t8297Creature("My Ogre", "Ogre", 3, 2).with(persist), t8297Reaper, t8297Enchantment("Night of Souls' Betrayal"), t8297Enchantment("Dictate of Erebos").under(1)), false},
		{"returns to another player", t8297On(t8297Finks.ownedBy(1), t8297Artist), false},
		{"Impact Tremors", finksAndArtist(t8297Enchantment("Impact Tremors")), false},
		{"an if on the entry", t8297On(t8297Creature("Bat Whisperer", "Vampire Druid", 2, 2).with(undying), t8297Artist), false},
		{"a search on entry", t8297On(t8297Creature("Solemn Simulacrum", "Golem", 2, 2).with(undying), t8297Artist), false},
		{"another trigger beside the entry", t8297On(t8297Creature("Ayara, First of Locthwain", "Elf Noble", 2, 3).with(persist), t8297Artist), false},
		{"Messenger, Psychic Battle watches the pick", t8297On(t8297Messenger, t8297Artist, t8297Enchantment("Psychic Battle").under(1)), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			asked, why, _ := t8297Run(t, game.TriggerOrderWhenItMatters, t8297Offered, tc.board)
			if asked == 0 {
				t.Error("not asked")
			}
			t.Logf("the prompt says %q", why)
			_, _, a := t8297Run(t, game.TriggerOrderAlways, t8297Split(true), tc.board)
			_, _, b := t8297Run(t, game.TriggerOrderAlways, t8297Split(false), tc.board)
			if tc.differs && a == b {
				t.Errorf("both orders end the same, so this is no reader:\n%s", a)
			}
		})
	}
}
