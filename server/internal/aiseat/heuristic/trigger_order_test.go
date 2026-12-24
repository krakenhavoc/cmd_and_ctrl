package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_order_test.go pins Config.OrderTriggers (trigger_order.go): the
// bot's own simultaneous triggers resolve producers first. An answer
// lists the triggers in resolution order, first resolves first.

type pendingTrig struct {
	label, text string
	source      protocol.CardView
	purpose     *protocol.PurposeView
}

// triggerOrderInput is a trigger_order prompt over trigs, declared in
// that order, with every ordering of them offered, the declared one
// first. A move's label is its resolution order by trigger index, "0,1".
func triggerOrderInput(t *testing.T, life int, trigs ...pendingTrig) aiseat.Input {
	t.Helper()
	const choiceID = "choice-order"
	var bf []protocol.CardView
	var items []protocol.StackItemView
	var opts []protocol.ReplacementOptionView
	for i, tr := range trigs {
		id := cardID(900 + i)
		src := tr.source
		src.AbilityRows = append(src.AbilityRows, protocol.AbilityRowView{Kind: "triggered", Label: tr.label, Purpose: tr.purpose})
		bf = append(bf, src)
		items = append(items, protocol.StackItemView{ID: id, Kind: "triggered_ability", Controller: seatID(0).String(),
			SourceCardID: src.InstanceID, Label: tr.label, AbilityText: tr.text})
		opts = append(opts, protocol.ReplacementOptionView{ID: id, Label: tr.label, SourceCardID: src.InstanceID})
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1), newSeat(2), newSeat(3)},
		withTurn(9, 0, "precombat_main"), withBattlefield(bf...),
		withChoice(protocol.PendingChoiceView{ID: choiceID, Kind: "trigger_order", Chooser: seatID(0).String(),
			Reason: "Order your triggers", TriggerOptions: opts}))
	v.PendingTriggers = items
	var orders [][]int
	switch len(trigs) {
	case 2:
		orders = [][]int{{0, 1}, {1, 0}}
	case 3:
		orders = [][]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}}
	}
	var moves []legal.Move
	for _, o := range orders {
		ids := make([]string, len(o))
		label := ""
		for k, i := range o {
			ids[k] = cardID(900 + i)
			if k > 0 {
				label += ","
			}
			label += string(rune('0' + i))
		}
		moves = append(moves, choiceMove(t, 0, choiceID, label, map[string]any{"order": ids}))
	}
	return input(0, v, moves...)
}

func permanent(id, name, typeLine string) protocol.CardView {
	return protocol.CardView{InstanceID: id, Name: name, Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: typeLine, KnownByYou: true}
}

func tatyovaDraw() pendingTrig {
	return pendingTrig{label: "Tatyova — gain 1 life and draw a card (landfall)",
		text:   "Landfall — Whenever a land you control enters, you gain 1 life and draw a card.",
		source: creature(cardID(51), 0, "Tatyova, Benthic Druid", 3, 3)}
}

func templeScry() pendingTrig {
	return pendingTrig{label: "Temple of Mystery — scry 1", text: "When this land enters, scry 1.",
		source: permanent(cardID(52), "Temple of Mystery", "Land")}
}

func orderChosen(t *testing.T, cfg func(*heuristic.Config), in aiseat.Input) string {
	t.Helper()
	p := heuristic.New()
	if cfg != nil {
		c := heuristic.DefaultConfig()
		cfg(&c)
		p = heuristic.NewWithConfig(c)
	}
	return chose(t, in, decide(t, p, in))
}

func TestTriggerOrderScriesBeforeItDraws(t *testing.T) {
	in := triggerOrderInput(t, 40, tatyovaDraw(), templeScry())
	if got := orderChosen(t, nil, in); got != "1,0" {
		t.Errorf("resolved %s, want the scry (1) before the draw (0)", got)
	}
	if got := orderChosen(t, func(c *heuristic.Config) { c.OrderTriggers = false }, in); got != "0,1" {
		t.Errorf("OrderTriggers off resolved %s, want the declared order", got)
	}
}

func TestTriggerOrderGainsLifeBeforeTheDamageThatWouldKill(t *testing.T) {
	brass := pendingTrig{label: "City of Brass — 1 damage to you",
		text:   "Whenever this land becomes tapped, it deals 1 damage to you.",
		source: permanent(cardID(53), "City of Brass", "Land")}
	yshtola := pendingTrig{label: "Y'shtola, Night's Blessed — 2 damage to each opponent, you gain 2 life",
		text:   "",
		source: creature(cardID(54), 0, "Y'shtola, Night's Blessed", 2, 4)}
	in := triggerOrderInput(t, 1, brass, yshtola)
	if got := orderChosen(t, nil, in); got != "1,0" {
		t.Errorf("at 1 life resolved %s, want the 2 life (1) before the 1 damage (0)", got)
	}
}

func TestTriggerOrderMakesTokensBeforeTheTeamPump(t *testing.T) {
	pump := pendingTrig{label: "Rally — creatures you control get +1/+1 until end of turn",
		text:    "Whenever another creature you control enters, creatures you control get +1/+1 until end of turn.",
		source:  creature(cardID(55), 0, "Rally Captain", 2, 2),
		purpose: &protocol.PurposeView{TeamPump: &protocol.PumpView{Power: 1, Toughness: 1}}}
	goblins := pendingTrig{label: "Beetleback Chief — create two 1/1 red Goblins",
		text:    "When this creature enters, create two 1/1 red Goblin creature tokens.",
		source:  creature(cardID(56), 0, "Beetleback Chief", 2, 2),
		purpose: &protocol.PurposeView{Tokens: 2, CreatureTokens: 2}}
	in := triggerOrderInput(t, 40, pump, goblins)
	if got := orderChosen(t, nil, in); got != "1,0" {
		t.Errorf("resolved %s, want the Goblins (1) before the pump (0)", got)
	}
}

