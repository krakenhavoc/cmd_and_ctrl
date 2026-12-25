package aiseat_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// first_equip_rest_bot_test.go — #7864 with #7669: the move rule keeps an
// Equipment whose trigger waits on its host's attack on the host that can
// still attack this turn, so the first equip that credited the trigger
// (TestTheFirstEquipReadsTheHostsTrigger) is not undone in the next window.

// movePrice is the policy's price of moving e, already on the creature
// named from, onto each other creature of the bot's, by host name.
func movePrice(t *testing.T, cfg heuristic.Config, e hostTriggerEquipment, from string, mine []game.Card) map[string]float64 {
	t.Helper()
	g := newSettledTable(t, 7864)
	advanceToStep(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	sword := uuid.New()
	names := map[string]string{}
	var host uuid.UUID
	g.WithWriteLock(func() {
		for _, p := range g.Seats {
			p.Hand.Cards = nil
		}
		put := func(c game.Card) {
			c.InstanceID = uuid.New()
			c.Owner, c.Controller = me.ID, me.ID
			c.AddKnowersAll(seatIDs(g))
			g.Battlefield.PushTop(c)
			names[c.InstanceID.String()] = c.Name
			if c.Name == from {
				host = c.InstanceID
			}
		}
		for _, c := range mine {
			put(c)
		}
		for range 5 {
			put(game.Card{Name: "Mountain", TypeLine: "Basic Land — Mountain"})
		}
		c := game.Card{InstanceID: sword, Name: e.name, OracleID: e.oracle, TypeLine: e.typeLine,
			Owner: me.ID, Controller: me.ID, AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: host}}
		c.AddKnowersAll(seatIDs(g))
		g.Battlefield.PushTop(c)
	})
	g.BumpLayerVersionForTest()
	moves := legal.EnumerateFor(g, me.ID)
	in := aiseat.Input{View: protocol.ViewOfGameFor(g, me.ID.String()), Seat: me.ID, Moves: moves}
	out := map[string]float64{}
	for _, c := range heuristic.NewWithConfig(cfg).Rank(context.Background(), in) {
		mv := moves[c.Index]
		if mv.Source != sword || mv.Type != legal.TypeActivateAbility {
			continue
		}
		for id, name := range names {
			if name != from && containsID(mv.Params, id) {
				out[name] = c.Value
			}
		}
	}
	return out
}

func TestMageSlayerStaysOnTheCreatureThatCanAttack(t *testing.T) {
	mine := []game.Card{hostCreature("Fresh", 5, 5, true), hostCreature("Ready", 3, 3, false)}
	off := heuristic.DefaultConfig()
	off.FirstEquipAtRest = false
	on := movePrice(t, heuristic.DefaultConfig(), mageSlayer, "Ready", mine)
	was := movePrice(t, off, mageSlayer, "Ready", mine)
	if v, ok := on["Fresh"]; !ok || v >= 0 {
		t.Errorf("moving Mage Slayer off Ready onto the summoning-sick Fresh is priced %v (%v), want below passing (#7864)", v, ok)
	}
	if v := was["Fresh"]; v <= 0 {
		t.Errorf("with FirstEquipAtRest off the move is priced %v, want the old positive price (the bug)", v)
	}
}
