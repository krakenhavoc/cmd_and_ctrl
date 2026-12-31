package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_cast_8833a_test.go — #8833: cast triggers whose
// amount comes off the spell or the turn's casts, that hurt "that player",
// and that offer "you may pay".

var types8833a = map[string]string{
	"Aetherflux Car":         "Artifact — Vehicle",
	"Aetherflux Reservoir":   "Artifact",
	"Crystal Rod":            "Artifact",
	"Eyes of the Watcher":    "Enchantment",
	"Geometric Nexus":        "Artifact",
	"Goblinslide":            "Enchantment",
	"Inexorable Tide":        "Enchantment",
	"Metallurgic Summonings": "Enchantment",
	"Minamo":                 "Enchantment",
	"Pyrostatic Pillar":      "Enchantment",
	"Shark Typhoon":          "Enchantment",
	"Skywise Teachings":      "Enchantment",
	"Song of the Worldsoul":  "Enchantment",
	"Spellshock":             "Enchantment",
}

// push8833a puts the named catalog card onto the battlefield under p.
func push8833a(g *game.Game, p *game.Player, name string) uuid.UUID {
	typ := types8833a[name]
	if typ == "" {
		typ = "Creature — Human Wizard"
	}
	return effectstest.PushCatalogPermanent(g, p.ID, name, typ, effectstest.OracleByName(name), false)
}

// castSorcery8833a puts a blue sorcery of that cost on the stack with no
// effect of its own.
func castSorcery8833a(t *testing.T, g *game.Game, me *game.Player, cost string, x int) uuid.UUID {
	t.Helper()
	c := game.Card{InstanceID: uuid.New(), Name: "Test Sorcery", TypeLine: "Sorcery", ManaCost: cost,
		Owner: me.ID, Controller: me.ID, Colors: []string{"U"}}
	me.Hand.PushTop(c)
	if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{XValue: x}); err != nil {
		t.Fatalf("casting a sorcery for %s: %v", cost, err)
	}
	return c.InstanceID
}

func card8833a(t *testing.T, g *game.Game, id uuid.UUID) game.Card {
	t.Helper()
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		t.Fatal("the permanent is gone")
	}
	return c
}

func tokens8833a(g *game.Game, controller uuid.UUID) (out []game.Card) {
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Controller == controller {
			out = append(out, c)
		}
	}
	return out
}

func TestCastAmountAndCasterRowsDoNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	noAsk8833(t, "Sorcery", types8833a,
		"Aetherflux Car", "Aetherflux Reservoir", "Eidolon of the Great Revel",
		"Erratic Cyclops", "Gandalf, Goblins' Bane", "Geometric Nexus",
		"Liesa, Shroud of Dusk", "Magebane Lizard", "Mai, Scornful Striker", "Manaplasm", "Metallurgic Summonings",
		"Minamo", "Papalymo Totolymo", "Prismari Apprentice", "Prismari Pianist", "Pyrostatic Pillar",
		"Ramos, Dragon Engine", "Rug of Smothering", "Ruric Thar, the Unbowed", "Shark Typhoon",
		"Soot Imp", "Spellshock", "Teval, Arbiter of Virtue", "Y'shtola, Night's Blessed")
	noAsk8833(t, "Creature — Bear", types8833a,
		"Aetherflux Car", "Aetherflux Reservoir", "Eidolon of the Great Revel", "Liesa, Shroud of Dusk",
		"Manaplasm", "Pyrostatic Pillar", "Ramos, Dragon Engine", "Rug of Smothering", "Soot Imp",
		"Spellshock", "Teval, Arbiter of Virtue")
	// A token could change what pays for a "you may pay", so those rows go
	// beside damage.
	for _, name := range []string{"Crystal Rod", "Eyes of the Watcher", "Goblinslide", "Skywise Teachings"} {
		t.Run(name, func(t *testing.T) {
			g, me := board8833(t, types8833a, name, "Firebrand Archer")
			if asked := cast8833(t, g, me, "Sorcery"); asked != nil {
				t.Errorf("asked: %q", asked.TriggerOrderWhy)
			}
		})
	}
}

