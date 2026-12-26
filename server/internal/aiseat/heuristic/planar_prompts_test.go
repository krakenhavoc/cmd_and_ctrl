package heuristic_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// planar_prompts_test.go is #8336: the planar prompts bot139's Planechase
// games answered with the enumerator's first option.

// blackMarketLabels are High and Dry Black Market's options in the
// catalog's order (cardsh.highAndDryChoices): the most ♦ first, then the
// most Shapeshifters, then the most cards.
func blackMarketLabels() []string {
	var out []string
	for spend := 5; spend >= 0; spend-- {
		for s := spend / 3; s >= 0; s-- {
			for d := (spend - 3*s) / 2; d >= 0; d-- {
				tr := spend - 3*s - 2*d
				var parts []string
				add := func(n int, one, many string) {
					if n == 1 {
						parts = append(parts, "1 "+one)
					} else if n > 1 {
						parts = append(parts, fmt.Sprintf("%d %s", n, many))
					}
				}
				add(tr, "Treasure", "Treasures")
				add(d, "card drawn", "cards drawn")
				add(s, "Shapeshifter", "Shapeshifters")
				if len(parts) == 0 {
					parts = []string{"Nothing"}
				}
				out = append(out, strings.Join(parts, ", "))
			}
		}
	}
	return out
}

// optionPickInput is an option pick of the bot's, with one move per label.
func optionPickInput(t *testing.T, question string, labels []string, opts ...viewOpt) aiseat.Input {
	ch := protocol.PendingChoiceView{ID: cardID(90), Chooser: seatID(0).String(), Kind: "option_pick", Source: cardID(80), Reason: question}
	var moves []legal.Move
	for i, l := range labels {
		ch.PickOptions = append(ch.PickOptions, protocol.PickOptionView{Label: l})
		moves = append(moves, choiceMove(t, 0, ch.ID, l, map[string]any{"option_index": i}))
	}
	return optionInput(ch, moves, opts...)
}

func optionInput(ch protocol.PendingChoiceView, moves []legal.Move, opts ...viewOpt) aiseat.Input {
	seats := []protocol.PlayerView{newSeat(0), newSeat(1)}
	v := newView(seats, append([]viewOpt{withTurn(8, 0, "precombat_main"), withChoice(ch)}, opts...)...)
	return input(0, v, moves...)
}

// withMyHand puts cards in seat 0's hand.
func withMyHand(cards ...protocol.CardView) viewOpt {
	return func(v *protocol.GameView) { withHand(cards...)(&v.Seats[0]) }
}

func TestBlackMarketTakesTreasuresTheHandNeeds(t *testing.T) {
	labels := blackMarketLabels()
	if labels[0] != "1 card drawn, 1 Shapeshifter" || len(labels) != 16 {
		t.Fatalf("labels = %q, want the catalog's 16 starting with the card and Shapeshifter", labels)
	}
	// Two lands and a seven-drop in hand: five short of it.
	big := creature(cardID(30), 0, "Seven Drop", 7, 7)
	big.ManaCost = "{6}{R}"
	in := optionPickInput(t, "High and Dry Black Market — choose up to five ♦ worth of modes", labels,
		withBattlefield(land(cardID(1), 0), land(cardID(2), 0)), withMyHand(big))
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "5 Treasures" {
		t.Errorf("chose %q (%s), want the five Treasures the seven-drop needs", got, d.Reason)
	}
	off := withConfig(func(c *heuristic.Config) { c.PriceBlackMarketModes = false })
	if got := chose(t, in, decide(t, off, in)); got != labels[0] {
		t.Errorf("with the switch off it chose %q, want the first option", got)
	}
}

func TestBlackMarketTakesNoSpareTreasures(t *testing.T) {
	// Nothing in hand to spend mana on: a Treasure is worth little.
	in := optionPickInput(t, "High and Dry Black Market — choose up to five ♦ worth of modes", blackMarketLabels(),
		withBattlefield(land(cardID(1), 0), land(cardID(2), 0)))
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); strings.Contains(got, "Treasures") {
		t.Errorf("chose %q (%s) with nothing to spend the mana on", got, d.Reason)
	}
}

