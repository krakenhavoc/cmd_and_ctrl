package heuristic_test

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_blocks_test.go pins the round-5 attack windows of #6609 and the
// focus sizing of #6608: a free block stops the attack
// (Config.AttackFreeBlocks), a dying attacker pays its death triggers
// (Config.AttackDeathTriggers), a defender's token trades at its share
// (Config.AttackTokenTrades), the attrition plan tries an open seat
// first (Config.AttritionOpenSeats), and the focus bonus is sized by the
// attacker's damage (Config.FocusByDamage).

func tokenOf(c protocol.CardView) protocol.CardView {
	c.IsToken = true
	return c
}

// everySeatAttack is an attack at each of seats 1–3 by each attacker.
func everySeatAttack(t *testing.T, attackers ...string) []legal.Move {
	moves := []legal.Move{passMove(0)}
	for _, a := range attackers {
		for s := 1; s <= 3; s++ {
			moves = append(moves, attackMove(t, 0, a, s))
		}
	}
	return moves
}

// TestAttackIntoAFreeBlockerIsWorthNothing is judged-7326cb51-1337-s0's
// Teysa: a 2/4 into seats whose untapped 1/4 blocks it and lives. The
// damage never connects, so the attack is not made.
func TestAttackIntoAFreeBlockerIsWorthNothing(t *testing.T) {
	cards := []protocol.CardView{creature(cardID(1), 0, "Teysa", 2, 4)}
	for s := 1; s <= 3; s++ {
		cards = append(cards, creature(cardID(100+s), s, "Wall", 1, 4))
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(cards...), withTurn(11, 0, "declare_attackers"))
	in := input(0, v, everySeatAttack(t, cardID(1))...)
	if d := decideWith(t, in, nil); in.Moves[d.Index].Kind != legal.KindPass {
		t.Fatalf("decided %q (%s); want to pass, every seat blocks for free", chose(t, in, d), d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.AttackFreeBlocks = false })
	if in.Moves[off.Index].Kind == legal.KindPass {
		t.Fatalf("knob off: passed (%s); want the old attack into the free block", off.Reason)
	}
}

// deathAttackBoard is judged-7326cb51-1337-s0's Midnight Reaper: a 3/2
// whose death draws a card, with an edict payoff and a death-trigger
// doubler at home, into seats with a 4/4 that would kill it.
func deathAttackBoard(t *testing.T) (protocol.GameView, []legal.Move) {
	reaper := creature(cardID(1), 0, "Reaper", 3, 2)
	reaper.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "draw a card",
		Purpose: &protocol.PurposeView{DeathPayoff: true, Draws: 1}}}
	butcher := creature(cardID(2), 0, "Butcher", 5, 4, sick(), keywords("flying"))
	remove := []string{"remove"}
	butcher.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "each opponent sacrifices a creature",
		Purpose: &protocol.PurposeView{DeathPayoff: true, Answers: &remove}}}
	teysa := creature(cardID(3), 0, "Teysa", 2, 4, tapped())
	teysa.Purpose = &protocol.PurposeView{DeathExtraTriggers: 1}
	cards := []protocol.CardView{reaper, butcher, teysa}
	for s := 1; s <= 3; s++ {
		cards = append(cards, creature(cardID(100+s), s, "Ape", 4, 4), creature(cardID(110+s), s, "Bear", 2, 2, tapped()))
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(cards...), withTurn(11, 0, "declare_attackers"))
	return v, everySeatAttack(t, cardID(1))
}

func TestAttackerWhoseDeathPaysAttacks(t *testing.T) {
	v, moves := deathAttackBoard(t)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if in.Moves[d.Index].Kind != legal.KindAttack {
		t.Fatalf("decided %q (%s); want the Reaper to attack, its death costs each seat two creatures", chose(t, in, d), d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.AttackDeathTriggers = false })
	if in.Moves[off.Index].Kind != legal.KindPass {
		t.Fatalf("knob off: decided %q (%s); want the old pass", chose(t, in, off), off.Reason)
	}
}