func TestCastAmountRowsStillAskWhereTheOrderMatters(t *testing.T) {
	parallelUnlessRace(t)
	// Proliferate before or after the counters.
	for _, name := range []string{"Ramos, Dragon Engine", "Geometric Nexus"} {
		g, me := board8833(t, types8833a, name, "Inexorable Tide")
		castSorcery8833a(t, g, me, "{2}{U}", 0)
		if len(g.PendingChoices) == 0 || g.PendingChoices[0].Kind != game.PendingChoiceTriggerOrder {
			t.Errorf("%s beside Inexorable Tide: no order prompt", name)
		}
	}
	// Populate before or after the token.
	asks8833(t, "Sorcery", types8833a, "Shark Typhoon", "Song of the Worldsoul")
	asks8833(t, "Creature — Bear", types8833a, "Endrek Sahr, Master Breeder", "Song of the Worldsoul")
	// The scry can move the card the other trigger draws.
	asks8833(t, "Sorcery", types8833a, "Eyes of the Watcher", "Archmage Emeritus")
	// Gaining 1 first is what survives losing 3 at 3 life.
	t.Run("Aetherflux Reservoir beside Teval at 3 life", func(t *testing.T) {
		g, me := board8833(t, types8833a, "Aetherflux Reservoir", "Teval, Arbiter of Virtue")
		me.Life = 3
		if cast8833(t, g, me, "Sorcery") == nil {
			t.Error("no order prompt, and the order decides the game")
		}
	})
}

