package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_animate_shield_test.go is #10200: a creature land is not animated
// to block lethal damage with the mana a held flash shield needs.

// squireSwing is judged144's seed 14410202, round 9, seq 1713, cut down:
// on 7 life, with a 1/1 at home, four attackers bring 10, 7 of it past
// the 1/1. Mutavault as a second blocker would hold it to 4, and Selfless
// Squire in hand prevents all of it. Mutavault and lands more untapped lands make the mana: with
// extra 0 there is just enough for the Squire alone.
func squireSwing(t *testing.T, extra int, step string) (aiseat.Input, string) {
	t.Helper()
	sq := squire(cardID(40))
	upcoming := []string{"combat_damage", "end_combat", "postcombat_main", "end"}
	if step == "declare_attackers" {
		upcoming = append([]string{"declare_blockers"}, upcoming...)
	}
	cards := append([]protocol.CardView{mutavault()}, manaLands(3+extra, 0, 100)...)
	cards = append(cards,
		creature(cardID(20), 1, "Elemental", 3, 3, attacking(0)),
		creature(cardID(21), 1, "Zimone, Mystery Unraveler", 3, 3, attacking(0)),
		creature(cardID(22), 1, "Spirit", 2, 2, attacking(0)),
		creature(cardID(23), 1, "Spirit", 2, 2, attacking(0)),
		creature(cardID(30), 0, "Psychosis Crawler", 1, 1))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(7), withHand(sq)), newSeat(1), newSeat(2)},
		withBattlefield(cards...),
		withTurn(9, 1, step), withUpcoming(upcoming...))
	v.Turn.PriorityHolder = 0
	animate := activate(t, 0, cardID(1), "Mutavault: "+mutavaultLabel, nil)
	return input(0, v, passMove(0), animate, castMove(t, 0, cardID(40), "Cast Selfless Squire")), animate.Label
}

func TestALandIsNotAnimatedWithTheHeldShieldsMana(t *testing.T) {
	in, animate := squireSwing(t, 0, "declare_attackers")
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got == animate {
		t.Fatalf("chose %q (%q): the land's {1} leaves 3 mana for the {3}{R} Squire, which prevents the whole swing", got, d.Reason)
	}
	// Once blocks are declared, the mana it kept casts the Squire.
	after, _ := squireSwing(t, 0, "declare_blockers")
	after.Moves = []legal.Move{after.Moves[0], after.Moves[2]}
	if got := chose(t, after, decide(t, heuristic.New(), after)); got != "Cast Selfless Squire" {
		t.Errorf("after blocks: chose %q, want Selfless Squire", got)
	}
	// Without the shield in hand, the land is still the lethal save.
	noShield, animate := squireSwing(t, 0, "declare_attackers")
	noShield.View.Seats[0].Hand = protocol.ZoneView{Kind: "hand", Owner: noShield.View.Seats[0].ID}
	noShield.Moves = noShield.Moves[:2]
	if got := chose(t, noShield, decide(t, heuristic.New(), noShield)); got != animate {
		t.Errorf("no shield in hand: chose %q, want the land animated to block lethal", got)
	}
}

// With a land more, the mana pays for both, so the rule leaves the land's
// price alone: the bot still answers the swing.
func TestALandIsAnimatedWhenTheShieldStaysPaid(t *testing.T) {
	in, animate := squireSwing(t, 1, "declare_attackers")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != animate && got != "Cast Selfless Squire" {
		t.Errorf("chose %q, want the land animated or the Squire cast: five mana pays for both", got)
	}
}
