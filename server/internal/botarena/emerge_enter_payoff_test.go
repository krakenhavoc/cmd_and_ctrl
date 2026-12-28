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

// emerge_enter_payoff_test.go — #9597 on a real engine (judged118). Xeketh,
// Revenist Faithful gives a sea monster emerge, and loots whenever a
// creature of its controller's enters having emerged. Sacrificed to the
// emerge itself, Xeketh is gone as the creature enters and draws nothing.
// The loot declared no purpose, so the emerge off Xeketh and the emerge
// off another creature were priced without it, and at the Nauctis table 4
// of 10 emerge casts sacrificed Xeketh.

const oracleXekethArena = "b08dc5e4-04fc-48ae-a5f8-7d6cbad00a74"

// emergeCastValues is the heuristic's price for each emerge cast of a
// seven-mana Kraken, keyed by the name of the creature it sacrifices:
// Xeketh, the commander, or a three-mana fodder of the given body.
func emergeCastValues(t *testing.T, power, toughness int, cfg heuristic.Config) map[string]float64 {
	t.Helper()
	g, me, _ := effectstest.EmergeTable(t)
	names := map[string]string{}
	xeketh := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Xeketh, Revenist Faithful", OracleID: oracleXekethArena,
		TypeLine: "Legendary Creature — Squid Warlock", ManaCost: "{1}{B}{G}{U}", Colors: []string{"U", "B", "G"},
		Power: 3, Toughness: 3, IsCommander: true, CommanderOf: me.ID})
	names[xeketh.String()] = "Xeketh"
	fodder := effectstest.EmergeFodder(g, me.ID, "Fodder", "{2}{U}", power, toughness)
	names[fodder.String()] = "Fodder"
	effectstest.EmergeLands(g, me.ID, 4, "Island")
	// The battlefield is public: every seat knows each permanent.
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			c.KnownBy = map[uuid.UUID]bool{}
			for _, s := range g.Seats {
				c.KnownBy[s.ID] = true
			}
		}
	})
	g.WithWriteLock(func() {
		for i := 0; i < 10; i++ {
			effectstest.PushLibraryCardForTest(me, game.Card{Name: "Island", TypeLine: "Basic Land — Island"})
		}
	})
	kraken := effectstest.HandCardOf(g, me, "Test Kraken", "Creature — Kraken", "{5}{U}{U}", "")
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if c := &me.Hand.Cards[i]; c.InstanceID == kraken {
				c.Power, c.Toughness = 6, 6
			}
		}
		g.RecomputeLayersIfStaleLocked()
	})
	pol := heuristic.NewWithConfig(cfg)
	in := aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(g), me.ID.String()), Seat: me.ID}
	in.Moves = legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderTargets: pol.TargetOrder(in), FullestTargetSets: pol.FullestTargetSets()})
	_, tr, err := pol.DecideTraced(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]float64{}
	for _, c := range tr.Candidates {
		m := in.Moves[c.Index]
		if m.Kind != legal.KindCast || m.Source != kraken {
			continue
		}
		var p struct {
			AlternativeCost string   `json:"alternative_cost"`
			AltCostIDs      []string `json:"alt_cost_ids"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil || len(p.AltCostIDs) != 1 {
			continue
		}
		out[names[p.AltCostIDs[0]]] = c.Value
	}
	if len(out) != 2 {
		t.Fatalf("emerge casts priced: %v, want one off Xeketh and one off the fodder", out)
	}
	return out
}

func noEmergePayoffs() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.PriceEmergeEnterPayoffs = false
	return c
}

// The emerge off the fodder is credited with Xeketh's loot; the emerge off
// Xeketh itself is not, so its price doesn't change.
func TestAnEmergeCastIsCreditedWithXekethsLootUnlessItSacrificesXeketh(t *testing.T) {
	on, off := emergeCastValues(t, 2, 2, heuristic.DefaultConfig()), emergeCastValues(t, 2, 2, noEmergePayoffs())
	if on["Fodder"] <= off["Fodder"] {
		t.Errorf("emerge off the fodder: %.2f with the switch, %.2f without; want the loot credited", on["Fodder"], off["Fodder"])
	}
	if on["Xeketh"] != off["Xeketh"] {
		t.Errorf("emerge off Xeketh: %.2f with the switch, %.2f without; want no change, it draws nothing", on["Xeketh"], off["Xeketh"])
	}
	if heuristic.BaselineConfig().PriceEmergeEnterPayoffs {
		t.Error("BaselineConfig must leave the creature_emerges row unread")
	}
}

// A 6/6 fodder priced close to Xeketh's sacrifice: without the loot the
// bot emerges off its commander, with it off the fodder, as it should
// have at seed 11800203 turn 11 (The Noble Serpent off Xeketh, with Koma
// and Salinae offered).
func TestTheLootKeepsXekethOnTheBattlefield(t *testing.T) {
	on, off := emergeCastValues(t, 6, 6, heuristic.DefaultConfig()), emergeCastValues(t, 6, 6, noEmergePayoffs())
	if on["Fodder"] <= on["Xeketh"] {
		t.Errorf("with the switch the emerge off the 6/6 scores %.2f, off Xeketh %.2f; want the 6/6 sacrificed", on["Fodder"], on["Xeketh"])
	}
	if off["Fodder"] >= off["Xeketh"] {
		t.Errorf("without the switch the emerge off the 6/6 scores %.2f, off Xeketh %.2f; the test no longer shows #9597's Xeketh sacrifice", off["Fodder"], off["Xeketh"])
	}
}
