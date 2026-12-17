package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_saves_test.go is #6717's Config.PriceCounterSaves: a counter
// priced by what it saves.

func flatCounters() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceCounterSaves = false
	return heuristic.NewWithConfig(c)
}

// opponentRemoval is an instant of seat 1's that declares it removes.
func opponentRemoval(id, name string) protocol.CardView {
	c := spell(id, 1, name, "{W}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	return c
}

// judged-2ed30552-1404-s1: two removal spells at the bot's commander.
// Countering the one on top saves nothing, since the other still takes
// it; with one removal spell the counter saves the commander.
func TestCounterKeptOffRedundantRemoval(t *testing.T) {
	cmdr := creature(cardID(10), 0, "Tatyova", 3, 3, commander())
	cmdr.ManaCost = "{2}{G}{U}"
	at := []protocol.TargetRefView{{Kind: "card", ID: cmdr.InstanceID}}
	swords := opponentRemoval(cardID(30), "Swords to Plowshares")
	path := opponentRemoval(cardID(31), "Path to Exile")

	in := threatTable(t, swords, at, cmdr)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Counter it" {
		t.Fatalf("against one removal spell at its commander the heuristic chose %q, want the counter", got)
	}

	in = threatTable(t, swords, at, cmdr)
	in.View.Stack.Cards = append([]protocol.CardView{path}, in.View.Stack.Cards...)
	in.View.Stack.Count = len(in.View.Stack.Cards)
	in.View.StackItems = append([]protocol.StackItemView{{
		ID: "item-path", Kind: "spell", Controller: path.Controller, SourceCardID: path.InstanceID, Targets: at,
	}}, in.View.StackItems...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("with a second removal spell at its commander the heuristic chose %q, want to keep the counter", got)
	}
	if got := chose(t, in, decide(t, flatCounters(), in)); got == "Pass priority" {
		t.Errorf("with PriceCounterSaves off the heuristic passed; the test no longer shows the difference")
	}
}

// rockTable is seat 1 casting a mana rock with `lands` lands of its own,
// every opponent's hand empty, the bot holding Counterspell.
func rockTable(t *testing.T, lands int) aiseat.Input {
	t.Helper()
	rock := spell(cardID(30), 1, "Worn Powerstone", "{3}")
	rock.TypeLine = "Artifact"
	rock.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{C}{C}"}}
	counter := spell(cardID(1), 0, "Counterspell", "{U}{U}")
	item := protocol.StackItemView{ID: "item-rock", Kind: "spell", Controller: rock.Controller, SourceCardID: rock.InstanceID}
	board := append(manaLands(2, 0, 100), manaLands(lands, 1, 200)...)
	for i := 2; i < len(board); i++ {
		board[i].Tapped = true
	}
	// Seat 1 leads the table, as Sai's Thopters did.
	board = append(board,
		creature(cardID(40), 1, "Thopter", 3, 3, keywords("flying")),
		creature(cardID(41), 1, "Thopter", 3, 3, keywords("flying")),
		creature(cardID(42), 1, "Thopter", 3, 3, keywords("flying")))
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(counter)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(board...),
		withStack(rock), withStackItems(item),
		withTurn(5, 1, "postcombat_main"),
	)
	return input(0, v, passMove(0), castMove(t, 0, counter.InstanceID, "Counter it", cardTarget(rock.InstanceID)))
}

// judged-0a986a21-1426-s2 (Thought Vessel): a mana rock for the table's leader with
// eight lands and an empty hand is not worth the bot's last counter; the table still
// draws.
func TestCounterKeptOffALateRockAtAnEmptyTable(t *testing.T) {
	in := rockTable(t, 8)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to keep Counterspell off a late rock", got)
	}
	if got := chose(t, in, decide(t, flatCounters(), in)); got == "Pass priority" {
		t.Errorf("with PriceCounterSaves off the heuristic passed; the test no longer shows the difference")
	}
}

// pierceTable is seat 1 casting a 5-mana enchantment with `open`
// untapped lands left, the bot holding Spell Pierce (pay {2}) and every
// opponent holding cards.
func pierceTable(t *testing.T, open int) aiseat.Input {
	t.Helper()
	season := spell(cardID(30), 1, "Doubling Season", "{4}{G}")
	season.TypeLine = "Enchantment"
	pierce := spell(cardID(1), 0, "Spell Pierce", "{U}")
	pierce.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, CounterUnlessPays: 2}
	item := protocol.StackItemView{ID: "item-season", Kind: "spell", Controller: season.Controller, SourceCardID: season.InstanceID}
	theirs := manaLands(6, 1, 200)
	for i := open; i < len(theirs); i++ {
		theirs[i].Tapped = true
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(pierce)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(append(manaLands(1, 0, 100), theirs...)...),
		withStack(season), withStackItems(item),
		withTurn(5, 1, "precombat_main"),
	)
	return input(0, v, passMove(0), castMove(t, 0, pierce.InstanceID, "Pierce it", cardTarget(season.InstanceID)))
}

// judged-b2729770-692-s0: Spell Pierce at a Doubling Season whose
// caster has one mana left is a hard counter now, and later spells come
// with the {2}. With two lands open the caster pays, and it is kept.
func TestPayUnlessCounterSpentWhileTheCasterCannotPay(t *testing.T) {
	in := pierceTable(t, 1)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pierce it" {
		t.Errorf("with the caster on one open mana the heuristic chose %q, want Spell Pierce", got)
	}
	if got := chose(t, in, decide(t, flatCounters(), in)); got != "Pass priority" {
		t.Errorf("with PriceCounterSaves off the heuristic chose %q; the test no longer shows the difference", got)
	}
	in = pierceTable(t, 2)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("with the caster on two open mana the heuristic chose %q, want to keep Spell Pierce", got)
	}
}
