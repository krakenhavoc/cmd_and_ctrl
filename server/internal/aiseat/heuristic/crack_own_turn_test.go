package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_own_turn_test.go pins #10156: seed 3320208, round 9, seq 1804.
// The bot (heuristic2, lcc-veloci-ramp-tor) is on 5 with Hulking Raptor
// and Temple Altisaur free to swing and Pantlaza and Deeproot Elite home.
// The race read "8 now + 13 next turn ≥ their 18 life; crack-back 2 < my
// 5" and sent both. The next seat's Bello makes its Rolling Hamsphere a
// hasty creature on its own turn, and the Hamsphere's attack makes three
// Hamsters and deals X = 6 to any target: lethal at 5 whatever blocks.

func bello3320208(t *testing.T) aiseat.Input {
	t.Helper()
	bello := creature(cardID(900), 2, "Bello, Bard of the Brambles", 3, 3, tapped(), withTypeLine("Legendary Creature — Raccoon Bard"), func(c *protocol.CardView) {
		c.Purpose = &protocol.PurposeView{OwnTurnAnimates: &protocol.OwnTurnAnimationView{MinManaValue: 4, Power: 4, Toughness: 4, Keywords: []string{"indestructible", "haste"}}}
	})
	hamsphere := protocol.CardView{InstanceID: cardID(904), Name: "Rolling Hamsphere", Owner: seatID(2).String(), Controller: seatID(2).String(),
		TypeLine: "Artifact — Vehicle", ManaCost: "{7}", Power: 7, Toughness: 7, KnownByYou: true,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{Fires: "self_attacks", Tokens: 3, CreatureTokens: 3,
			CreatureTokenPower: 1, CreatureTokenToughness: 1, DamageAnyTargetPerType: "hamster"}}}}
	hamster := func(i int) protocol.CardView {
		c := creature(cardID(i), 2, "Hamster", 1, 1, withTypeLine("Token Creature — Hamster"))
		c.IsToken = true
		return c
	}
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Hulking Raptor", 5, 3, withTypeLine("Creature — Dinosaur")),
		creature(cardID(2), 0, "Temple Altisaur", 3, 4, withTypeLine("Creature — Dinosaur")),
		creature(cardID(3), 0, "Pantlaza, Sun-Favored", 4, 4, sick(), withTypeLine("Legendary Creature — Dinosaur")),
		creature(cardID(4), 0, "Deeproot Elite", 1, 1, sick(), withTypeLine("Creature — Merfolk Warrior")),
		bello, hamster(901), hamster(902), hamster(903), hamsphere,
		creature(cardID(950), 3, "Ajani's Pridemate", 2, 2, withTypeLine("Creature — Cat Soldier")),
	}
	seats := []protocol.PlayerView{newSeat(0, withLife(5)), newSeat(1, withLife(18)), newSeat(2, withLife(17)), newSeat(3, withLife(20))}
	v := newView(seats, withBattlefield(cards...), withTurn(33, 0, "declare_attackers"))
	moves := []legal.Move{passMove(0)}
	for _, seat := range []int{1, 2, 3} {
		moves = append(moves, attackMove(t, 0, cardID(1), seat), attackMove(t, 0, cardID(2), seat))
	}
	return input(0, v, moves...)
}

// The crack-back now sees the Hamsphere's attack, so the race is off.
// With Config.CrackBackTeamGrowth off it reads 2 and races, as on
// develop before the fix.
func TestRaceSeesAnOwnTurnVehicleAndItsAttackDamage(t *testing.T) {
	in := bello3320208(t)
	on := decideWith(t, in, noOtherAttacks)
	if strings.Contains(on.Reason, "two-turn race") {
		t.Fatalf("decided %q (%s); the Hamsphere's 6 kills the bot on 5", chose(t, in, on), on.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) {
		noOtherAttacks(c)
		c.CrackBackTeamGrowth = false
	})
	if !strings.Contains(off.Reason, "crack-back 2 < my 5") {
		t.Fatalf("switch off: decided %q (%s); want develop's race on a crack-back of 2", chose(t, in, off), off.Reason)
	}
}
