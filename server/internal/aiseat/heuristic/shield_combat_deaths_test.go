package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shield_combat_deaths_test.go is Config.ShieldSavesCombatDeaths
// (shield_combat_deaths.go, #8204).

func shieldCombatDeathsOff() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.ShieldSavesCombatDeaths = false })
}

func heroicIntervention(id string) protocol.CardView {
	c := spell(id, 0, "Heroic Intervention", "{1}{G}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"protect", "survive"}}
	return c
}

func openPlains(n int) []protocol.CardView {
	var out []protocol.CardView
	for i := range n {
		out = append(out, manaLand(cardID(60+i), 0, "Plains", "Basic Land — Plains", "{W}"))
	}
	return out
}

// TestShieldSavesBlockersFromCombatDamage: seed 11900107 round 8. On an
// opponent's turn the bot's Adeline 10/5 blocks a 12/12 Mycoloth and two
// 2/2 Humans block a 5/5 Grumgully; all three die. Flawless Maneuver keeps
// them, so the bot casts it; with the switch off it passed, as on develop.
func TestShieldSavesBlockersFromCombatDamage(t *testing.T) {
	const cast = "Cast Flawless Maneuver"
	myc, grum := cardID(10), cardID(11)
	board := append(openPlains(3),
		creature(myc, 1, "Mycoloth", 12, 12, attacking(0)), creature(grum, 1, "Grumgully, the Generous", 5, 5, attacking(0)),
		creature(cardID(1), 0, "Adeline, Resplendent Cathar", 10, 5, blocking(myc)),
		creature(cardID(2), 0, "Human", 2, 2, blocking(grum)), creature(cardID(3), 0, "Human", 2, 2, blocking(grum)))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(maneuver(cardID(20))), withLife(31)), newSeat(1)},
		withBattlefield(board...), withTurn(8, 1, "declare_blockers"))
	in := input(0, v, passMove(0), castMove(t, 0, cardID(20), cast))
	if got := chose(t, in, decide(t, shieldCombatDeathsOff(), in)); got != "Pass priority" {
		t.Fatalf("with ShieldSavesCombatDeaths off chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != cast {
		t.Errorf("with three blockers dying chose %q, want the shield cast", got)
	}
}

// TestShieldSavesAnAttackerFromItsBlockers: seed 11900305 round 7. On the
// bot's own turn its 9/8 attacks into three 2/2 Humans and a 5/6; their 11
// damage kills it. Heroic Intervention keeps it.
func TestShieldSavesAnAttackerFromItsBlockers(t *testing.T) {
	const cast = "Cast Heroic Intervention"
	gc := cardID(1)
	board := append(openPlains(2), creature(gc, 0, "Goreclaw, Terror of Qal Sisma", 9, 8, attacking(1)),
		creature(cardID(10), 1, "Human", 2, 2, blocking(gc)), creature(cardID(11), 1, "Human", 2, 2, blocking(gc)),
		creature(cardID(12), 1, "Human", 2, 2, blocking(gc)), creature(cardID(13), 1, "Linvala, Keeper of Silence", 5, 6, blocking(gc)))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(heroicIntervention(cardID(20))), withLife(24)), newSeat(1, withLife(34))},
		withBattlefield(board...), withTurn(7, 0, "declare_blockers"))
	in := input(0, v, passMove(0), castMove(t, 0, cardID(20), cast))
	if got := chose(t, in, decide(t, shieldCombatDeathsOff(), in)); got != "Pass priority" {
		t.Fatalf("with ShieldSavesCombatDeaths off chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != cast {
		t.Errorf("with the attacker dying chose %q, want the shield cast", got)
	}
}

// TestShieldIsKeptWhenNothingDiesInCombat: the bot's 5/5 blocks a 2/2, and
// nothing of the bot's dies; the shield stays in hand.
func TestShieldIsKeptWhenNothingDiesInCombat(t *testing.T) {
	atk := cardID(10)
	board := append(openPlains(3), creature(atk, 1, "Bear", 2, 2, attacking(0)),
		creature(cardID(1), 0, "Serra Angel", 5, 5, blocking(atk)))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(maneuver(cardID(20)))), newSeat(1)},
		withBattlefield(board...), withTurn(8, 1, "declare_blockers"))
	in := input(0, v, passMove(0), castMove(t, 0, cardID(20), "Cast Flawless Maneuver"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("with nothing dying chose %q, want the shield kept", got)
	}
}

func TestShieldSavesCombatDeathsIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().ShieldSavesCombatDeaths || !heuristic.DefaultConfig().ShieldSavesCombatDeaths {
		t.Error("ShieldSavesCombatDeaths: want on in DefaultConfig and off in BaselineConfig")
	}
}