// Every number is the spell's own or the turn's.
func TestCastAmountOutcomes(t *testing.T) {
	parallelUnlessRace(t)
	t.Run("counters, pumps and life", func(t *testing.T) {
		g, me := board8833(t, nil)
		ramos := push8833a(g, me, "Ramos, Dragon Engine")
		nexus := push8833a(g, me, "Geometric Nexus")
		car := push8833a(g, me, "Aetherflux Car")
		cyclops := push8833a(g, me, "Erratic Cyclops")
		plasm := push8833a(g, me, "Manaplasm")
		push8833a(g, me, "Teval, Arbiter of Virtue")
		castSorcery8833a(t, g, me, "{X}{U}", 3)
		settle8833(t, g)
		if n := card8833a(t, g, ramos).Counters[game.CounterPlusOne]; n != 1 {
			t.Errorf("Ramos has %d counters, want 1 for a blue spell", n)
		}
		if n := card8833a(t, g, nexus).Counters[game.CounterCharge]; n != 4 {
			t.Errorf("Geometric Nexus has %d charge counters, want 4", n)
		}
		if n := card8833a(t, g, car).Counters[game.CounterCharge]; n != 16 {
			t.Errorf("Aetherflux Car has %d charge counters, want 16", n)
		}
		if c := card8833a(t, g, cyclops); c.CurrentPower() != 5 || c.CurrentToughness() != 1 {
			t.Errorf("Erratic Cyclops is %d/%d, want 5/1", c.CurrentPower(), c.CurrentToughness())
		}
		if c := card8833a(t, g, plasm); c.CurrentPower() != 5 || c.CurrentToughness() != 5 {
			t.Errorf("Manaplasm is %d/%d, want 5/5", c.CurrentPower(), c.CurrentToughness())
		}
		if me.Life != 36 {
			t.Errorf("Teval left me at %d life, want 36", me.Life)
		}
	})
	t.Run("a spell countered in response keeps its announced X", func(t *testing.T) {
		g, me := board8833(t, nil)
		plasm := push8833a(g, me, "Manaplasm")
		push8833a(g, me, "Teval, Arbiter of Virtue")
		spell := castSorcery8833a(t, g, me, "{X}{U}", 3)
		g.WithWriteLock(func() {
			if err := g.CounterTargetForEffect(spell); err != nil {
				t.Fatal(err)
			}
		})
		settle8833(t, g)
		if c := card8833a(t, g, plasm); c.CurrentPower() != 5 {
			t.Errorf("Manaplasm has power %d, want 5", c.CurrentPower())
		}
		if me.Life != 36 {
			t.Errorf("Teval left me at %d life, want 36", me.Life)
		}
	})
	t.Run("the turn's casts", func(t *testing.T) {
		g, me := board8833(t, nil)
		opp := g.Seats[1]
		push8833a(g, me, "Aetherflux Reservoir")
		push8833a(g, opp, "Rug of Smothering")
		push8833a(g, opp, "Aetherflux Reservoir")
		life := me.Life
		castSorcery8833a(t, g, me, "{U}", 0)
		settle8833(t, g)
		if me.Life != life {
			t.Errorf("after one spell I am at %d, want %d", me.Life, life)
		}
		push8833a(g, opp, "Magebane Lizard")
		castSorcery8833a(t, g, me, "{U}", 0)
		settle8833(t, g)
		// Gain 2, lose 2, take 2.
		if me.Life != life-2 || opp.Life != life {
			t.Errorf("after two spells we are at %d and %d, want %d and %d", me.Life, opp.Life, life-2, life)
		}
	})
	t.Run("X/X tokens, a 0/0 at mana value 0 included", func(t *testing.T) {
		for _, name := range []string{"Shark Typhoon", "Metallurgic Summonings"} {
			g, me := board8833(t, nil)
			push8833a(g, me, name)
			castSorcery8833a(t, g, me, "{2}{U}", 0)
			settle8833(t, g)
			made := tokens8833a(g, me.ID)
			if len(made) != 1 || made[0].CurrentPower() != 3 || made[0].CurrentToughness() != 3 {
				t.Errorf("%s made %+v, want one 3/3", name, made)
			}
			created := 0
			before := len(g.EventsThisTurn())
			castSorcery8833a(t, g, me, "{0}", 0)
			settle8833(t, g)
			for _, ev := range g.EventsThisTurn()[before:] {
				if ev.Kind == game.EventTokenCreated {
					created++
				}
			}
			if created != 1 {
				t.Errorf("%s at mana value 0: %d tokens created, want 1", name, created)
			}
		}
	})
	t.Run("the mana value 5 riders", func(t *testing.T) {
		for _, c := range []struct {
			cost             string
			tokens, counters int
		}{{"{2}{U}", 1, 0}, {"{4}{U}", 3, 1}} {
			g, me := board8833(t, nil)
			push8833a(g, me, "Prismari Pianist")
			apprentice := push8833a(g, me, "Prismari Apprentice")
			castSorcery8833a(t, g, me, c.cost, 0)
			settle8833(t, g)
			if n := len(tokens8833a(g, me.ID)); n != c.tokens {
				t.Errorf("%s: %d Elementals, want %d", c.cost, n, c.tokens)
			}
			if n := card8833a(t, g, apprentice).Counters[game.CounterPlusOne]; n != c.counters {
				t.Errorf("%s: %d counters on Prismari Apprentice, want %d", c.cost, n, c.counters)
			}
		}
	})
	t.Run("Endrek Sahr makes the spell's mana value in Thrulls", func(t *testing.T) {
		g, me := board8833(t, nil)
		push8833a(g, me, "Endrek Sahr, Master Breeder")
		cast8833(t, g, me, "Creature — Bear")
		if n := len(tokens8833a(g, me.ID)); n != 2 {
			t.Errorf("%d Thrulls, want 2", n)
		}
	})
}

