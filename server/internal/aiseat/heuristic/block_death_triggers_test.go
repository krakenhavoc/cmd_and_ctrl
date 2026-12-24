package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_death_triggers_test.go pins Config.BlockDeathTriggers (#6791) on
// boards cut down from Dn-9027: Edgar Markov's first strike kills the
// creature chumping him, and Cordial Vampire's counters land on the
// unblocked Vampires before they deal damage.

// deathTriggersBlind also turns off #7601's BlockEarlyGrowth (#7477), which
// reads the same first-strike growth, so "off" is the bot before either.
func deathTriggersBlind(c *heuristic.Config) {
	c.BlockDeathTriggers = false
	c.BlockEarlyGrowth = false
}

func edgarVampire(id, name string, power, toughness int, opts ...cardOpt) protocol.CardView {
	c := creature(id, 1, name, power, toughness, opts...)
	c.TypeLine = "Creature — Vampire"
	return c
}

func cordialVampire(id string, power, toughness int) protocol.CardView {
	c := edgarVampire(id, "Cordial Vampire", power, toughness)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "A +1/+1 counter on each Vampire you control",
		Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, TeamCounters: 1, TeamSubtype: "Vampire"}}}
	return c
}

func deathDrainer(id, name string, each int) protocol.CardView {
	c := creature(id, 1, name, 1, 1, tapped())
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: name,
		Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, LoseLifeEachOpponent: each}}}
	return c
}

// edgarBoard is Edgar Markov (first strike) chumped by a Warrior token, with
// Cordial Vampire and three Vampires unblocked for 16, against a Bear card
// still free to block, at life.
func edgarBoard(t *testing.T, life int, edgarOpts []cardOpt, tweak func(*heuristic.Config)) string {
	t.Helper()
	me := seatID(0).String()
	atks := []protocol.CardView{
		edgarVampire(cardID(900), "Edgar Markov", 9, 9, edgarOpts...),
		cordialVampire(cardID(901), 4, 4),
		edgarVampire(cardID(902), "Vampire", 4, 4),
		edgarVampire(cardID(903), "Vampire", 4, 4),
		edgarVampire(cardID(904), "Vampire", 4, 4),
	}
	warrior := asToken(creature(cardID(1), 0, "Warrior", 1, 1))
	warrior.BlockingTarget = atks[0].InstanceID
	bear := creature(cardID(2), 0, "Grizzly Bears", 2, 2)
	cards := []protocol.CardView{warrior, bear}
	var moves []legal.Move
	var names []string
	for _, a := range atks {
		a.Tapped = true
		a.AttackingTarget = me
		cards = append(cards, a)
		moves = append(moves, blockMove(t, 0, bear.InstanceID, a.InstanceID))
		names = append(names, "Block "+a.Name)
	}
	moves = append(moves, finishBlocksMove(0))
	names = append(names, "No blocks")
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(cards...), withTurn(13, 1, "declare_blockers"))
	d := decideWith(t, input(0, v, moves...), tweak)
	if d.Index < 0 || d.Index >= len(names) {
		t.Fatalf("decision index %d out of range", d.Index)
	}
	return names[d.Index]
}

// At 28, 16 unblocked leaves 12: survivable by the damage alone. The
// Warrior's first-strike death grows the four unblocked Vampires, so it
// leaves 8, and the Bears chump.
func TestABlockCountsTheGrowthOfAFirstStrikeDeath(t *testing.T) {
	first := []cardOpt{keywords("first strike")}
	if got := edgarBoard(t, 28, first, nil); got != "Block Vampire" && got != "Block Cordial Vampire" {
		t.Fatalf("chose %q; want the Bears to chump an unblocked Vampire", got)
	}
	if got := edgarBoard(t, 28, first, deathTriggersBlind); got != "No blocks" {
		t.Fatalf("switch off: chose %q; want the old No blocks", got)
	}
	// Without first strike the Warrior dies with the damage, and the
	// counters come too late to add any.
	if got := edgarBoard(t, 28, nil, nil); got != "No blocks" {
		t.Fatalf("no first strike: chose %q; want No blocks", got)
	}
	// Config.BlockEarlyGrowth puts the same counters on the attackers: they
	// count once. At 30 the swing leaves 10, clear of the margin.
	if got := edgarBoard(t, 30, first, nil); got != "No blocks" {
		t.Fatalf("at 30: chose %q; want No blocks, the counters are counted twice", got)
	}
	// Far from the margin the growth changes nothing.
	if got := edgarBoard(t, 60, first, nil); got != "No blocks" {
		t.Fatalf("at 60: chose %q; want No blocks", got)
	}
}

// Chumping the first striker grows the two Vampires left unblocked. At 8,
// Edgar chumped lets 4+2 through and a counter on each: dead. Cordial
// Vampire chumped lets 5+2 through, and its Warrior dies too late to add
// any: 1 left.
func TestAChumpIsPricedWithTheTriggersItsDeathFires(t *testing.T) {
	b := blockTable{
		life: 8,
		attackers: []protocol.CardView{
			edgarVampire(cardID(900), "Edgar", 5, 5, keywords("first strike")),
			cordialVampire(cardID(901), 4, 5),
			edgarVampire(cardID(902), "Vampire", 2, 5),
		},
		blockers: []protocol.CardView{asToken(creature(cardID(1), 0, "Warrior", 1, 1))},
	}
	if got := b.decide(t, nil); got != "Block Cordial Vampire with Warrior" {
		t.Fatalf("chose %q; want the chump that survives", got)
	}
	if got := b.decide(t, deathTriggersBlind); got != "Block Edgar with Warrior" {
		t.Fatalf("switch off: chose %q; want the old chump of Edgar", got)
	}
}

// A chump that saves 2 and costs a drain of 2 on its own death is not made.
func TestAChumpThatFeedsADrainIsNotMade(t *testing.T) {
	b := blockTable{
		life:      9,
		attackers: []protocol.CardView{creature(cardID(900), 1, "Ogre", 2, 5)},
		blockers:  []protocol.CardView{asToken(creature(cardID(1), 0, "Warrior", 1, 1))},
	}
	if got := b.decide(t, nil); got != "Block Ogre with Warrior" {
		t.Fatalf("no drain: chose %q; want the chump", got)
	}
	b.others = []protocol.CardView{deathDrainer(cardID(950), "Drainer", 2)}
	if got := b.decide(t, nil); got != "No blocks" {
		t.Fatalf("a drain of 2 a death: chose %q; want No blocks", got)
	}
	if got := b.decide(t, deathTriggersBlind); got != "Block Ogre with Warrior" {
		t.Fatalf("switch off: chose %q; want the old chump", got)
	}
}

// At 3 facing three Goblins, finishing dies. Blocking one kills it, and Syr
// Konrad's damage for its death is lethal too, but the block is still made.
func TestALethalCombatIsBlockedDespiteTheTriggers(t *testing.T) {
	goblin := func(id string) protocol.CardView { return asToken(creature(id, 1, "Goblin", 1, 1)) }
	b := blockTable{
		life:      3,
		attackers: []protocol.CardView{goblin(cardID(900)), goblin(cardID(901)), goblin(cardID(902))},
		blockers:  []protocol.CardView{creature(cardID(1), 0, "Y'shtola", 2, 4)},
		others:    []protocol.CardView{deathDrainer(cardID(950), "Syr Konrad", 1)},
	}
	if got := b.decide(t, nil); got != "Block Goblin with Y'shtola" {
		t.Fatalf("chose %q; want a Goblin blocked", got)
	}
}
