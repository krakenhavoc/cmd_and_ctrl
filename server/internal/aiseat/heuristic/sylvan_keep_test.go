package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sylvan_keep_test.go covers Config.PriceSylvanKeep (#9039): Sylvan
// Library's "pay 4 life to keep it?" with room in the hand is priced by
// the card, not by the life proxy.

func sylvanKeepFlat() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.PriceSylvanKeep = false
	return c
}

// sylvanFlatKeep is sylvanflat with #9039's keep price off too: every
// card is taken at the life proxy.
func sylvanFlatKeep() heuristic.Config {
	c := sylvanFlat()
	c.PriceSylvanKeep = false
	return c
}

func avenger(id string) protocol.CardView {
	c := creature(id, 0, "Avenger of Zendikar", 5, 5)
	c.ManaCost = "{5}{G}{G}"
	c.TypeLine = "Creature — Elemental"
	return c
}

// myForests is n untapped Forests of seat 0's on the battlefield.
func myForests(n int) []protocol.CardView {
	out := make([]protocol.CardView, n)
	for i := range out {
		out[i] = handForest(cardID(500 + i))
		out[i].ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{G}"}}
	}
	return out
}

// sylvanKeep is seat 0's draw step at `life` on `sources` lands, holding
// `card` (drawn this turn), asked whether to pay 4 life to keep it.
func sylvanKeep(t *testing.T, cfg heuristic.Config, life, sources int, card protocol.CardView) string {
	t.Helper()
	return sylvanKeepFacing(t, cfg, life, sources, 0, card)
}

// sylvanKeepFacing is sylvanKeep with `attackers` 4/4s on seat 1's side.
func sylvanKeepFacing(t *testing.T, cfg heuristic.Config, life, sources, attackers int, card protocol.CardView) string {
	t.Helper()
	const id = "sylvan-keep"
	seat := newSeat(0, withLife(life), withHand(card, handForest(cardID(399))))
	seat.LandDropsPerTurn = 1
	bf := myForests(sources)
	for i := range attackers {
		bf = append(bf, creature(cardID(600+i), 1, "Beast", 4, 4))
	}
	v := newView([]protocol.PlayerView{seat, newSeat(1), newSeat(2), newSeat(3)},
		withTurn(9, 0, "draw"), withBattlefield(bf...),
		withChoice(protocol.PendingChoiceView{
			ID: id, Kind: "confirm", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(), Count: 1,
			Reason:      fmt.Sprintf("Sylvan Library — %s: pay 4 life to keep it?", card.Name),
			AcceptLabel: "Pay 4 life", DeclineLabel: "Put it on top",
			LifeCost: 4, AcceptKeepsCard: true,
		}))
	yes := choiceMove(t, 0, id, "Pay 4 life", map[string]any{"apply": true})
	yes.Cost = &legal.MoveCost{Life: 4}
	in := input(0, v, yes, choiceMove(t, 0, id, "Put it on top", map[string]any{"apply": false}))
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

// TestSylvanLibraryKeepsByTheCard: at 20 life the bot puts back a Mind
// Stone and pays for an Avenger of Zendikar it can cast this turn; at
// 40 it pays for both. Off, it pays for every card at 20.
func TestSylvanLibraryKeepsByTheCard(t *testing.T) {
	for _, tc := range []struct {
		name string
		cfg  heuristic.Config
		life int
		card protocol.CardView
		want string
	}{
		{"Mind Stone at 20", heuristic.DefaultConfig(), 20, mindStone(cardID(301)), "Put it on top"},
		{"Avenger at 20", heuristic.DefaultConfig(), 20, avenger(cardID(302)), "Pay 4 life"},
		{"Mind Stone at 40", heuristic.DefaultConfig(), 40, mindStone(cardID(301)), "Pay 4 life"},
		{"Avenger at 40", heuristic.DefaultConfig(), 40, avenger(cardID(302)), "Pay 4 life"},
		{"Llanowar Elves at 20", heuristic.DefaultConfig(), 20, llanowarElves(cardID(303), 0), "Put it on top"},
		{"Mind Stone at 20, switch off", sylvanKeepFlat(), 20, mindStone(cardID(301)), "Pay 4 life"},
		{"Llanowar Elves at 20, switch off", sylvanKeepFlat(), 20, llanowarElves(cardID(303), 0), "Pay 4 life"},
	} {
		if got := sylvanKeep(t, tc.cfg, tc.life, 6, tc.card); got != tc.want {
			t.Errorf("%s: chose %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestSylvanKeepReadsTheAttackComing pins how #9039's keep price and
// #9036's Config.ConfirmLifeReadsAttack combine: the attack read is added
// to the life's price first, and the card is weighed against that. At 16
// life a castable Avenger of Zendikar is bought with nothing to attack
// and put back facing a reach of 8; at 30 it is bought either way. With
// the attack read off it is bought at 16 facing the same board.
func TestSylvanKeepReadsTheAttackComing(t *testing.T) {
	noAttack := heuristic.DefaultConfig()
	noAttack.ConfirmLifeReadsAttack = false
	for _, tc := range []struct {
		name            string
		cfg             heuristic.Config
		life, attackers int
		want            string
	}{
		{"16 life, nothing to attack", heuristic.DefaultConfig(), 16, 0, "Pay 4 life"},
		{"16 life, a board that reaches 8", heuristic.DefaultConfig(), 16, 2, "Put it on top"},
		{"30 life, the same board", heuristic.DefaultConfig(), 30, 2, "Pay 4 life"},
		{"16 life, the same board, attack read off", noAttack, 16, 2, "Pay 4 life"},
	} {
		if got := sylvanKeepFacing(t, tc.cfg, tc.life, 6, tc.attackers, avenger(cardID(302))); got != tc.want {
			t.Errorf("%s: chose %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestSylvanLibraryKeepFallsBackWithoutTheCard: a prompt naming no card
// in hand ("that card") keeps the flat answer.
func TestSylvanLibraryKeepFallsBackWithoutTheCard(t *testing.T) {
	c := mindStone(cardID(301))
	c.Name = "Hidden"
	const id = "sylvan-keep"
	seat := newSeat(0, withLife(20), withHand(c))
	v := newView([]protocol.PlayerView{seat, newSeat(1)},
		withTurn(9, 0, "draw"), withBattlefield(myForests(6)...),
		withChoice(protocol.PendingChoiceView{
			ID: id, Kind: "confirm", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(), Count: 1,
			Reason: "Sylvan Library — that card: pay 4 life to keep it?", AcceptLabel: "Pay 4 life", DeclineLabel: "Put it on top",
			LifeCost: 4, AcceptKeepsCard: true,
		}))
	yes := choiceMove(t, 0, id, "Pay 4 life", map[string]any{"apply": true})
	yes.Cost = &legal.MoveCost{Life: 4}
	in := input(0, v, yes, choiceMove(t, 0, id, "Put it on top", map[string]any{"apply": false}))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pay 4 life" {
		t.Errorf("chose %q, want the flat answer", got)
	}
}
