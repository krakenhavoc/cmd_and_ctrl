package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// departed_source_test.go is #7629's Config.PriceDepartedSources: the pick of
// a trigger whose source has left the battlefield.

func noDepartedSources() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceDepartedSources = false
	return heuristic.NewWithConfig(cfg)
}

// deathPing is "N damage to any target" from a source that is no longer on
// the battlefield, with a creature of the given toughness to point it at.
func deathPing(t *testing.T, label string, toughness int, opts ...seatOpt) (protocol.GameView, []legal.Move) {
	t.Helper()
	knight := creature(cardID(20), 1, "Syr Konrad, the Grim", 5, toughness)
	v := newView([]protocol.PlayerView{newSeat(0, opts...), newSeat(1), newSeat(2)},
		withBattlefield(knight), withTurn(9, 1, "declare_blockers"),
		withChoice(protocol.PendingChoiceView{ID: "c1", Kind: "pick_target", Source: cardID(2), Reason: "any target",
			SharedTargetKey: "x|triggered|1|Omnath, Locus of Rage — " + label + "|step0",
			PickTarget:      &protocol.LegalTargetsView{}}))
	return v, append(playerPickMoves(t, 1),
		choiceMove(t, 0, "c1", "the Knight", map[string]any{"target": cardTarget(knight.InstanceID)}))
}

// judged-84cbd9a6-1800-s1: the 3 damage does not kill the 5/4, so it goes at
// the player.
func TestDeathPingSkipsACreatureItDoesNotKill(t *testing.T) {
	v, moves := deathPing(t, "3 damage to any target", 4)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Errorf("picked %d (%s), want the player", i, why)
	}
	if i, why := decideOn(t, noDepartedSources(), v, moves...); i != 1 {
		t.Errorf("with the switch off picked %d (%s); the test no longer shows the difference", i, why)
	}
}

// A creature the damage does kill is still the pick.
func TestDeathPingStillKills(t *testing.T) {
	v, moves := deathPing(t, "3 damage to any target", 3)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("picked %d (%s), want the 5/3 it kills", i, why)
	}
}

// A trigger that is not plain damage keeps its price: the removal goes at
// the creature.
func TestDepartedRemovalStillTakesTheCreature(t *testing.T) {
	v, moves := deathPing(t, "destroy target creature", 4)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("picked %d (%s), want the creature", i, why)
	}
}

// The bot's commander died into the command zone: its declared drain goes at
// the opponent closest to dead, not the one with the biggest board.
func TestCommandersDeathDrainFindsTheLowestLife(t *testing.T) {
	noble := creature(cardID(2), 0, "Drain Commander", 2, 2, commander())
	noble.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Drain 1", Purpose: &protocol.PurposeView{
		DeathPayoff: true, DeathPayoffAnyCreature: true, LifeGain: 1, Targets: &[]protocol.TargetPurposeView{{LifeLoss: 1}}}}}
	v := newView([]protocol.PlayerView{newSeat(0, func(p *protocol.PlayerView) {
		p.Command.Cards, p.Command.Count = []protocol.CardView{noble}, 1
	}), newSeat(1, withLife(14)), newSeat(2, withLife(30))},
		withBattlefield(creature(cardID(20), 2, "Ghalta", 12, 12)), withTurn(9, 1, "precombat_main"),
		withChoice(protocol.PendingChoiceView{ID: "c1", Kind: "pick_target", Source: cardID(2), Reason: "target player",
			SharedTargetKey: "x|triggered|0|Drain Commander — drain 1|step0", PickTarget: &protocol.LegalTargetsView{}}))
	moves := playerPickMoves(t, 2, 1)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("picked %d (%s), want the opponent at 14", i, why)
	}
	if i, why := decideOn(t, noDepartedSources(), v, moves...); i != 0 {
		t.Errorf("with the switch off picked %d (%s); the test no longer shows the difference", i, why)
	}
}
