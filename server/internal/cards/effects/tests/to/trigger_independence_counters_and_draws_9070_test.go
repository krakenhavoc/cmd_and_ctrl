package teststo

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_counters_and_draws_9070_test.go — #9070 (the trig114
// audit), groups 3 and 4: hand-written counter, draw and life closures now
// declare what they do, so a batch they sit in with items that touch none
// of it goes on with no prompt.

func TestThe9070CounterAndDrawRowsDeclareAFootprint(t *testing.T) {
	parallelUnlessRace(t)
	const (
		self   = game.FootprintCounterOnSource
		target = game.FootprintCounterOnTargets
		draw   = game.FootprintDraw
		cond   = game.FootprintCondition
	)
	for _, c := range []struct {
		name string
		row  int
		want []game.FootprintKind
	}{
		{"Duskshell Crawler", 0, []game.FootprintKind{target}},
		{"Bristly Bill, Spine Sower", 0, []game.FootprintKind{target}},
		{"Wizard Class", 1, []game.FootprintKind{target}},
		{"Singer of Swift Rivers", 0, []game.FootprintKind{target}},
		{"Perrie, the Pulverizer", 0, []game.FootprintKind{target}},
		{"Tireless Tracker", 1, []game.FootprintKind{self}},
		{"Salt Road Ambushers", 0, []game.FootprintKind{game.FootprintCounterOnSubject}},
		{"Exemplar of Light", 0, []game.FootprintKind{self}},
		{"Skeleton Scavengers", 0, []game.FootprintKind{self}},
		{"Pests of Honor", 0, []game.FootprintKind{cond, self}},
		{"Legolas Greenleaf", 0, []game.FootprintKind{self}},
		{"Undergrowth Champion", 0, []game.FootprintKind{self}},
		{"Deathbringer Thoctar", 0, []game.FootprintKind{self}},
		{"Scavenger Drake", 0, []game.FootprintKind{self}},
		{"Jett Reno, Problem Solver", 1, []game.FootprintKind{self}},
		{"Neva, Stalked by Nightmares", 1, []game.FootprintKind{self, game.FootprintScry}},
		{"Tactical Officer", 0, []game.FootprintKind{self, game.FootprintUntapSource}},
		{"Runic Armasaur", 0, []game.FootprintKind{draw}},
		{"Y'shtola, Night's Blessed", 0, []game.FootprintKind{cond, draw}},
		{"Horn of Greed", 0, []game.FootprintKind{game.FootprintCasterDraws}},
		{"Dusk Legion Zealot", 0, []game.FootprintKind{draw, game.FootprintLoseLife}},
		{"Phyrexian Rager", 0, []game.FootprintKind{draw, game.FootprintLoseLife}},
		{"Clattering Augur", 0, []game.FootprintKind{draw, game.FootprintLoseLife}},
		{"Scrawling Crawler", 0, []game.FootprintKind{game.FootprintDrawEachPlayer}},
		{"Stormfist Crusader", 0, []game.FootprintKind{game.FootprintDrawEachPlayer, game.FootprintLoseLife, game.FootprintLoseLifeEachOpponent}},
		{"Lamentation", 0, []game.FootprintKind{game.FootprintDestroyTargets, game.FootprintGainLife}},
		// The counter, then a card played off a power read after it.
		{"Fight Rigging", 1, nil},
	} {
		rows := game.CatalogTriggers(effectstest.OracleByName(c.name))
		if len(rows) <= c.row {
			t.Errorf("%s: %d rows, want row %d", c.name, len(rows), c.row)
			continue
		}
		var got []game.FootprintKind
		for _, s := range rows[c.row].Footprint {
			got = append(got, s.Kind)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s, row %d declares %v, want %v", c.name, c.row, got, c.want)
		}
	}
}

// t9070 is a batch of two or more triggers: what is on the battlefield,
// and what makes them trigger.
type t9070 struct {
	name  string
	cards []string
	act   func(t *testing.T, g *game.Game, me *game.Player)
}

func t9070Cast(name, typeLine string) func(*testing.T, *game.Game, *game.Player) {
	return func(t *testing.T, g *game.Game, _ *game.Player) {
		effectstest.CastCatalogSpell(t, g, name, typeLine, effectstest.OracleByName(name), nil)
	}
}

func t9070Upkeep(t *testing.T, g *game.Game, _ *game.Player) { toMyNextUpkeep(t, g) }

func t9070Land(t *testing.T, g *game.Game, _ *game.Player) { playAForest(t, g) }

// t9070EndStep has seat lose n life, then goes to the end step.
func t9070EndStep(seat, n, left int) func(*testing.T, *game.Game, *game.Player) {
	return func(t *testing.T, g *game.Game, _ *game.Player) {
		p := g.Seats[seat]
		p.Life = left + n
		g.WithWriteLock(func() {
			if err := g.ChangePlayerLifeForEffect(uuid.Nil, p.ID, -n); err != nil {
				t.Fatal(err)
			}
		})
		effectstest.AdvanceToEndStep(t, g)
	}
}

