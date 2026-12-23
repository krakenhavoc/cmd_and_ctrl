package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_hit_trigger_test.go pins Config.AttackPricesHitTriggers
// (#7351): an attack that connects with a player adds the attacker's
// "deals combat damage to a player" triggers, which an attack at a
// planeswalker does not fire.

func yuriko(id string) protocol.CardView {
	return creature(id, 0, "Yuriko, the Tiger's Shadow", 1, 3, commander(), func(c *protocol.CardView) {
		c.TypeLine = "Legendary Creature — Human Ninja"
		c.ManaCost = "{1}{U}{B}"
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Yuriko, the Tiger's Shadow — reveal the top card of your library"}}
	})
}

// yurikoBoard is judged-02a5dffd-1664-s1 cut down: my Yuriko and no
// untapped opposing creature; seat 1 on 22 life controls Nissa on 8
// loyalty, seat 2 is on 9, seat 3 is out.
func yurikoBoard(t *testing.T, atk protocol.CardView) (protocol.GameView, []legal.Move) {
	t.Helper()
	nissa := walkerCard(cardID(900), 1, "Nissa, Who Shakes the World", 8)
	nissa.ManaCost = "{3}{G}{G}"
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3, withEliminated())}
	seats[0].Life = 30
	seats[1].Life = 22
	seats[2].Life = 9
	v := newView(seats, withBattlefield(atk, nissa,
		creature(cardID(901), 1, "Llanowar Elves", 1, 1, tapped()),
		creature(cardID(902), 2, "Bear", 2, 2, tapped()),
		walkerCard(cardID(903), 1, "Tamiyo, Field Researcher", 5),
		walkerCard(cardID(904), 1, "Vraska, Golgari Queen", 6),
		creature(cardID(905), 1, "Atraxa, Praetors' Voice", 4, 4, tapped(), commander())),
		withTurn(34, 0, "declare_attackers"))
	moves := []legal.Move{
		passMove(0),
		attackMove(t, 0, atk.InstanceID, 1),
		attackMove(t, 0, atk.InstanceID, 2),
		walkerAttackMove(t, 0, atk.InstanceID, cardID(900), "Nissa, Who Shakes the World"),
	}
	return v, moves
}

func TestYurikoAttacksAPlayerOverOneLoyalty(t *testing.T) {
	v, moves := yurikoBoard(t, yuriko(cardID(1)))
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); strings.Contains(got, "Nissa") || !strings.Contains(got, "Attack") {
		t.Fatalf("decided %q (%s); want Yuriko at a player", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.AttackPricesHitTriggers = false })
	if got := chose(t, in, off); !strings.Contains(got, "Nissa") {
		t.Fatalf("switch off: decided %q (%s); want the attack at Nissa", got, off.Reason)
	}
}

// A creature with no hit trigger is priced as before: a vanilla 1/3
// still goes at Nissa.
func TestAVanillaAttackerStillAttacksThePlaneswalker(t *testing.T) {
	wall := creature(cardID(1), 0, "Vanilla", 1, 3)
	v, moves := yurikoBoard(t, wall)
	in := input(0, v, moves...)
	if got := chose(t, in, decideWith(t, in, nil)); !strings.Contains(got, "Nissa") {
		t.Fatalf("decided %q; want the attack at Nissa", got)
	}
}
