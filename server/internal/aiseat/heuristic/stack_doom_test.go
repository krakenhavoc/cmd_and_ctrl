package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_doom_test.go is #3615's Config.PriceStackDoom: removal on top of
// another seat's removal at the same creature.

// myBolt is the bot's own Lightning Bolt in hand, declared as 3 damage.
func myBolt(id string) protocol.CardView {
	c := spell(id, 0, "Lightning Bolt", "{R}")
	c.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 3}}, Answers: &[]string{"remove"}}
	return c
}

// boltOnTheStack is three seats: seat 1 has just cast a Bolt at seat 2's
// creature `target`, and the bot (seat 0) holds a Bolt of its own.
func boltOnTheStack(t *testing.T, target protocol.CardView, pending int) (protocol.GameView, string) {
	t.Helper()
	mine := cardID(20)
	cards := append([]protocol.CardView{target}, manaLands(1, 0, 100)...)
	var stack []protocol.CardView
	var items []protocol.StackItemView
	for i := 0; i < pending; i++ {
		c, it := bolt(1, cardID(30+i), target.InstanceID, 3)
		stack = append(stack, c)
		items = append(items, it)
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myBolt(mine))), newSeat(1), newSeat(2)},
		withBattlefield(cards...), withStack(stack...), withStackItems(items...),
		withTurn(5, 1, "precombat_main"),
	)
	return v, mine
}

func noStackDoom() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceStackDoom = false
	return heuristic.NewWithConfig(c)
}

// The arena's case: seat 1 Bolts seat 2's Bear, and the bot is offered
// the same Bear. The first Bolt already kills it, so the bot keeps its
// card. With the price off it fires a second Bolt into a dead Bear.
func TestNoSecondBoltAtABearTheStackAlreadyKills(t *testing.T) {
	bear := creature(cardID(1), 2, "Bear", 2, 2)
	v, mine := boltOnTheStack(t, bear, 1)
	in := input(0, v, passMove(0), castMove(t, 0, mine, "Cast Lightning Bolt targeting Bear", cardTarget(bear.InstanceID)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to keep its Bolt", got)
	}
	if got := chose(t, in, decide(t, noStackDoom(), in)); got == "Pass priority" {
		t.Errorf("with PriceStackDoom off the heuristic passed; the test no longer shows the difference")
	}
}

// Damage already on its way counts toward the kill: one Bolt at a 4/4
// leaves it alive, and the bot's Bolt finishes it, so the pick is priced
// as the kill rather than as chip damage. Two Bolts already kill it.
func TestPendingDamageCountsTowardTheKill(t *testing.T) {
	ogre := creature(cardID(1), 2, "Ogre", 4, 4)
	cast := func(v protocol.GameView, mine string) float64 {
		in := input(0, v, passMove(0), castMove(t, 0, mine, "Bolt the Ogre", cardTarget(ogre.InstanceID)))
		return rankValue(t, heuristic.New(), in, "Bolt the Ogre")
	}
	alone, mine := boltOnTheStack(t, ogre, 0)
	one, _ := boltOnTheStack(t, ogre, 1)
	two, _ := boltOnTheStack(t, ogre, 2)
	chip, finish, waste := cast(alone, mine), cast(one, mine), cast(two, mine)
	if !(finish > chip) {
		t.Errorf("Bolt finishing a Bolted Ogre priced %.3f, not above chip damage %.3f", finish, chip)
	}
	if waste > chip || !(waste < finish) {
		t.Errorf("a third Bolt at a doomed Ogre priced %.3f, want no more than chip damage %.3f and below the kill %.3f", waste, chip, finish)
	}
}

// The bot's own creature is not "doomed" in its favour: an opponent's
// Bolt at the bot's Bear does not make the bot's own removal of it free.
// And an item the target's controller cast at its own creature is not
// harm from the table.
func TestStackDoomReadsOnlyHarmFromAnotherSeat(t *testing.T) {
	bear := creature(cardID(1), 2, "Bear", 2, 2)
	mine := cardID(20)
	c, it := bolt(2, cardID(30), bear.InstanceID, 3)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myBolt(mine))), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{bear}, manaLands(1, 0, 100)...)...),
		withStack(c), withStackItems(it), withTurn(5, 1, "precombat_main"),
	)
	in := input(0, v, passMove(0), castMove(t, 0, mine, "Cast Lightning Bolt targeting Bear", cardTarget(bear.InstanceID)))
	on := rankValue(t, heuristic.New(), in, "Cast Lightning Bolt targeting Bear")
	off := rankValue(t, noStackDoom(), in, "Cast Lightning Bolt targeting Bear")
	if !nearly(on, off) {
		t.Errorf("a Bolt its own controller cast priced the bot's Bolt %.3f, want the unchanged %.3f", on, off)
	}
}

