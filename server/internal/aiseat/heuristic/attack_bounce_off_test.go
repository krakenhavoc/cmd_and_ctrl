package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_bounce_off_test.go pins Config.AttackBounceOff (#6795, the
// owner's decision of 2026-12-21): an attack that bounces off a blocker
// is sent when the attacker has vigilance and the attack has no
// downside, or when its attack triggers pay; with neither it stays
// worth nothing.

// bounceOffBoard is w112 in small: my 2/4 into three seats that each
// hold one untapped 2/3, so every attack bounces off and no seat is
// open. opts shape my attacker.
func bounceOffBoard(t *testing.T, opts ...cardOpt) aiseat.Input {
	t.Helper()
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Y'shtola", 2, 4, opts...),
		creature(cardID(901), 1, "Face-Breaker", 2, 3),
		creature(cardID(902), 2, "Wall Guard", 2, 3),
		creature(cardID(903), 3, "Shieldbearer", 2, 3),
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(cards...), withTurn(9, 0, "declare_attackers"))
	return input(0, v,
		passMove(0),
		attackMove(t, 0, cardID(1), 1),
		attackMove(t, 0, cardID(1), 2),
		attackMove(t, 0, cardID(1), 3),
	)
}

func noBounceOff(c *heuristic.Config) { c.AttackBounceOff = false }

func attacked(t *testing.T, in aiseat.Input, d aiseat.Decision) bool {
	t.Helper()
	return strings.HasPrefix(chose(t, in, d), "Attack")
}

// TestBounceOffVigilantAttacks: vigilance and no downside, attack.
func TestBounceOffVigilantAttacks(t *testing.T) {
	in := bounceOffBoard(t, keywords("vigilance"))
	d := decideWith(t, in, nil)
	if !attacked(t, in, d) || !strings.Contains(d.Reason, "vigilant") {
		t.Fatalf("decided %q (%s); want the vigilant bounce-off attack", chose(t, in, d), d.Reason)
	}
	if off := decideWith(t, in, noBounceOff); attacked(t, in, off) {
		t.Fatalf("switch off: decided %q (%s); want the pass", chose(t, in, off), off.Reason)
	}
}

// TestBounceOffWithoutVigilanceStaysHome: neither vigilance nor a
// trigger, so the attack only costs a blocker.
func TestBounceOffWithoutVigilanceStaysHome(t *testing.T) {
	in := bounceOffBoard(t)
	if d := decideWith(t, in, nil); attacked(t, in, d) {
		t.Fatalf("decided %q (%s); want the pass", chose(t, in, d), d.Reason)
	}
}

// TestBounceOffAttackTriggerPays: no vigilance, but "whenever this
// attacks, draw a card" pays for the attack alone.
func TestBounceOffAttackTriggerPays(t *testing.T) {
	draw := func(c *protocol.CardView) {
		c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{Kind: "triggered", Label: "Y'shtola — draw a card",
			Purpose: &protocol.PurposeView{Fires: "self_attacks", Draws: 1}})
	}
	in := bounceOffBoard(t, draw)
	d := decideWith(t, in, nil)
	if !attacked(t, in, d) || !strings.Contains(d.Reason, "attack triggers") {
		t.Fatalf("decided %q (%s); want the attack for its trigger", chose(t, in, d), d.Reason)
	}
	if off := decideWith(t, in, noBounceOff); attacked(t, in, off) {
		t.Fatalf("switch off: decided %q (%s); want the pass", chose(t, in, off), off.Reason)
	}
}

// TestBounceOffPingIsNotCountedTwice: Hellrider's DamageDefender is
// pingPrice's; the bounce-off price adds nothing for it.
func TestBounceOffPingIsNotCountedTwice(t *testing.T) {
	in := bounceOffBoard(t)
	rider := creature(cardID(2), 0, "Hellrider", 3, 3, tapped())
	rider.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Hellrider — 1 damage",
		Purpose: &protocol.PurposeView{Fires: "creature_attacks", DamageDefender: 1}}}
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, rider)
	on := decideWith(t, in, nil)
	off := decideWith(t, in, noBounceOff)
	if chose(t, in, on) != chose(t, in, off) {
		t.Fatalf("decided %q (%s) with the switch and %q (%s) without; want the same", chose(t, in, on), on.Reason, chose(t, in, off), off.Reason)
	}
	if strings.Contains(on.Reason, "attack triggers") {
		t.Fatalf("reason %q counts the ping as an attack trigger", on.Reason)
	}
}

// TestBounceOffDownsides: a vigilant bounce-off attack with any
// downside is not sent.
func TestBounceOffDownsides(t *testing.T) {
	cases := []struct {
		name  string
		shape func(in *aiseat.Input)
	}{
		{"a double block kills it", func(in *aiseat.Input) {
			for s := 1; s <= 3; s++ {
				in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, creature(cardID(910+s), s, "Bear", 2, 2))
			}
		}},
		{"an attack tax", func(in *aiseat.Input) {
			for i := range in.Moves {
				if in.Moves[i].Kind == legal.KindAttack {
					in.Moves[i].Cost = &legal.MoveCost{Mana: "{2}"}
				}
			}
		}},
		{"an opponent's attack-count punisher", func(in *aiseat.Input) {
			aurelia := creature(cardID(920), 1, "Aurelia", 4, 4, tapped())
			aurelia.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Aurelia — draw",
				Purpose: &protocol.PurposeView{Fires: "player_attacks", AttackersAtLeast: 1, Draws: 1}}}
			in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, aurelia)
		}},
		{"an opponent's attacks-you trigger", func(in *aiseat.Input) {
			miasma := protocol.CardView{InstanceID: cardID(921), Name: "Hissing Miasma", TypeLine: "Enchantment",
				Owner: in.View.Seats[2].ID, Controller: in.View.Seats[2].ID,
				AbilityRows: []protocol.AbilityRowView{{Kind: "triggered",
					Label: "Whenever a creature attacks you, its controller loses 1 life."}}}
			in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, miasma)
		}},
		{"a forced sacrifice", func(in *aiseat.Input) {
			in.View.Battlefield.Cards[0].AbilityRows = []protocol.AbilityRowView{{Kind: "triggered",
				Label: "Y'shtola — sacrifice it at end of combat"}}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := bounceOffBoard(t, keywords("vigilance"))
			tc.shape(&in)
			if d := decideWith(t, in, nil); attacked(t, in, d) {
				t.Fatalf("decided %q (%s); want the pass", chose(t, in, d), d.Reason)
			}
		})
	}
}

// TestBounceOffLeavesARealAttackAlone: an attack that clears the bar is
// still preferred to a bounce-off.
func TestBounceOffLeavesARealAttackAlone(t *testing.T) {
	in := bounceOffBoard(t, keywords("vigilance"))
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, creature(cardID(3), 0, "Ogre", 5, 5))
	in.Moves = append(in.Moves, attackMove(t, 0, cardID(3), 1), attackMove(t, 0, cardID(3), 2), attackMove(t, 0, cardID(3), 3))
	on := decideWith(t, in, nil)
	off := decideWith(t, in, noBounceOff)
	if chose(t, in, on) != chose(t, in, off) {
		t.Fatalf("decided %q (%s) with the switch and %q (%s) without; want the same", chose(t, in, on), on.Reason, chose(t, in, off), off.Reason)
	}
}
