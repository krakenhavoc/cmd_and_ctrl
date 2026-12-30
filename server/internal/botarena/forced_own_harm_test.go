package botarena_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// forced_own_harm_test.go — #9594 on a real engine (trig126). The
// opponents have only lands; the bot has Atraxa, its 7/7 commander, a 1/1
// Elf and the mana to cast. Nekrataal's enters destroy and Skinrender's
// three -1/-1 counters can then take only the bot's own creatures, and the
// cast was priced as the bare body. Flametongue Kavu's 4 damage kills
// nothing of the bot's if aimed at Atraxa, so it costs nothing.

const (
	oracleNekrataalArena   = "d40adf5d-5edf-48a0-98f3-fcdbf1b5f25c"
	oracleSkinrenderArena  = "c5c225a6-6a5e-4905-9412-dad15ba645b4"
	oracleFlametongueArena = "b215196a-3716-451f-bdbd-d16c05ace5b4"
)

type harmCaster struct {
	name, typeLine, oracle, cost string
	colors                       []string
	power, toughness             int
}

var (
	nekrataalCaster  = harmCaster{"Nekrataal", "Creature — Human Assassin", oracleNekrataalArena, "{2}{B}{B}", []string{"B"}, 2, 1}
	skinrenderCaster = harmCaster{"Skinrender", "Creature — Phyrexian Zombie", oracleSkinrenderArena, "{2}{B}{B}", []string{"B"}, 3, 3}
	kavuCaster       = harmCaster{"Flametongue Kavu", "Creature — Kavu", oracleFlametongueArena, "{3}{R}", []string{"R"}, 4, 2}
)

// harmCastValue is the heuristic's price for casting h from hand onto the
// bot's board (Atraxa, plus the Elf unless noElf), with an opponent's
// Grizzly Bears when opposing is set.
func harmCastValue(t *testing.T, h harmCaster, noElf, opposing bool, cfg heuristic.Config) float64 {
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
		Colors: []string{"W", "U", "B", "G"}, Power: 7, Toughness: 7, IsCommander: true, CommanderOf: me.ID})
	if !noElf {
		put(me.ID, game.Card{Name: "Elf", TypeLine: "Creature — Elf Druid", ManaCost: "{G}", Colors: []string{"G"}, Power: 1, Toughness: 1})
	}
	for _, l := range []string{"Swamp", "Swamp", "Mountain", "Mountain"} {
		put(me.ID, game.Card{Name: l, TypeLine: "Basic Land — " + l})
	}
	if opposing {
		put(g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear",
			ManaCost: "{1}{G}", Colors: []string{"G"}, Power: 2, Toughness: 2})
	}
	me.Hand.Cards = nil
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: h.name, TypeLine: h.typeLine, OracleID: h.oracle, ManaCost: h.cost,
		Colors: h.colors, Power: h.power, Toughness: h.toughness, Owner: me.ID, Controller: me.ID, KnownBy: map[uuid.UUID]bool{me.ID: true}})
	pol := heuristic.NewWithConfig(cfg)
	in := aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(g), me.ID.String()), Seat: me.ID}
	in.Moves = legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderTargets: pol.TargetOrder(in), FullestTargetSets: pol.FullestTargetSets()})
	_, tr, err := pol.DecideTraced(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range tr.Candidates {
		if m := in.Moves[c.Index]; m.Kind == legal.KindCast && m.Source == id {
			return c.Value
		}
	}
	t.Fatalf("%s's cast was not priced", h.name)
	return 0
}

func TestAForcedOwnDestroyOrShrinkIsChargedToTheCast(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.TeamTriggerLosses = false
	for _, h := range []harmCaster{nekrataalCaster, skinrenderCaster} {
		t.Run(h.name, func(t *testing.T) {
			on, was := harmCastValue(t, h, false, false, heuristic.DefaultConfig()), harmCastValue(t, h, false, false, off)
			t.Logf("%s onto the bot's own board: %.2f, %.2f without the charge", h.name, on, was)
			if on >= was {
				t.Errorf("%s onto the bot's own board scores %.2f with the switch, %.2f without; want less", h.name, on, was)
			}
			// An opponent's Bears to take: no change.
			if on, was := harmCastValue(t, h, false, true, heuristic.DefaultConfig()), harmCastValue(t, h, false, true, off); on != was {
				t.Errorf("with an opponent's Bears %s scores %.2f with the switch, %.2f without; want no change", h.name, on, was)
			}
		})
	}
	// Nekrataal can't target a black creature (Atraxa) or itself: with
	// no Elf there is nothing to destroy, and the cast is unchanged.
	if on, was := harmCastValue(t, nekrataalCaster, true, false, heuristic.DefaultConfig()), harmCastValue(t, nekrataalCaster, true, false, off); on != was {
		t.Errorf("Nekrataal with only Atraxa on the board scores %.2f with the switch, %.2f without; want no change", on, was)
	}
	if heuristic.BaselineConfig().TeamTriggerLosses {
		t.Error("BaselineConfig must price the cast as the bare body")
	}
}

// Flametongue Kavu's 4 damage at the bot's own 7/7 kills nothing: the cast
// is unchanged (the Elf left out, so Atraxa and the Kavu itself are the
// only creatures).
func TestAForcedOwnDamageThatKillsNothingCostsNothing(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.TeamTriggerLosses = false
	if on, was := harmCastValue(t, kavuCaster, true, false, heuristic.DefaultConfig()), harmCastValue(t, kavuCaster, true, false, off); on != was {
		t.Errorf("Flametongue Kavu into Atraxa scores %.2f with the switch, %.2f without; want no change", on, was)
	}
}
