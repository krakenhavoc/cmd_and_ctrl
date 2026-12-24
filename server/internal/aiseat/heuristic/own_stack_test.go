package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_stack_test.go — Config.AbilitiesOnStack: a graveyard exile at a
// card the bot's own stack item already targets is worth nothing. The
// round-11 self-play scan had Scavenging Ooze's exile stacked 27 times at
// one Cathar Commando in an opponent's upkeep (B 13101 turn 7).

// sashOnStack is seat 0's pending Lion Sash exile at card target.
func sashOnStack(target string) protocol.StackItemView {
	return protocol.StackItemView{
		ID: "item-sash", Kind: "activated", Controller: seatID(0).String(),
		SourceCardID: cardID(1), Label: sashRow,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: target}},
	}
}

func TestAbilitiesOnStackPassesOnACardItAlreadyExiles(t *testing.T) {
	v := sinkBoard("upkeep", 1)
	withStackItems(sashOnStack(cardID(30)))(&v)
	titan := sashMove(t, cardID(1), cardID(30), "Opposing Titan")
	in := input(0, v, passMove(0), titan)
	old := withConfig(func(c *heuristic.Config) {
		c.AbilitiesOnStack = false
		// #7584's SinkWaitsOnOwnStack would hold the sink behind the
		// bot's own item before this switch is asked.
		c.SinkWaitsOnOwnStack = false
	})
	if got := chose(t, in, decide(t, old, in)); got != titan.Label {
		t.Fatalf("back-out chose %q; want it to reproduce the stacked exile", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Errorf("chose %q (%s); want a pass: the item on the stack already exiles the Titan", got, d.Reason)
	}
}

func TestAbilitiesOnStackTakesAnotherCard(t *testing.T) {
	v := sinkBoard("upkeep", 1)
	withStackItems(sashOnStack(cardID(30)))(&v)
	titan := sashMove(t, cardID(1), cardID(30), "Opposing Titan")
	mountain := sashMove(t, cardID(1), cardID(32), "Opposing Mountain")
	in := input(0, v, passMove(0), titan, mountain)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == titan.Label {
		t.Errorf("chose %q; want anything but the card already on its way out", got)
	}
	if v := rankValue(t, heuristic.New(), in, titan.Label); v > 0 {
		t.Errorf("Titan priced %+.2f; want no more than its mana's cost", v)
	}
}

// pingAt is an activation of Ballista's ping at a permanent.
func pingAt(t *testing.T, src, target, label string) legal.Move {
	m := activateMove(t, 0, src, label, nil, cardTarget(target))
	m.Params = mustJSON(t, map[string]any{"source_card_id": src, "ability_index": 1,
		"targets": []map[string]string{cardTarget(target)}})
	return m
}

// C 13200 round 7: Walking Ballista with three counters pinged a 2/1
// Firebrand Archer four times, the first ping already enough. With one
// ping on the stack at the Archer, a second is worth nothing.
func TestAbilitiesOnStackPingsAToughnessOneCreatureOnce(t *testing.T) {
	b := ballista(cardID(1), 3)
	archer := creature(cardID(40), 1, "Firebrand Archer", 2, 1)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)},
		withBattlefield(append(swamps(3, 40), b, archer)...), withTurn(7, 0, "precombat_main"))
	ping := pingAt(t, cardID(1), cardID(40), "Walking Ballista: ping Firebrand Archer")
	moves := []legal.Move{passMove(0), ping}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Fatalf("fixture: empty stack chose %q (%s); want the ping that kills the Archer", moves[i].Label, why)
	}
	withStackItems(protocol.StackItemView{
		ID: "item-ping", Kind: "activated", Controller: seatID(0).String(), SourceCardID: cardID(1),
		Label:   "Remove a +1/+1 counter from this creature: It deals 1 damage to any target.",
		Targets: []protocol.TargetRefView{{Kind: "card", ID: cardID(40)}},
	})(&v)
	old := withConfig(func(c *heuristic.Config) { c.AbilitiesOnStack = false })
	if i, _ := decideOn(t, old, v, moves...); i != 1 {
		t.Fatalf("back-out chose %q; want it to reproduce the second ping", moves[i].Label)
	}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Errorf("chose %q (%s); want a pass: the ping on the stack already kills the Archer", moves[i].Label, why)
	}
}