// run plays the batch with the given preference, resolving it in the
// order offered or its reverse, targeting my Bear or else the first
// candidate, and returns the first order prompt and what the game looks
// like once it has settled.
func (b t9070) run(t *testing.T, mode game.TriggerOrderMode, reverse bool) (*game.PendingChoice, string) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMain(t, g)
	for _, p := range g.Seats {
		p.TriggerOrder = mode
	}
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.PushVanillaCreature(g, g.Seats[1].ID, "Their Bear", 2, 2)
	for _, n := range b.cards {
		pushUpkeepCard(t, g, me, n, "Creature — Test")
	}
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			// Room for the damage the batches deal.
			if c := &g.Battlefield.Cards[i]; c.Name != "Bear" && c.Name != "Their Bear" {
				c.Power, c.Toughness = 1, 5
			}
		}
	})
	b.act(t, g, me)
	var asked *game.PendingChoice
	for i := 0; i < 128; i++ {
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			var err error
			switch c.Kind {
			case game.PendingChoiceTriggerOrder:
				if asked == nil {
					cp := *c
					asked = &cp
				}
				ids := slices.Clone(c.TriggerOrderIDs)
				if reverse {
					slices.Reverse(ids)
				}
				err = g.ResolveTriggerOrder(c.ID, c.Chooser, ids)
			case game.PendingChoicePickTarget:
				pick := c.PickTargetCards[0]
				if slices.Contains(c.PickTargetCards, bear) {
					pick = bear
				}
				err = g.ResolvePickTargets(c.ID, c.Chooser, effectstest.CardRefs(pick))
			case game.PendingChoiceTriggerPrompt:
				err = g.ResolveTriggerPrompt(c.ID, c.Chooser, true)
			case game.PendingChoiceSearchLibrary:
				err = g.ResolveSearchLibrary(c.ID, c.Chooser, nil)
			case game.PendingChoiceScry:
				err = g.ResolveScry(c.ID, c.Chooser, c.ScryCards, nil)
			default:
				t.Fatalf("a %q prompt this test does not answer", c.Kind)
			}
			if err != nil {
				t.Fatalf("answering %q: %v", c.Kind, err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return asked, t9070State(g)
		}
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	t.Fatal("the stack did not settle")
	return nil, ""
}

func t9070State(g *game.Game) string {
	var out []string
	for i, p := range g.Seats {
		out = append(out, fmt.Sprintf("seat %d: life %d, hand %d, library %d, graveyard %d, out %v",
			i, p.Life, p.Hand.Size(), p.Library.Size(), p.Graveyard.Size(), p.Eliminated))
	}
	var perms []string
	for _, c := range g.Battlefield.Cards {
		perms = append(perms, fmt.Sprintf("%s %v tapped %v counters %v damage %d", c.Name, c.Controller == g.Seats[0].ID, c.Tapped, c.Counters, c.DamageMarked))
	}
	sort.Strings(perms)
	return strings.Join(append(out, perms...), "\n")
}

var t9070Independent = []t9070{
	{"Duskshell Crawler and Soul Warden", []string{"Soul Warden"}, t9070Cast("Duskshell Crawler", "Creature — Insect")},
	{"Bristly Bill and Tunneling Geopede", []string{"Bristly Bill, Spine Sower", "Tunneling Geopede"}, t9070Land},
	{"Wizard Class and Psychosis Crawler's drain", []string{"Wizard Class", "Psychosis Crawler"},
		func(t *testing.T, g *game.Game, me *game.Player) {
			g.WithWriteLock(func() {
				for i := range g.Battlefield.Cards {
					if c := &g.Battlefield.Cards[i]; c.Name == "Wizard Class" {
						c.TypeLine, c.ClassLevel = "Enchantment — Class", 3
					}
				}
				if err := g.DrawNForEffect(me.ID, 1); err != nil {
					t.Fatal(err)
				}
			})
		}},
	{"Singer of Swift Rivers and Soul Warden", []string{"Soul Warden"}, t9070Cast("Singer of Swift Rivers", "Creature — Merfolk Bard")},
	{"Tireless Tracker's counter and Mirkwood Bats", []string{"Tireless Tracker", "Mirkwood Bats"},
		func(t *testing.T, g *game.Game, me *game.Player) {
			clue := effectstest.PushToken(g, me.ID, effects.ClueToken())
			g.WithWriteLock(func() {
				if err := g.SacrificePermanentForEffect(clue); err != nil {
					t.Fatal(err)
				}
			})
		}},
	{"Salt Road Ambushers and Secret Plans", []string{"Salt Road Ambushers", "Secret Plans"},
		func(t *testing.T, g *game.Game, me *game.Player) {
			id := effectstest.S36CastFaceDown(t, g, "Ainok Bond-Kin", "Creature — Dog Shaman", effectstest.S36AinokOracle, "megamorph", 2, 1)
			effectstest.S36TurnUp(t, g, me, id, "G", "C")
		}},
	{"Legolas Greenleaf and Soul Warden", []string{"Legolas Greenleaf", "Soul Warden"}, t9070Cast("Isamaru, Hound of Konda", "Legendary Creature — Dog")},
	{"two Runic Armasaurs", []string{"Runic Armasaur", "Runic Armasaur"},
		func(t *testing.T, g *game.Game, _ *game.Player) {
			opp := g.Seats[1]
			wilds := effectstest.PushCatalogPermanent(g, opp.ID, "Evolving Wilds", "Land", effectstest.OracleByName("Evolving Wilds"), false)
			if err := g.ActivateCatalogAbility(opp.ID, wilds, 0, game.ActivateAbilityParams{}); err != nil {
				t.Fatal(err)
			}
		}},
	{"Horn of Greed and Tunneling Geopede", []string{"Horn of Greed", "Tunneling Geopede"}, t9070Land},
	{"Dusk Legion Zealot and Soul Warden", []string{"Soul Warden"}, t9070Cast("Dusk Legion Zealot", "Creature — Vampire Soldier")},
	{"Scrawling Crawler and Bitterblossom", []string{"Scrawling Crawler", "Bitterblossom"}, t9070Upkeep},
	{"Stormfist Crusader and Phyrexian Arena", []string{"Stormfist Crusader", "Phyrexian Arena"}, t9070Upkeep},
	{"Stormfist Crusader and Scrawling Crawler", []string{"Stormfist Crusader", "Scrawling Crawler"}, t9070Upkeep},
	{"Y'shtola after my 4 and God-Pharaoh's Statue", []string{"Y'shtola, Night's Blessed", "God-Pharaoh's Statue"}, t9070EndStep(0, 4, 20)},
	{"Y'shtola after an opponent's 4 and God-Pharaoh's Statue", []string{"Y'shtola, Night's Blessed", "God-Pharaoh's Statue"}, t9070EndStep(1, 4, 20)},
	// The Statue takes the only player who lost 4 out of the game, and they
	// still count (#9752, CR 800.4i).
	{"Y'shtola and the Statue's last point", []string{"Y'shtola, Night's Blessed", "God-Pharaoh's Statue"}, t9070EndStep(1, 4, 1)},
	{"Lamentation and Soul Warden", []string{"Soul Warden"}, t9070Cast("Lamentation", "Creature — Elemental Incarnation")},
}

func TestThe9070RowsDoNotAskBesideWhatTheyCannotTouch(t *testing.T) {
	parallelUnlessRace(t)
	for _, b := range t9070Independent {
		t.Run(b.name, func(t *testing.T) {
			asked, plain := b.run(t, game.TriggerOrderWhenItMatters, false)
			if asked != nil {
				t.Errorf("asked: %q", asked.TriggerOrderWhy)
			}
			always, one := b.run(t, game.TriggerOrderAlways, false)
			if always == nil {
				t.Fatal("no batch of two triggers formed, so this tests nothing")
			}
			_, other := b.run(t, game.TriggerOrderAlways, true)
			if one != other {
				t.Errorf("the two orders end differently:\n%s\n---\n%s", one, other)
			}
			if plain != one {
				t.Errorf("the unasked batch ends differently:\n%s\n---\n%s", plain, one)
			}
		})
	}
}

func TestThe9070RowsStillAskWhereTheOrderCanShow(t *testing.T) {
	parallelUnlessRace(t)
	for _, b := range []t9070{
		// The damage is dealt to the creature the counter is put on.
		{"Duskshell Crawler's counter on itself and Marauding Raptor", []string{"Marauding Raptor"},
			func(t *testing.T, g *game.Game, _ *game.Player) {
				g.WithWriteLock(func() {
					g.Battlefield.Cards = slices.DeleteFunc(g.Battlefield.Cards, func(c game.Card) bool { return c.Name != "Marauding Raptor" })
				})
				t9070Cast("Duskshell Crawler", "Creature — Insect")(t, g, nil)
			}},
		// A scry before the draw changes the card drawn.
		{"Scrawling Crawler and Thassa", []string{"Scrawling Crawler", "Thassa, God of the Sea"}, t9070Upkeep},
		{"Stormfist Crusader and Thassa", []string{"Stormfist Crusader", "Thassa, God of the Sea"}, t9070Upkeep},
		// The one card in my library, or none: whether I'm still there for
		// the life depends on the order.
		{"Dusk Legion Zealot on an empty library and Soul Warden", []string{"Soul Warden"},
			func(t *testing.T, g *game.Game, me *game.Player) {
				me.Library.Cards = nil
				t9070Cast("Dusk Legion Zealot", "Creature — Vampire Soldier")(t, g, me)
			}},
		// Its own draw watches the counter.
		{"Exemplar of Light and Marauding Blight-Priest", []string{"Exemplar of Light", "Marauding Blight-Priest"},
			func(t *testing.T, g *game.Game, me *game.Player) {
				g.WithWriteLock(func() {
					if err := g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 1); err != nil {
						t.Fatal(err)
					}
				})
			}},
	} {
		t.Run(b.name, func(t *testing.T) {
			if asked, _ := b.run(t, game.TriggerOrderWhenItMatters, false); asked == nil {
				t.Error("the batch did not ask")
			}
		})
	}
}
