package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lifelink_drain_test.go pins #6919: Vito, Thorn of the Dusk Rose's team
// lifelink is priced by the damage the attack deals and the drain its
// own trigger makes of that life.

// vito is a seat-0 Vito, Thorn of the Dusk Rose as the catalog declares
// it: the drain row and the team lifelink row.
func vito(id string, opts ...cardOpt) protocol.CardView {
	c := creature(id, 0, "Vito, Thorn of the Dusk Rose", 1, 3, opts...)
	c.TypeLine = "Legendary Creature — Vampire Cleric"
	c.ManaCost = "{2}{B}"
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Whenever you gain life, target opponent loses that much life.",
		Purpose: &protocol.PurposeView{Fires: "life_gain", LoseLifeThatMuch: true}}}
	answers := []string{"combat_grant"}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "{3}{B}{B}: Creatures you control gain lifelink until end of turn.", ManaCost: "{3}{B}{B}",
		Purpose: &protocol.PurposeView{Answers: &answers, TeamPump: &protocol.PumpView{Keywords: []string{"lifelink"}}},
	}}
	return c
}

func vitoGrant(t *testing.T, src string) legal.Move {
	return activateMove(t, 0, src, "Vito: creatures you control gain lifelink", &legal.MoveCost{Mana: "{3}{B}{B}"})
}

func noLifelinkDrain() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.LifelinkTeamDrain = false
	return heuristic.NewWithConfig(cfg)
}

// vitoPriced is the grant's price and whether the bot takes it on v.
func vitoPriced(t *testing.T, p *heuristic.Policy, v protocol.GameView, src string) (float64, bool) {
	t.Helper()
	moves := []legal.Move{passMove(0), vitoGrant(t, src)}
	i, _ := decideOn(t, p, v, moves...)
	return rankValue(t, p, input(0, v, moves...), moves[1].Label), i == 1
}

// TestVitoGrantAfterAnUnblockedSwing is D-13011-sw R11's shape: six
// attackers, 28 power, unblocked into a seat at 60 with seven lands and
// nothing else to cast. The grant gains 28 and drains 28; the old price
// passed it.
func TestVitoGrantAfterAnUnblockedSwing(t *testing.T) {
	src := cardID(1)
	board := append(manaLands(7, 0, 90), vito(src, attacking(1), tapped()))
	for i, pw := range []int{6, 5, 5, 4, 4, 3} {
		board = append(board, creature(cardID(10+i), 0, "Vampire", pw, pw, attacking(1), tapped()))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(39)), newSeat(1, withLife(60))}, withBattlefield(board...), withTurn(11, 0, "declare_blockers"))
	if got, took := vitoPriced(t, heuristic.New(), v, src); !took || got <= 1 {
		t.Errorf("Vito's grant on 29 unblocked damage: priced %g (taken %v); want it taken", got, took)
	}
	if got, took := vitoPriced(t, noLifelinkDrain(), v, src); took || got > 0 {
		t.Errorf("back-out: priced %g (taken %v); want #6598's price, the pass the issue recorded", got, took)
	}
	// The same at declare attackers, with nobody left to block.
	v = newView([]protocol.PlayerView{newSeat(0, withLife(39)), newSeat(1, withLife(60))}, withBattlefield(board...), withTurn(11, 0, "declare_attackers"))
	if got, took := vitoPriced(t, heuristic.New(), v, src); !took || got <= 1 {
		t.Errorf("declare attackers, no blocker: priced %g (taken %v); want it taken", got, took)
	}
}

// TestVitoGrantMakesTheKill is D-13012-sw R10's shape: the swing is
// partly blocked and the damage through is short of the seat's life, but
// every point dealt, blocked or not, drains a point more. The kill earns
// LethalBonus.
func TestVitoGrantMakesTheKill(t *testing.T) {
	src := cardID(1)
	board := append(manaLands(10, 0, 90), vito(src, attacking(1), tapped()),
		creature(cardID(10), 0, "Edgar", 8, 8, attacking(1), tapped()),
		creature(cardID(11), 0, "Vampire A", 5, 5, attacking(1), tapped()),
		creature(cardID(12), 0, "Vampire B", 5, 5, attacking(1), tapped()),
		creature(cardID(20), 1, "Their Wall", 0, 10, blocking(cardID(10))))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1, withLife(18))}, withBattlefield(board...), withTurn(10, 0, "declare_blockers"))
	got, took := vitoPriced(t, heuristic.New(), v, src)
	if !took || got < heuristic.DefaultConfig().LethalBonus {
		t.Errorf("11 through and 19 dealt into a seat at 18: priced %g (taken %v); want the kill", got, took)
	}
}

// TestLifelinkGrantWithNoDrainIsTheLife: the same grant without Vito's
// drain row is worth the life alone: taken on a big swing, never the
// kill bonus.
func TestLifelinkGrantWithNoDrainIsTheLife(t *testing.T) {
	src := cardID(1)
	v1 := vito(src, attacking(1), tapped())
	v1.AbilityRows = nil
	board := append(manaLands(7, 0, 90), v1, creature(cardID(10), 0, "Wurm", 10, 10, attacking(1), tapped()))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(12)), newSeat(1, withLife(11))}, withBattlefield(board...), withTurn(9, 0, "declare_blockers"))
	got, _ := vitoPriced(t, heuristic.New(), v, src)
	if got <= 0 || got >= heuristic.DefaultConfig().LethalBonus {
		t.Errorf("11 life and no drain: priced %g; want the life, short of a kill", got)
	}
}