// G 13611 round 7: Zacama's destroy went at one Thassa four times, each
// item after the first finding Thassa gone. With an identical activation
// on the stack, the next is not taken.
func TestAbilitiesOnStackDoesNotRepeatADestroy(t *testing.T) {
	const row = "{2}{G}: Destroy target artifact or enchantment."
	zacama := creature(cardID(1), 0, "Zacama, Primal Calamity", 9, 9)
	answers := []string{"remove"}
	zacama.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: row, ManaCost: "{2}{G}",
		Purpose: &protocol.PurposeView{Answers: &answers}}}
	thassa := creature(cardID(40), 1, "Thassa, God of the Sea", 5, 5)
	thassa.TypeLine = "Legendary Enchantment Creature — God"
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)},
		withBattlefield(append(manaLands(9, 0, 100), zacama, thassa)...), withTurn(7, 0, "precombat_main"))
	destroy := activateMove(t, 0, cardID(1), "Zacama: "+row+" targeting Thassa", &legal.MoveCost{Mana: "{2}{G}"}, cardTarget(cardID(40)))
	moves := []legal.Move{passMove(0), destroy}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Fatalf("fixture: empty stack chose %q (%s); want the destroy", moves[i].Label, why)
	}
	withStackItems(protocol.StackItemView{
		ID: "item-z", Kind: "activated", Controller: seatID(0).String(), SourceCardID: cardID(1), Label: row,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: cardID(40)}},
	})(&v)
	old := withConfig(func(c *heuristic.Config) {
		c.AbilitiesOnStack = false
		// #7584's SinkWaitsOnOwnStack would hold the sink behind the
		// bot's own item before this switch is asked.
		c.SinkWaitsOnOwnStack = false
	})
	if i, _ := decideOn(t, old, v, moves...); i != 1 {
		t.Fatalf("back-out chose %q; want it to reproduce the second destroy", moves[i].Label)
	}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Errorf("chose %q (%s); want a pass: the destroy on the stack already takes Thassa", moves[i].Label, why)
	}
}

// ninjutsuItem is seat 0's pending ninjutsu of the Ninja ninja.
func ninjutsuItem(ninja string) protocol.StackItemView {
	return protocol.StackItemView{
		ID: "item-ninjutsu-" + ninja, Kind: "activated", Controller: seatID(0).String(),
		SourceCardID: ninja, Label: "Ninjutsu {1}{U}",
	}
}

// TestAbilitiesOnStackDoesNotNinjutsuTheSameNinjaTwice is #6998: with the
// Ninja's first ninjutsu on the stack, the card is still in hand and the
// row is offered again, but the second activation finds the Ninja gone
// and does nothing, after returning a second unblocked attacker (passaudit2
// seeds 52806 and 52207: Ingenious Infiltrator, Fallen Shinobi).
func TestAbilitiesOnStackDoesNotNinjutsuTheSameNinjaTwice(t *testing.T) {
	thopter := creature(cardID(2), 0, "Ornithopter", 0, 2, keywords("flying"))
	thopter.ManaCost = "{0}"
	v := ninjutsuBoard("declare_blockers", 40, thopter)
	withStackItems(ninjutsuItem(cardID(1)))(&v)
	again := ninjutsuMove(t, cardID(1), cardID(2))
	in := input(0, v, passMove(0), again)
	old := withConfig(func(c *heuristic.Config) { c.AbilitiesOnStack = false })
	if got := chose(t, in, decide(t, old, in)); got != again.Label {
		t.Fatalf("back-out chose %q (%s); want it to reproduce the second ninjutsu", got, decide(t, old, in).Reason)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != passMove(0).Label {
		t.Errorf("chose %q (%s); want a pass: the Ninja's ninjutsu is already on the stack", got, d.Reason)
	}
}

// TestAbilitiesOnStackStillNinjutsusAnotherNinja: the guard reads the
// Ninja, not the keyword. A second Ninja's swap is its own play.
func TestAbilitiesOnStackStillNinjutsusAnotherNinja(t *testing.T) {
	thopter := creature(cardID(2), 0, "Ornithopter", 0, 2, keywords("flying"))
	thopter.ManaCost = "{0}"
	v := ninjutsuBoard("declare_blockers", 40, thopter)
	withStackItems(ninjutsuItem(cardID(9)))(&v)
	move := ninjutsuMove(t, cardID(1), cardID(2))
	in := input(0, v, passMove(0), move)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != move.Label {
		t.Errorf("chose %q; want the ninjutsu: the Ninja on the stack is another card", got)
	}
}