func TestTwoStreamsTakesTheWaterfallForABoard(t *testing.T) {
	labels := []string{"Green anchor", "Red waterfall"}
	q := "Two Streams Facility — choose green anchor or red waterfall"
	board := withBattlefield(creature(cardID(1), 0, "A", 2, 2), creature(cardID(2), 0, "B", 3, 3), creature(cardID(3), 0, "C", 1, 1))
	in := optionPickInput(t, q, labels, board)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Red waterfall" {
		t.Errorf("chose %q (%s), want +2/+0 and haste for three creatures and no lands in hand", got, d.Reason)
	}
	off := withConfig(func(c *heuristic.Config) { c.PriceTwoStreamsChoice = false })
	if got := chose(t, in, decide(t, off, in)); got != "Green anchor" {
		t.Errorf("with the switch off it chose %q, want the first option", got)
	}
	// No creatures and three lands in hand: the extra land drop.
	lands := optionPickInput(t, q, labels, withMyHand(land(cardID(11), 0), land(cardID(12), 0), land(cardID(13), 0)))
	if got := chose(t, lands, decide(t, heuristic.New(), lands)); got != "Green anchor" {
		t.Errorf("chose %q with lands in hand and no creatures, want green anchor", got)
	}
}

func TestCircusReturnsAFlyerForItsPowerInCards(t *testing.T) {
	flyer := creature(cardID(1), 0, "Big Flyer", 4, 4, keywords("flying"))
	ch := protocol.PendingChoiceView{ID: cardID(90), Chooser: seatID(0).String(), Kind: "choose_cards", Source: cardID(80),
		Reason:    "Circus of the Sun — return any of those creatures to your hand and draw cards equal to each one's power",
		Options:   []protocol.CardView{flyer},
		ChooseMin: 0, ChooseMax: 1}
	moves := []legal.Move{
		choiceMove(t, 0, ch.ID, "return nothing", map[string]any{"card_ids": []string{}}),
		choiceMove(t, 0, ch.ID, "return Big Flyer", map[string]any{"card_ids": []string{flyer.InstanceID}}),
	}
	in := optionInput(ch, moves, withBattlefield(flyer, land(cardID(2), 0), land(cardID(3), 0), land(cardID(4), 0)))
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "return Big Flyer" {
		t.Errorf("chose %q (%s), want the 4/4 back for four cards", got, d.Reason)
	}
	off := withConfig(func(c *heuristic.Config) { c.PriceCircusReturns = false })
	if got := chose(t, in, decide(t, off, in)); got != "return nothing" {
		t.Errorf("with the switch off it chose %q, want the first answer", got)
	}
}

func TestKetriaCounterIsNotOneTheCreatureHas(t *testing.T) {
	// Ketria's options, as effects.PutChosenCounterOn now marks them.
	bear := creature(cardID(1), 0, "Watchful Bear", 3, 3, keywords("vigilance"))
	ch := protocol.PendingChoiceView{ID: cardID(90), Chooser: seatID(0).String(), Kind: "option_pick", Source: cardID(80),
		Reason: "Ketria — put your choice of a vigilance, menace, or trample counter on the creature"}
	var moves []legal.Move
	for i, kw := range []string{"vigilance", "menace", "trample"} {
		l := "A " + kw + " counter"
		ch.PickOptions = append(ch.PickOptions, protocol.PickOptionView{Label: l, Grants: kw, GrantsTo: []string{bear.InstanceID}, GrantsStays: true})
		moves = append(moves, choiceMove(t, 0, ch.ID, l, map[string]any{"option_index": i}))
	}
	in := optionInput(ch, moves, withTurn(8, 0, "upkeep"), withBattlefield(bear))
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got == "A vigilance counter" {
		t.Errorf("chose %q (%s) for a creature with vigilance", got, d.Reason)
	}
	off := withConfig(func(c *heuristic.Config) { c.PriceKeywordCounters = false })
	if got := chose(t, in, decide(t, off, in)); got != "A vigilance counter" {
		t.Errorf("with the switch off it chose %q, want the first option", got)
	}
}
