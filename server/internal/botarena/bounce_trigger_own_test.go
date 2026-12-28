package botarena_test

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// bounce_trigger_own_test.go — #9585 on a real engine (trig126). Man-o'-War
// and Mist Raven enter with "return target creature to its owner's hand".
// The opponents have only lands, so every legal target is the bot's own:
// Atraxa, its seven-mana commander, a one-mana Elf, a three-mana Ogre and
// the bouncer itself. The rows declare no purpose, every own pick was the
// flat OwnPermanentTarget, and the first listed went: the commander.

const (
	oracleManOWarArena   = "67a3541c-8408-40c8-b44f-90035b860f57"
	oracleMistRavenArena = "12654457-3aae-4046-a976-8e41c3f78927"
)

// bounceTriggerPick casts the bouncer on the bot's board, plus an
// opponent's Grizzly Bears when opposing is set, and returns the name of
// the permanent the heuristic with cfg picks for the enters trigger.
func bounceTriggerPick(t *testing.T, name, typeLine, oracle, cost string, opposing bool, cfg heuristic.Config) string {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	names := map[string]string{}
	put := func(owner uuid.UUID, c game.Card) {
		c.InstanceID = uuid.New()
		c.Owner, c.Controller = owner, owner
		c.KnownBy = map[uuid.UUID]bool{}
		for _, s := range g.Seats {
			c.KnownBy[s.ID] = true
		}
		g.Battlefield.PushTop(c)
		names[c.InstanceID.String()] = c.Name
	}
	put(me.ID, game.Card{Name: "Atraxa", TypeLine: "Legendary Creature — Phyrexian Angel Horror", ManaCost: "{3}{G}{W}{U}{B}",
		Power: 7, Toughness: 7, IsCommander: true, CommanderOf: me.ID})
	put(me.ID, game.Card{Name: "Elf", TypeLine: "Creature — Elf Druid", ManaCost: "{G}", Power: 1, Toughness: 1})
	put(me.ID, game.Card{Name: "Ogre", TypeLine: "Creature — Ogre", ManaCost: "{2}{R}", Power: 3, Toughness: 3})
	for k := 1; k < len(g.Seats); k++ {
		put(g.Seats[(g.Turn.ActiveSeat+k)%len(g.Seats)].ID, game.Card{Name: "Plains", TypeLine: "Basic Land — Plains"})
	}
	if opposing {
		put(g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear",
			ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	}
	src := effectstest.CastHoldCreature(t, g, name, typeLine, oracle, 2, 2)
	names[src.String()] = name
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.InstanceID == src {
			c.ManaCost = cost // CastHoldCreature casts it for free
		}
	}
	effectstest.B04WaitForPick(t, g, me.ID)
	in := aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(g), me.ID.String()), Seat: me.ID}
	pol := heuristic.NewWithConfig(cfg)
	in.Moves = legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderTargets: pol.TargetOrder(in), FullestTargetSets: pol.FullestTargetSets()})
	d, err := pol.Decide(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	if d.Index < 0 || d.Index >= len(in.Moves) {
		t.Fatalf("no pick: %+v", d)
	}
	var p struct{ Target *struct{ ID string } }
	if err := json.Unmarshal(in.Moves[d.Index].Params, &p); err != nil || p.Target == nil {
		t.Fatalf("%q is no target pick", in.Moves[d.Index].Label)
	}
	return names[p.Target.ID]
}