func TestTriggerOrderDrawsBeforeItDiscards(t *testing.T) {
	discard := pendingTrig{label: "Madcap — you may discard a card",
		text:   "At the beginning of your upkeep, you may discard a card.",
		source: permanent(cardID(57), "Bazaar Trader", "Enchantment")}
	draw := pendingTrig{label: "Phyrexian Arena — draw a card, lose 1 life",
		text:   "At the beginning of your upkeep, you draw a card and you lose 1 life.",
		source: permanent(cardID(58), "Phyrexian Arena", "Enchantment")}
	in := triggerOrderInput(t, 40, discard, draw)
	if got := orderChosen(t, nil, in); got != "1,0" {
		t.Errorf("resolved %s, want the draw (1) before the discard (0)", got)
	}
}

func TestTriggerOrderPutsCountersBeforeWhatReadsPower(t *testing.T) {
	fling := pendingTrig{label: "Bite — damage equal to its power to target creature",
		text:   "When this creature enters, it deals damage equal to its power to target creature an opponent controls.",
		source: creature(cardID(59), 0, "Biter", 3, 3)}
	counter := pendingTrig{label: "Champion — put a +1/+1 counter on it",
		text:   "Whenever another creature you control enters, put a +1/+1 counter on target creature.",
		source: creature(cardID(60), 0, "Champion", 2, 2)}
	in := triggerOrderInput(t, 40, fling, counter)
	if got := orderChosen(t, nil, in); got != "1,0" {
		t.Errorf("resolved %s, want the counter (1) before the power read (0)", got)
	}
}

func TestTriggerOrderKeepsTheDeclaredOrderWhenNothingReadsAnother(t *testing.T) {
	purphoros := pendingTrig{label: "Purphoros, God of the Forge — 2 damage to each opponent",
		text:   "Whenever another creature you control enters, Purphoros deals 2 damage to each opponent.",
		source: creature(cardID(61), 0, "Purphoros, God of the Forge", 6, 5)}
	agate := pendingTrig{label: "Agate Instigator — 1 damage to each opponent",
		text:   "Whenever another creature you control enters, this creature deals 1 damage to each opponent.",
		source: creature(cardID(62), 0, "Agate Instigator", 1, 3)}
	in := triggerOrderInput(t, 40, purphoros, agate)
	if got := orderChosen(t, nil, in); got != "0,1" {
		t.Errorf("resolved %s, want the declared order", got)
	}
}

func TestTriggerOrderOfThreeTakesEachPair(t *testing.T) {
	// Declared: draw, discard, scry. Best: scry, draw, discard.
	draw := pendingTrig{label: "Arena — draw a card", text: "At the beginning of your upkeep, you draw a card.",
		source: permanent(cardID(63), "Arena", "Enchantment")}
	discard := pendingTrig{label: "Pit — you may discard a card", text: "At the beginning of your upkeep, you may discard a card.",
		source: permanent(cardID(64), "Pit", "Enchantment")}
	scry := templeScry()
	in := triggerOrderInput(t, 40, draw, discard, scry)
	if got := orderChosen(t, nil, in); got != "2,0,1" {
		t.Errorf("resolved %s, want scry (2), draw (0), discard (1)", got)
	}
}

// #6862: the bot's own order follows the pre-sort's copy rule: Ulalek's
// copy-all trigger resolves before Vile Redeemer's, so it copies it.
func TestTriggerOrderResolvesUlaleksCopyFirst(t *testing.T) {
	redeemer := pendingTrig{label: "Vile Redeemer — you may pay {C}; if you do, create an Eldrazi Scion for each nontoken creature that died under your control this turn",
		text:   "When you cast this spell, you may pay {C}. If you do, create a 1/1 colorless Eldrazi Scion creature token for each nontoken creature that died under your control this turn.",
		source: creature(cardID(61), 0, "Vile Redeemer", 3, 3)}
	ulalek := pendingTrig{label: "Ulalek, Fused Atrocity — you may pay {C}{C}; if you do, copy all spells you control, then copy all other activated and triggered abilities you control",
		text:   "Whenever you cast an Eldrazi spell, you may pay {C}{C}. If you do, copy all spells you control, then copy all other activated and triggered abilities you control.",
		source: creature(cardID(62), 0, "Ulalek, Fused Atrocity", 2, 5)}
	in := triggerOrderInput(t, 40, redeemer, ulalek)
	if got := orderChosen(t, nil, in); got != "1,0" {
		t.Errorf("resolved %s, want Ulalek (1) before Vile Redeemer (0)", got)
	}
}

// #7661: Flubs, the Fool draws only while the bot's hand is empty.
func TestTriggerOrderReadsTheHandForFlubs(t *testing.T) {
	flubs := pendingTrig{label: "Flubs, the Fool — draw a card if you have no cards in hand, otherwise discard a card",
		text:   "Whenever you play a land or cast a spell, draw a card if you have no cards in hand. Otherwise, discard a card.",
		source: creature(cardID(57), 0, "Flubs, the Fool", 0, 5)}
	for held, want := range []string{"1,0", "0,1"} {
		in := triggerOrderInput(t, 40, tatyovaDraw(), flubs)
		in.View.Seats[0].Hand.Count = held
		if got := orderChosen(t, nil, in); got != want {
			t.Errorf("%d cards in hand: resolved %s, want %s", held, got, want)
		}
	}
}
