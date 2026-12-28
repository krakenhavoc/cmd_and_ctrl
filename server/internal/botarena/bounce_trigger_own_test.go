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
func bounceTriggerPick(t *testing.T, name, typeLine, oracle string, opposing bool, cfg heuristic.Config) string {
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
	for _, c := range []struct{ name, typeLine, oracle string }{
		{"Man-o'-War", "Creature — Jellyfish", oracleManOWarArena},
		{"Mist Raven", "Creature — Bird", oracleMistRavenArena},
	} {
		t.Run(c.name, func(t *testing.T) {
			// The bouncer itself is the cheapest to have back, and its
			// enters trigger fires again when it is cast.
			if got := bounceTriggerPick(t, c.name, c.typeLine, c.oracle, false, heuristic.DefaultConfig()); got != c.name {
				t.Errorf("%s returned %s, want itself, the cheapest of the bot's own", c.name, got)
			}
			if got := bounceTriggerPick(t, c.name, c.typeLine, c.oracle, false, off); got != "Atraxa" {
				t.Errorf("with BounceTriggerSparesOwn off %s returned %s; the test no longer shows #9585's commander", c.name, got)
			}
			// An opponent's creature, when one is legal, still goes first.
			if got := bounceTriggerPick(t, c.name, c.typeLine, c.oracle, true, heuristic.DefaultConfig()); got != "Grizzly Bears" {
				t.Errorf("with an opponent's Bears on the board %s returned %s, want the Bears", c.name, got)
			}
		})
	}
	if heuristic.BaselineConfig().BounceTriggerSparesOwn {
		t.Error("BaselineConfig must price an own bounce pick as before")
	}
}