func TestABounceTriggerSparesTheBotsOwnCommander(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.BounceTriggerSparesOwn = false
	for _, c := range []struct{ name, typeLine, oracle, cost string }{
		{"Man-o'-War", "Creature — Jellyfish", oracleManOWarArena, "{2}{U}"},
		{"Mist Raven", "Creature — Bird", oracleMistRavenArena, "{2}{U}{U}"},
	} {
		t.Run(c.name, func(t *testing.T) {
			// The one-mana Elf is the cheapest to cast again. The bouncer
			// costs its own recast, or the bot would return it and cast it
			// again for as long as its mana lasts.
			if got := bounceTriggerPick(t, c.name, c.typeLine, c.oracle, c.cost, false, heuristic.DefaultConfig()); got != "Elf" {
				t.Errorf("%s returned %s, want the Elf, the cheapest of the bot's own to recast", c.name, got)
			}
			if got := bounceTriggerPick(t, c.name, c.typeLine, c.oracle, c.cost, false, off); got != "Atraxa" {
				t.Errorf("with BounceTriggerSparesOwn off %s returned %s; the test no longer shows #9585's commander", c.name, got)
			}
			// An opponent's creature, when one is legal, still goes first.
			if got := bounceTriggerPick(t, c.name, c.typeLine, c.oracle, c.cost, true, heuristic.DefaultConfig()); got != "Grizzly Bears" {
				t.Errorf("with an opponent's Bears on the board %s returned %s, want the Bears", c.name, got)
			}
		})
	}
	if heuristic.BaselineConfig().BounceTriggerSparesOwn {
		t.Error("BaselineConfig must price an own bounce pick as before")
	}
}

// manOWarCastValue is the heuristic's price for casting Man-o'-War from
// hand onto the bounce table, with an opponent's Bears when opposing is
// set.
func manOWarCastValue(t *testing.T, opposing bool, cfg heuristic.Config) float64 {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	put := func(owner uuid.UUID, c game.Card) {
		c.InstanceID = uuid.New()
		c.Owner, c.Controller = owner, owner
		c.KnownBy = map[uuid.UUID]bool{}
		for _, s := range g.Seats {
			c.KnownBy[s.ID] = true
		}
		g.Battlefield.PushTop(c)
	}
	put(me.ID, game.Card{Name: "Atraxa", TypeLine: "Legendary Creature — Phyrexian Angel Horror", ManaCost: "{3}{G}{W}{U}{B}",
		Power: 7, Toughness: 7, IsCommander: true, CommanderOf: me.ID})
	put(me.ID, game.Card{Name: "Elf", TypeLine: "Creature — Elf Druid", ManaCost: "{G}", Power: 1, Toughness: 1})
	for _, l := range []string{"Island", "Island", "Island"} {
		put(me.ID, game.Card{Name: l, TypeLine: "Basic Land — " + l})
	}
	if opposing {
		put(g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear",
			ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	}
	me.Hand.Cards = nil
	jelly := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: jelly, Name: "Man-o'-War", TypeLine: "Creature — Jellyfish", OracleID: oracleManOWarArena,
		ManaCost: "{2}{U}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID, KnownBy: map[uuid.UUID]bool{me.ID: true}})
	pol := heuristic.NewWithConfig(cfg)
	in := aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(g), me.ID.String()), Seat: me.ID}
	in.Moves = legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderTargets: pol.TargetOrder(in), FullestTargetSets: pol.FullestTargetSets()})
	_, tr, err := pol.DecideTraced(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range tr.Candidates {
		if m := in.Moves[c.Index]; m.Kind == legal.KindCast && m.Source == jelly {
			return c.Value
		}
	}
	t.Fatal("Man-o'-War's cast was not priced")
	return 0
}

// The cast is charged the bounce its trigger must make: with no opposing
// creature, the Elf goes back to hand, so Man-o'-War is worth less than
// the bare 2/2 it was priced at. With an opponent's Bears to return, the
// price is what it was.
func TestAForcedOwnBounceIsChargedToTheCast(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.BounceTriggerSparesOwn = false
	on, was := manOWarCastValue(t, false, heuristic.DefaultConfig()), manOWarCastValue(t, false, off)
	if on >= was {
		t.Errorf("Man-o'-War onto the bot's own board scores %.2f with the switch, %.2f without; want less", on, was)
	}
	if on, was := manOWarCastValue(t, true, heuristic.DefaultConfig()), manOWarCastValue(t, true, off); on != was {
		t.Errorf("with an opponent's Bears Man-o'-War scores %.2f with the switch, %.2f without; want no change", on, was)
	}
}
