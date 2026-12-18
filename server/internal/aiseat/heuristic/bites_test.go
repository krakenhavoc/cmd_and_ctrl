package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// bites_test.go is #6700's Config.PriceBites: a declared bite (Bite
// Down) is priced by the biter's damage, which protection prevents.

// biteDown is Bite Down in seat 0's hand, declared as the catalog
// declares it since #6700 when declared is set.
func biteDown(declared bool) protocol.CardView {
	c := protocol.CardView{
		InstanceID: cardID(90), Name: "Bite Down", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Instant", ManaCost: "{1}{G}", KnownByYou: true,
	}
	answers := []string{"remove"}
	c.Purpose = &protocol.PurposeView{Answers: &answers}
	if declared {
		c.Purpose.Targets = &[]protocol.TargetPurposeView{{Slot: 0, Bites: true}}
	}
	return c
}

func biteMove(t *testing.T, biter, victim, label string) legal.Move {
	b, v := cardTarget(biter), cardTarget(victim)
	v["slot"] = "1"
	return castMoveSlots(t, label, b, v)
}

// castMoveSlots is castMove with the slot as a number, as the enumerator
// sends it.
func castMoveSlots(t *testing.T, label string, targets ...map[string]string) legal.Move {
	var ts []map[string]any
	for _, tg := range targets {
		m := map[string]any{"kind": tg["kind"], "id": tg["id"], "slot": 0}
		if tg["slot"] == "1" {
			m["slot"] = 1
		}
		ts = append(ts, m)
	}
	m := castMove(t, 0, cardID(90), label)
	m.Params = mustJSON(t, map[string]any{"instance_id": cardID(90), "from_zone": "hand", "targets": ts})
	return m
}

// biteBoard: the bot's 1/1 Elf and 4/4 Goreclaw; the opponent's 5/5
// Aurelia with protection from creatures and a 3/3 Hart.
func biteBoard(declared bool) protocol.GameView {
	elf := creature(cardID(1), 0, "Elvish Mystic", 1, 1)
	gore := creature(cardID(2), 0, "Goreclaw", 4, 4)
	aurelia := creature(cardID(3), 1, "Aurelia", 5, 5, func(c *protocol.CardView) {
		c.Protection = []protocol.ProtectionView{{Printed: "creatures", Kind: "card_type", Value: "creature"}}
		c.Abilities = []string{"flying", "protection from creatures"}
	})
	hart := creature(cardID(4), 1, "Hart", 3, 3)
	bf := append([]protocol.CardView{elf, gore, aurelia, hart}, manaLands(2, 0, 100)...)
	return newView([]protocol.PlayerView{newSeat(0, withHand(biteDown(declared))), newSeat(1)},
		withBattlefield(bf...), withTurn(5, 0, "precombat_main"))
}

func biteMoves(t *testing.T) []legal.Move {
	return []legal.Move{
		passMove(0),
		biteMove(t, cardID(1), cardID(3), "Cast Bite Down targeting Elvish Mystic and Aurelia"),
		biteMove(t, cardID(2), cardID(3), "Cast Bite Down targeting Goreclaw and Aurelia"),
		biteMove(t, cardID(1), cardID(4), "Cast Bite Down targeting Elvish Mystic and Hart"),
		biteMove(t, cardID(2), cardID(4), "Cast Bite Down targeting Goreclaw and Hart"),
	}
}

// judged-a8d07aa9-807-s2: Bite Down into protection from creatures
// prevents all its damage; the bot bites the Hart with Goreclaw, the
// only pick that kills, instead. Undeclared or with the switch off, the
// Aurelia pick is still priced as her removal.
func TestABiteIsPricedByTheBitersDamage(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.PriceBites = false
	for _, tc := range []struct {
		name     string
		declared bool
		pol      *heuristic.Policy
		want     string
	}{
		{"declared", true, heuristic.New(), "Cast Bite Down targeting Goreclaw and Hart"},
		{"declares nothing", false, heuristic.New(), "Cast Bite Down targeting Elvish Mystic and Aurelia"},
		{"declared, switch off", true, heuristic.NewWithConfig(off), "Cast Bite Down targeting Elvish Mystic and Aurelia"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, moves := biteBoard(tc.declared), biteMoves(t)
			d := decide(t, tc.pol, input(0, v, moves...))
			if got := moves[d.Index].Label; got != tc.want {
				t.Fatalf("chose %q (%s), want %q", got, d.Reason, tc.want)
			}
		})
	}
	// The protected pick is worth no more than passing; the Elf's 1
	// damage at the 3/3 is only a chip.
	pol := heuristic.New()
	v, moves := biteBoard(true), biteMoves(t)
	pass := castValue(t, pol, v, moves, 0)
	if aur := castValue(t, pol, v, moves, 2); aur > pass {
		t.Errorf("Goreclaw at protected Aurelia priced %.2f, above passing (%.2f)", aur, pass)
	}
	if chip, kill := castValue(t, pol, v, moves, 3), castValue(t, pol, v, moves, 4); chip >= kill {
		t.Errorf("Elvish Mystic's chip at the Hart (%.2f) priced at or above Goreclaw's kill (%.2f)", chip, kill)
	}
}