// "That player" is the caster, never the permanent's controller.
func TestCasterRowsHitTheCaster(t *testing.T) {
	parallelUnlessRace(t)
	for name, want := range map[string]int{
		"Pyrostatic Pillar": 2, "Eidolon of the Great Revel": 2, "Ruric Thar, the Unbowed": 6, "Spellshock": 2,
		"Soot Imp": 1, "Mai, Scornful Striker": 2, "Liesa, Shroud of Dusk": 2,
	} {
		g, me := board8833(t, nil)
		opp := g.Seats[1]
		push8833a(g, opp, name)
		mine, theirs := me.Life, opp.Life
		castSorcery8833a(t, g, me, "{2}{U}", 0)
		settle8833(t, g)
		if me.Life != mine-want {
			t.Errorf("%s: I went from %d to %d, want %d less", name, mine, me.Life, want)
		}
		if opp.Life != theirs {
			t.Errorf("%s: its controller went from %d to %d", name, theirs, opp.Life)
		}
	}
	g, me := board8833(t, nil)
	push8833a(g, g.Seats[1], "Minamo")
	mine, theirs := me.Hand.Size(), g.Seats[1].Hand.Size()
	castSorcery8833a(t, g, me, "{U}", 0)
	settle8833(t, g)
	if me.Hand.Size() != mine+1 || g.Seats[1].Hand.Size() != theirs {
		t.Errorf("Minamo: hands went from %d and %d to %d and %d, want only mine one larger", mine, theirs, me.Hand.Size(), g.Seats[1].Hand.Size())
	}
}

func TestDamageThenLifeRows(t *testing.T) {
	for name, want := range map[string][2]int{
		"Papalymo Totolymo": {1, 1}, "Y'shtola, Night's Blessed": {2, 2}, "Gandalf, Goblins' Bane": {1, 0},
	} {
		g, me := board8833(t, nil)
		id := push8833a(g, me, name)
		mine, theirs := me.Life, g.Seats[1].Life
		castSorcery8833a(t, g, me, "{2}{U}", 0)
		settle8833(t, g)
		for _, p := range g.Seats[1:] {
			if p.Life != theirs-want[0] {
				t.Errorf("%s: an opponent is at %d, want %d", name, p.Life, theirs-want[0])
			}
		}
		if me.Life != mine+want[1] {
			t.Errorf("%s: I am at %d, want %d", name, me.Life, mine+want[1])
		}
		if power := card8833a(t, g, id).CurrentPower(); name == "Gandalf, Goblins' Bane" && power != 2 {
			t.Errorf("Gandalf has power %d, want 2", power)
		}
	}
}

// "You may pay" does nothing unpaid and its one thing when paid.
func TestCastMayPayRows(t *testing.T) {
	parallelUnlessRace(t)
	for _, name := range []string{"Goblinslide", "Skywise Teachings", "Crystal Rod", "Eyes of the Watcher"} {
		for _, pay := range []bool{false, true} {
			g, me := board8833(t, nil)
			push8833a(g, me, name)
			castSorcery8833a(t, g, me, "{U}", 0)
			life, asked, scried := me.Life, 0, 0
			for i := 0; i < 60 && (len(g.PendingChoices) > 0 || !effectstest.StackFullyEmpty(g) || len(g.PendingTriggers) > 0); i++ {
				if len(g.PendingChoices) == 0 {
					if err := g.PassPriority(); err != nil {
						t.Fatal(err)
					}
					continue
				}
				c := g.PendingChoices[0]
				var err error
				switch c.Kind {
				case game.PendingChoicePayUnless:
					asked++
					if pay {
						effectstest.AddPool(t, g, me.ID, "{U}{U}")
					}
					err = g.ResolvePayUnless(c.ID, c.Chooser, pay)
				case game.PendingChoiceScry:
					scried = len(c.ScryCards)
					err = g.ResolveScry(c.ID, c.Chooser, nil, c.ScryCards)
				default:
					t.Fatalf("%s: a %q prompt", name, c.Kind)
				}
				if err != nil {
					t.Fatalf("%s: %v", name, err)
				}
			}
			tokens, gained := len(tokens8833a(g, me.ID)), me.Life-life
			want := [3]int{}
			if pay {
				want = map[string][3]int{"Goblinslide": {1, 0, 0}, "Skywise Teachings": {1, 0, 0},
					"Crystal Rod": {0, 1, 0}, "Eyes of the Watcher": {0, 0, 2}}[name]
			}
			if got := [3]int{tokens, gained, scried}; asked != 1 || got != want {
				t.Errorf("%s, paid %v: asked %d times, tokens, life and scry %v, want %v", name, pay, asked, got, want)
			}
		}
	}
}
