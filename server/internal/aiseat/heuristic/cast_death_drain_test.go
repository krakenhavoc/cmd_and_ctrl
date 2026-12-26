package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_death_drain_test.go is Config.CastDeathDrainByLife (#7634), on a
// board shaped like judged-9c0352b2-1793-s1: Deadly Dispute with a 3/3
// token to sacrifice, beside "whenever a creature you control dies, each
// opponent loses 1 life and you gain 1 life".

func essence(id string, row protocol.PurposeView) protocol.CardView {
	row.DeathPayoff = true
	return protocol.CardView{InstanceID: id, Name: "Cauldron of Essence", TypeLine: "Artifact", ManaCost: "{1}{B}{G}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "dies", Purpose: &row}}}
}

// disputeInput offers a pass, Deadly Dispute sacrificing the 3/3, and the
// same sacrifice to a Viscera Seer.
func disputeInput(t *testing.T, row protocol.PurposeView, extra []protocol.CardView, seats ...protocol.PlayerView) aiseat.Input {
	t.Helper()
	dispute := spell(cardID(20), 0, "Deadly Dispute", "{1}{B}")
	dispute.TypeLine = "Instant"
	dispute.Purpose = &protocol.PurposeView{Draws: 2, Tokens: 1}
	elephant := creature(cardID(2), 0, "Elephant", 3, 3)
	elephant.IsToken = true
	bf := append([]protocol.CardView{essence(cardID(1), row), elephant, viscera(cardID(3), 0)}, extra...)
	v := newView(append([]protocol.PlayerView{newSeat(0, withHand(dispute))}, seats...),
		withBattlefield(bf...), withTurn(8, 0, "postcombat_main"))
	return input(0, v, passMove(0),
		legal.Move{Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
			Label: "Cast Deadly Dispute", Source: uuid.MustParse(cardID(20)),
			Params: mustJSON(t, map[string]any{"instance_id": cardID(20), "from_zone": "hand", "sacrifice_ids": []string{cardID(2)}})},
		sacMove(t, 0, cardID(3), "Sacrifice Elephant", cardID(2)),
	)
}

func drainPolicy(on bool) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.CastDeathDrainByLife = on
	return heuristic.NewWithConfig(cfg)
}

var eachDrain = protocol.PurposeView{LoseLifeEachOpponent: 1, LifeGain: 1}

// The opponent is on 3. On 5 the drain was worth the cast only while the
// last opponent counted 1.5 times (#8116): counted once, the 3/3 token
// is the dearer side.
func TestACastsSacrificeDrainsTheLastOpponentNearDeath(t *testing.T) {
	in := disputeInput(t, eachDrain, nil, newSeat(1, withLife(3)))
	if got := chose(t, in, decide(t, drainPolicy(false), in)); got != "Pass priority" {
		t.Fatalf("with CastDeathDrainByLife off the bot chose %q; this board no longer shows the problem", got)
	}
	if got := chose(t, in, decide(t, drainPolicy(true), in)); got != "Cast Deadly Dispute" {
		t.Errorf("chose %q, want Deadly Dispute for the drain, two cards and a Treasure", got)
	}
}

// A target drain counts for the seat closest to dead.
func TestACastsSacrificeCountsATargetDrain(t *testing.T) {
	blood := protocol.PurposeView{LifeGain: 1, Targets: &[]protocol.TargetPurposeView{{Slot: 0, LifeLoss: 1}}}
	in := disputeInput(t, blood, nil, newSeat(1), newSeat(2, withLife(3)))
	if off, on := valueOfMove(t, drainPolicy(false), in, 1), valueOfMove(t, drainPolicy(true), in, 1); on <= off+0.5 {
		t.Errorf("the drain at a seat on 3 life moved the cast from %.2f to %.2f, want more", off, on)
	}
}

func TestTheFlatDeathPayoffStandsWhereTheDrainIsWorthNoMore(t *testing.T) {
	cantLose := func(p *protocol.PlayerView) { p.CantLose = []string{"life"} }
	rest := protocol.CardView{InstanceID: cardID(9), Name: "Rest in Peace", TypeLine: "Enchantment",
		Owner: seatID(1).String(), Controller: seatID(1).String(), KnownByYou: true,
		AbilityRows: []protocol.AbilityRowView{{Kind: "static", StopsDeaths: &protocol.DeathStopView{Whose: "all"}}}}
	commander := disputeInput(t, eachDrain, nil, newSeat(1, withLife(5)))
	commander.View.Battlefield.Cards[1].IsCommander = true
	for _, tc := range []struct {
		name string
		in   aiseat.Input
		move int
	}{
		{"nobody in danger", disputeInput(t, eachDrain, nil, newSeat(1), newSeat(2), newSeat(3)), 1},
		{"an activated outlet", disputeInput(t, eachDrain, nil, newSeat(1, withLife(5))), 2},
		{"a seat that can't lose life", disputeInput(t, eachDrain, nil, newSeat(1, withLife(5), cantLose)), 1},
		{"a death that triggers nothing", disputeInput(t, eachDrain, []protocol.CardView{rest}, newSeat(1, withLife(5))), 1},
		{"the bot's commander", commander, 1},
		{"a payoff that drains nothing", disputeInput(t, protocol.PurposeView{Scry: 1}, nil, newSeat(1, withLife(5))), 1},
	} {
		if off, on := valueOfMove(t, drainPolicy(false), tc.in, tc.move), valueOfMove(t, drainPolicy(true), tc.in, tc.move); !nearly(on, off) {
			t.Errorf("%s: CastDeathDrainByLife moved the price from %.2f to %.2f", tc.name, off, on)
		}
	}
}

func TestCastDeathDrainByLifeIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().CastDeathDrainByLife || heuristic.BaselineConfig().CastDeathDrainByLife {
		t.Error("CastDeathDrainByLife is on in DefaultConfig and off in BaselineConfig")
	}
}