// TestAttackIntoATokenTrade: a 2/2 into seats whose untapped 2/2 token
// trades with it. The defender gives up a token's share for a card, so
// it blocks, and the attack is not made.
func TestAttackIntoATokenTrade(t *testing.T) {
	cards := []protocol.CardView{creature(cardID(1), 0, "Bear", 2, 2)}
	for s := 1; s <= 3; s++ {
		cards = append(cards, tokenOf(creature(cardID(100+s), s, "Soldier", 2, 2)))
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(cards...), withTurn(11, 0, "declare_attackers"))
	in := input(0, v, everySeatAttack(t, cardID(1))...)
	if d := decideWith(t, in, nil); in.Moves[d.Index].Kind != legal.KindPass {
		t.Fatalf("decided %q (%s); want to pass, a token trades for the Bear", chose(t, in, d), d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.AttackTokenTrades = false })
	if in.Moves[off.Index].Kind == legal.KindPass {
		t.Fatalf("knob off: passed (%s); want the old attack", off.Reason)
	}
}

// TestAttritionGoesAtAnOpenSeat is judged-7e6d0215-503-s2: Goreclaw's
// attrition line goes at the seat with no creatures, not into the
// threat leader's untapped 4/4.
func TestAttritionGoesAtAnOpenSeat(t *testing.T) {
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Goreclaw", 4, 3, commander()),
		creature(cardID(2), 0, "Old Gnawbone", 7, 7, sick(), keywords("flying")),
		creature(cardID(200), 1, "Dragonborn Champion", 5, 3, sick(), keywords("trample")),
		creature(cardID(300), 3, "Adeline", 4, 4, sick(), commander(), keywords("vigilance")),
		creature(cardID(301), 3, "Human", 1, 1, tapped(), sick()),
		creature(cardID(302), 3, "Human", 1, 1, tapped(), sick()),
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(36)), newSeat(2, withLife(38)), newSeat(3)},
		withBattlefield(cards...), withTurn(13, 0, "declare_attackers"))
	in := input(0, v, everySeatAttack(t, cardID(1))...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Seat2") {
		t.Fatalf("decided %q (%s); want Goreclaw at the open seat", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.AttritionOpenSeats = false })
	if got := chose(t, in, off); strings.Contains(got, "Seat2") {
		t.Fatalf("knob off: decided %q (%s); want the old line at a seat with a blocker", got, off.Reason)
	}
}

var attackPlus = regexp.MustCompile(`\(\+(-?[0-9.]+)\)$`)

// TestFocusBonusBySize is judged-df04bd5c-692-s1's Goblin: a 1/1's poke
// at the focus seat earns a quarter of the focus bonus, a 4/4's the whole.
func TestFocusBonusBySize(t *testing.T) {
	value := func(power int, tweak func(*heuristic.Config)) float64 {
		cards := []protocol.CardView{creature(cardID(1), 0, "Attacker", power, power)}
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
			withBattlefield(cards...), withTurn(11, 0, "declare_attackers"))
		in := input(0, v, passMove(0), attackMove(t, 0, cardID(1), 1))
		d := decideWith(t, in, tweak)
		m := attackPlus.FindStringSubmatch(d.Reason)
		if m == nil || !strings.Contains(d.Reason, "(focus)") {
			t.Fatalf("power %d: reason %q; want a focus attack with its value", power, d.Reason)
		}
		f, _ := strconv.ParseFloat(m[1], 64)
		return f
	}
	flat := func(c *heuristic.Config) { c.FocusByDamage = false }
	if on, off := value(1, nil), value(1, flat); off-on < 0.74 || off-on > 0.76 {
		t.Fatalf("a 1/1: %.2f sized, %.2f flat; want the sized bonus 0.75 smaller", on, off)
	}
	if on, off := value(4, nil), value(4, flat); on != off {
		t.Fatalf("a 4/4: %.2f sized, %.2f flat; want the whole bonus", on, off)
	}
}