// oRingOnTheStack is #6771's B 11026 window: seat 1's Oblivion Ring
// trigger targets seat 2's Acidic Slime, and the bot holds Path to
// Exile. declares false leaves the trigger's row without a purpose.
func oRingOnTheStack(t *testing.T, declares bool) aiseat.Input {
	t.Helper()
	slime := creature(cardID(1), 2, "Acidic Slime", 2, 2, keywords("deathtouch"))
	slime.ManaCost = "{3}{G}{G}"
	ring := protocol.CardView{InstanceID: cardID(2), Name: "Oblivion Ring", Owner: seatID(1).String(), Controller: seatID(1).String(),
		TypeLine: "Enchantment", ManaCost: "{2}{W}", KnownByYou: true}
	row := protocol.AbilityRowView{Kind: "triggered", Label: "Exile another target nonland permanent"}
	if declares {
		row.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, RemovesByExile: true}
	}
	ring.AbilityRows = []protocol.AbilityRowView{row}
	path := spell(cardID(20), 0, "Path to Exile", "{W}")
	path.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Exiles: true}}, Answers: &[]string{"remove"}}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(path)), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{slime, ring}, manaLands(1, 0, 100)...)...),
		withStackItems(protocol.StackItemView{
			ID: "item-ring", Kind: "triggered", Controller: seatID(1).String(), Owner: seatID(1).String(),
			SourceCardID: ring.InstanceID, Label: "Oblivion Ring — exile another target nonland permanent",
			Targets: []protocol.TargetRefView{{Kind: "card", ID: slime.InstanceID}},
		}),
		withTurn(5, 1, "precombat_main"),
	)
	return input(0, v, passMove(0), castMove(t, 0, path.InstanceID, "Cast Path to Exile targeting Acidic Slime", cardTarget(slime.InstanceID)))
}

// The bot keeps Path when an opponent's Oblivion Ring trigger already
// exiles the Slime. A trigger that declares nothing is not read.
func TestNoPathAtAPermanentAnOblivionRingTriggerTakes(t *testing.T) {
	if in := oRingOnTheStack(t, true); chose(t, in, decide(t, heuristic.New(), in)) != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to keep Path to Exile", chose(t, in, decide(t, heuristic.New(), in)))
	}
	if in := oRingOnTheStack(t, false); chose(t, in, decide(t, heuristic.New(), in)) == "Pass priority" {
		t.Errorf("with the trigger undeclared the heuristic passed; the test no longer shows the difference")
	}
}

// #6771's A 11004 window: seat 1's Ashes to Ashes (declared removal since
// #6842) already exiles seat 2's Sheoldred, so the bot keeps Pongify for
// the next threat instead of answering the same creature again.
func TestNoPongifyAtACreatureAshesToAshesTakes(t *testing.T) {
	sheoldred := creature(cardID(1), 2, "Sheoldred, the Apocalypse", 4, 5, keywords("deathtouch"))
	sheoldred.ManaCost = "{2}{B}{B}"
	other := creature(cardID(3), 2, "Bear", 2, 2)
	ashes := spell(cardID(30), 1, "Ashes to Ashes", "{1}{B}{B}")
	ashes.TypeLine = "Sorcery"
	ashes.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, RemovesByExile: true}
	pongify := spell(cardID(20), 0, "Pongify", "{U}")
	pongify.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(pongify)), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{sheoldred, other}, manaLands(1, 0, 100)...)...),
		withStack(ashes),
		withStackItems(protocol.StackItemView{
			ID: "item-ashes", Kind: "spell", Controller: seatID(1).String(), Owner: seatID(1).String(),
			SourceCardID: ashes.InstanceID,
			Targets:      []protocol.TargetRefView{{Kind: "card", ID: sheoldred.InstanceID}, {Kind: "card", ID: other.InstanceID, Slot: 1}},
		}),
		withTurn(5, 1, "precombat_main"),
	)
	in := input(0, v, passMove(0), castMove(t, 0, pongify.InstanceID, "Cast Pongify targeting Sheoldred, the Apocalypse", cardTarget(sheoldred.InstanceID)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to keep Pongify", got)
	}
	if got := chose(t, in, decide(t, noStackDoom(), in)); got == "Pass priority" {
		t.Errorf("with PriceStackDoom off the heuristic passed; the test no longer shows the difference")
	}
}
