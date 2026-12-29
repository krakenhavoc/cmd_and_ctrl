package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_ultimate_block_test.go pins Config.UltimateDelayNeedsDamage
// (bot286): a block keeps a planeswalker's ultimate where it is, so an
// attack the defender can block earns no premium for putting it back.

func ultLoyaltyAbility(cost int) protocol.ActivatedAbilityView {
	c := cost
	return protocol.ActivatedAbilityView{LoyaltyCost: &c}
}

// ultimateGuardBoard is the bot286 audit's Garruk deck against Elspeth,
// Knight-Errant (enters with 4; +1, +1, −8) cut down: my attacker, and
// seat 1 at 20 life with Elspeth on 7, one turn from her emblem, and
// whatever else seat 1 has; seats 2 and 3 on 12 with nothing.
func ultimateGuardBoard(t *testing.T, atk protocol.CardView, theirs ...protocol.CardView) aiseat.Input {
	t.Helper()
	w := walkerCard(cardID(900), 1, "Elspeth", 7)
	w.StartingLoyalty = 4
	w.ActivatedAbilities = []protocol.ActivatedAbilityView{ultLoyaltyAbility(1), ultLoyaltyAbility(1), ultLoyaltyAbility(-8)}
	cards := append([]protocol.CardView{atk, w}, theirs...)
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	seats[1].Life = 20
	// The open seats are lower, so a race or attrition plan goes at one
	// of them: redirectToUltimate, which moves such a plan's attack from
	// Elspeth's controller to her, is not what this pins.
	seats[2].Life, seats[3].Life = 12, 12
	v := newView(seats, withBattlefield(cards...), withTurn(12, 0, "declare_attackers"))
	moves := []legal.Move{
		passMove(0),
		attackMove(t, 0, atk.InstanceID, 1),
		attackMove(t, 0, atk.InstanceID, 2),
		attackMove(t, 0, atk.InstanceID, 3),
		walkerAttackMove(t, 0, atk.InstanceID, cardID(900), "Elspeth"),
	}
	return input(0, v, moves...)
}

// A 5/5 into Elspeth's 1/1 Soldier: the chump keeps all her loyalty,
// so her emblem is no nearer or further. Off, the premium sends the
// Beast at her anyway (the audit's Beast at Elspeth on 6 to 9, four
// turns running, seed 28600102).
func TestUltimatePremiumNeedsTheDamageToLand(t *testing.T) {
	in := ultimateGuardBoard(t, creature(cardID(1), 0, "Beast", 5, 5),
		creature(cardID(901), 1, "Soldier", 1, 1))
	// The board's open seats are far behind, so Config.SpreadAttritionChips
	// (#7943) leaves the attrition chip at them to the per-attacker price,
	// and that price's attack at Elspeth is what the fixture's comment
	// rules out. It is off on both sides: what this pins is the premium.
	noChips := func(c *heuristic.Config) { c.SpreadAttritionChips = false }
	d := decideWith(t, in, noChips)
	if got := chose(t, in, d); strings.Contains(got, "Elspeth") || strings.Contains(d.Reason, "ultimate back") {
		t.Fatalf("decided %q (%s); want no premium attack into a chump that keeps her loyalty", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { noChips(c); c.UltimateDelayNeedsDamage = false })
	if got := chose(t, in, off); !strings.Contains(got, "Elspeth") || !strings.Contains(off.Reason, "ultimate back") {
		t.Fatalf("switch off: decided %q (%s); want the old premium attack at Elspeth", got, off.Reason)
	}
}

// Guard: with nothing to block it, the attack still puts the ultimate
// back and still goes first.
func TestUltimatePremiumStaysWhenNothingBlocks(t *testing.T) {
	in := ultimateGuardBoard(t, creature(cardID(1), 0, "Beast", 5, 5),
		creature(cardID(901), 1, "Soldier", 1, 1, func(c *protocol.CardView) { c.Tapped = true }))
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Elspeth") || !strings.Contains(d.Reason, "ultimate back") {
		t.Fatalf("decided %q (%s); want the attack that puts her ultimate back", got, d.Reason)
	}
}

// Guard: a trampler whose excess over the only blocker still puts the
// ultimate back keeps the premium.
func TestUltimatePremiumStaysForATramplersExcess(t *testing.T) {
	in := ultimateGuardBoard(t, creature(cardID(1), 0, "Rampaging Baloths", 6, 6, func(c *protocol.CardView) { c.Abilities = []string{"trample"} }),
		creature(cardID(901), 1, "Soldier", 1, 1))
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Elspeth") {
		t.Fatalf("decided %q (%s); want the trampler at Elspeth", got, d.Reason)
	}
}

// Guard: a block that costs the defender more than the loyalty it keeps
// (a 4/4 flying, lifelink, vigilant Angel thrown in front of a 5/5 to
// keep 5 of 7 loyalty) is not one
// it makes, so the premium stays.
func TestUltimatePremiumStaysWhenNoBlockPays(t *testing.T) {
	in := ultimateGuardBoard(t, creature(cardID(1), 0, "Beast", 5, 5),
		creature(cardID(901), 1, "Angel", 4, 4, func(c *protocol.CardView) { c.Abilities = []string{"flying", "lifelink", "vigilance"} }))
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Elspeth") || !strings.Contains(d.Reason, "ultimate back") {
		t.Fatalf("decided %q (%s); want the attack that puts her ultimate back", got, d.Reason)
	}
}
