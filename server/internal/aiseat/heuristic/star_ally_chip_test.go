package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// star_ally_chip_test.go pins Config.StarAllyChipAttacks (#10183,
// star_ally_chip.go).

// starChipInput is Star seed 17230201's round 4 (chair 2), seated as
// seat 0: Y'shtola, Night's Blessed (2/4) can attack any of the four
// others. Its enemies on seats 2 and 3, at 38 and 40, each hold an
// untapped 4/4 that blocks it at a profit; its allies on seats 1 and 4,
// neither racing, have nothing untapped. Today it swings at an ally,
// "undefended … free damage".
func starChipInput(t *testing.T, cfg func(*heuristic.Config)) (string, string) {
	t.Helper()
	seats := starSeats()
	seats[2].Life, seats[3].Life = 38, 40
	board := []protocol.CardView{
		creature(cardID(1), 0, "Y'shtola, Night's Blessed", 2, 4),
		creature(cardID(20), 2, "Enemy Wall", 4, 4),
		creature(cardID(21), 3, "Enemy Wall", 4, 4),
	}
	moves := []legal.Move{passMove(0)}
	for s := 1; s < 5; s++ {
		moves = append(moves, attackMove(t, 0, cardID(1), s))
	}
	v := newView(seats, withBattlefield(board...), withTurn(16, 0, "declare_attackers"))
	in := input(0, v, moves...)
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	if cfg != nil {
		cfg(&c)
	}
	d := decide(t, heuristic.NewWithConfig(c), in)
	return chose(t, in, d), d.Reason
}

func TestStarBotDoesNotChipAnAllyOfConvenience(t *testing.T) {
	on, onWhy := starChipInput(t, nil)
	off, offWhy := starChipInput(t, func(c *heuristic.Config) { c.StarAllyChipAttacks = false })
	t.Logf("on: %s (%s)\noff: %s (%s)", on, onWhy, off, offWhy)
	if strings.Contains(on, "Seat1") || strings.Contains(on, "Seat4") {
		t.Errorf("StarAllyChipAttacks chose %q (%s), want no attack at an ally of convenience", on, onWhy)
	}
	if !strings.Contains(off, "Seat1") && !strings.Contains(off, "Seat4") {
		t.Errorf("switch off chose %q (%s), want the chip at an ally; the test no longer shows the difference", off, offWhy)
	}
}

func TestStarAllyChipAttacksIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().StarAllyChipAttacks || !heuristic.DefaultConfig().StarAllyChipAttacks {
		t.Error("StarAllyChipAttacks: want on in DefaultConfig and off in BaselineConfig")
	}
}

// starChipTriggerInput is #10453's Star seed 20410300, decision seq 764,
// seated as seat 0: Adeline, Resplendent Cathar (6/4, "whenever you
// attack", a Human for each opponent) can attack any of the four
// others. Her enemies: seat 2 on 40 with Ledger Shredder (1/3) and
// Silver-Fur Master (2/2), which die blocking her alone and deal her 3
// together; seat 3 on 39 with Dragonborn Champion (5/3), which trades
// with her. Her allies on seats 1 and 4, neither racing, have only a
// tapped Satya. The trigger fires at whichever player she attacks, so
// the swing at seat 2 earns it too. enemyBlockers false gives seat 2 a
// 4/4 that kills her instead, and no enemy is safe.
func starChipTriggerInput(t *testing.T, enemyBlockers bool, cfg func(*heuristic.Config)) (string, string) {
	t.Helper()
	seats := starSeats()
	seats[1].Life, seats[2].Life, seats[3].Life, seats[4].Life = 40, 40, 39, 40
	adeline := creature(cardID(1), 0, "Adeline, Resplendent Cathar", 6, 4, commander(), keywords("vigilance"))
	adeline.AbilityRows = []protocol.AbilityRowView{{
		Kind:  "triggered",
		Label: "A tapped and attacking Human for each opponent",
		Purpose: &protocol.PurposeView{
			Fires: "you_attack", Tokens: 1, CreatureTokens: 1, PerOpponent: true,
		},
	}}
	board := []protocol.CardView{
		adeline,
		creature(cardID(10), 1, "Satya, Aetherflux Genius", 3, 5, tapped()),
		creature(cardID(22), 3, "Dragonborn Champion", 5, 3),
	}
	if enemyBlockers {
		board = append(board,
			creature(cardID(20), 2, "Ledger Shredder", 1, 3),
			creature(cardID(21), 2, "Silver-Fur Master", 2, 2))
	} else {
		board = append(board, creature(cardID(20), 2, "Enemy Wall", 4, 4))
	}
	moves := []legal.Move{passMove(0)}
	for s := 1; s < 5; s++ {
		moves = append(moves, attackMove(t, 0, cardID(1), s))
	}
	v := newView(seats, withBattlefield(board...), withTurn(16, 0, "declare_attackers"))
	in := input(0, v, moves...)
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	if cfg != nil {
		cfg(&c)
	}
	d := decide(t, heuristic.NewWithConfig(c), in)
	return chose(t, in, d), d.Reason
}

// #10453: an attack trigger that fires at any player is no reason to
// chip an ally of convenience while a safe swing at an enemy earns it.
func TestStarAttackTriggerDoesNotChipAnAllyWhileAnEnemySwingIsSafe(t *testing.T) {
	got, why := starChipTriggerInput(t, true, nil)
	t.Logf("chose %s (%s)", got, why)
	if strings.Contains(got, "Seat1") || strings.Contains(got, "Seat4") {
		t.Errorf("chose %q (%s), want the swing at enemy seat 2: Adeline's trigger fires there too", got, why)
	}
}

// With no safe enemy swing the trigger exception stands: the chip at an
// ally is what fires Adeline (seed 20410301 seq 2276's sound case).
func TestStarAttackTriggerStillChipsAnAllyWithNoSafeEnemySwing(t *testing.T) {
	got, why := starChipTriggerInput(t, false, nil)
	t.Logf("chose %s (%s)", got, why)
	if !strings.Contains(got, "Seat1") && !strings.Contains(got, "Seat4") {
		t.Errorf("chose %q (%s), want the chip at an ally that fires Adeline's trigger", got, why)
	}
}
