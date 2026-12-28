package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// opening_bottom_test.go is Config.OpeningBottom: the London mulligan's
// bottom pick keeps the hand an opening wants, not the cards the
// discard's per-card price likes best.

func basic(id, name, produced string) protocol.CardView {
	c := land(id, 0)
	c.Name = name
	c.TypeLine = "Basic Land — " + name
	c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: produced}}
	return c
}

func typed(id, name, cost, typeLine string, power, tough int) protocol.CardView {
	c := creature(id, 0, name, power, tough)
	c.ManaCost = cost
	c.TypeLine = typeLine
	return c
}

// bottomInput is a London mulligan's bottom pick of n cards over hand,
// one move per answer (each single card when n is 1), offered in hand
// order, with the mulligans open. The seat has a commander in its
// command zone: these windows are Commander seeds.
func bottomInput(t *testing.T, hand []protocol.CardView) aiseat.Input {
	t.Helper()
	return bottomInputSeat(t, hand, true)
}

// bottomInputSeat is bottomInput with or without a commander: without
// one the seat is a 60-card Standard seat (#3615 bot267).
func bottomInputSeat(t *testing.T, hand []protocol.CardView, withCommander bool) aiseat.Input {
	t.Helper()
	const choiceID = "choice-london"
	pick := handChoice(choiceID, "London mulligan — put 1 card from your hand on the bottom of your library", 1, 1, hand...)
	pick.ChooseDestination = "library_bottom"
	seat := newSeat(0, withHand(hand...))
	if withCommander {
		cmd := typed(cardID(900), "Commander", "{2}{W}{U}", "Legendary Creature — Human", 3, 3)
		cmd.IsCommander = true
		seat.Command.Cards = []protocol.CardView{cmd}
	}
	v := newView([]protocol.PlayerView{seat, newSeat(1)}, withChoice(pick))
	v.MulligansOpen = true
	var moves []legal.Move
	for _, c := range hand {
		moves = append(moves, choiceMove(t, 0, choiceID, "bottom "+c.Name, map[string]any{"card_ids": []string{c.InstanceID}}))
	}
	return input(0, v, moves...)
}

func bottomWith(t *testing.T, on bool, hand []protocol.CardView) string {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	cfg.OpeningBottom = on
	in := bottomInput(t, hand)
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

// Seed 123007 (selesnya-tokens, two mulligans taken): Forest, Forest,
// Brushland, Thought Vessel, Caretaker's Talent, Archdruid's Charm and
// Myr Battlesphere. The bot bottomed Thought Vessel, its one piece of
// ramp, and kept the seven-drop.
func TestOpeningBottomKeepsTheRockOverASevenDrop(t *testing.T) {
	brush := land(cardID(3), 0)
	brush.Name, brush.TypeLine = "Brushland", "Land"
	brush.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{C}"}, {Index: 1, TapCost: true, Produced: "{G|W}"}}
	hand := []protocol.CardView{
		basic(cardID(1), "Forest", "{G}"),
		rock(cardID(2), 0, "Thought Vessel", "{2}", protocol.ManaAbilityView{TapCost: true, Produced: "{C}"}),
		brush,
		typed(cardID(4), "Caretaker's Talent", "{2}{W}", "Enchantment — Class", 0, 0),
		spell(cardID(5), 0, "Archdruid's Charm", "{G}{G}{G}"),
		basic(cardID(6), "Forest", "{G}"),
		typed(cardID(7), "Myr Battlesphere", "{7}", "Artifact Creature — Myr Construct", 4, 7),
	}
	if got := bottomWith(t, true, hand); got != "bottom Myr Battlesphere" {
		t.Errorf("on: chose %q, want the seven-drop on the bottom", got)
	}
}

// Seed 123173 (jund-landfall): four lands, Nissa, Three Visits and
// Abrade. Three Visits is a land search the hand casts on turn 2; the
// bot bottomed it.
func TestOpeningBottomKeepsTheLandSearch(t *testing.T) {
	visits := sorcery(cardID(6), 0, "Three Visits", "{1}{G}", &protocol.PurposeView{Lands: 1})
	hand := []protocol.CardView{
		basic(cardID(1), "Mountain", "{R}"),
		typed(cardID(2), "Nissa, Resurgent Animist", "{2}{G}", "Legendary Creature — Elf Scout", 3, 3),
		basic(cardID(3), "Forest", "{G}"),
		basic(cardID(4), "Swamp", "{B}"),
		basic(cardID(5), "Forest", "{G}"),
		visits,
		spell(cardID(7), 0, "Abrade", "{1}{R}"),
	}
	got := bottomWith(t, true, hand)
	if got == "bottom Three Visits" || got == "bottom Nissa, Resurgent Animist" {
		t.Errorf("chose %q, want the ramp and the three-drop kept", got)
	}
}

// Five lands and two spells, one to the bottom: a six-card hand wants
// three or four lands, so a land goes, and the land that goes is one
// whose colour another land already makes.
func TestOpeningBottomShedsASurplusLand(t *testing.T) {
	hand := []protocol.CardView{
		typed(cardID(1), "Bear", "{1}{G}", "Creature — Bear", 2, 2),
		basic(cardID(2), "Swamp", "{B}"),
		basic(cardID(3), "Forest", "{G}"),
		basic(cardID(4), "Forest", "{G}"),
		typed(cardID(5), "Vampire", "{2}{B}", "Creature — Vampire", 3, 2),
		basic(cardID(6), "Forest", "{G}"),
		basic(cardID(7), "Forest", "{G}"),
	}
	if got := bottomWith(t, true, hand); got != "bottom Forest" {
		t.Errorf("chose %q, want a Forest (the Swamp is the only black source)", got)
	}
}

// Two cards to the bottom of a seven: the pick is a pair, and the pair
// kept is the one an opening wants.
func TestOpeningBottomPicksAPair(t *testing.T) {
	const choiceID = "choice-london"
	hand := []protocol.CardView{
		basic(cardID(1), "Plains", "{W}"),
		basic(cardID(2), "Plains", "{W}"),
		basic(cardID(3), "Plains", "{W}"),
		arcaneSignetCard(cardID(4)),
		typed(cardID(5), "Dragon", "{6}{W}{W}", "Creature — Dragon", 6, 6),
		typed(cardID(6), "Knight", "{1}{W}", "Creature — Knight", 2, 2),
		typed(cardID(7), "Angel", "{7}{W}", "Creature — Angel", 5, 5),
	}
	pick := handChoice(choiceID, "London mulligan — put 2 cards from your hand on the bottom of your library", 2, 2, hand...)
	pick.ChooseDestination = "library_bottom"
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)}, withChoice(pick))
	v.MulligansOpen = true
	var moves []legal.Move
	for i := range hand {
		for j := i + 1; j < len(hand); j++ {
			moves = append(moves, choiceMove(t, 0, choiceID, fmt.Sprintf("bottom %s + %s", hand[i].Name, hand[j].Name),
				map[string]any{"card_ids": []string{hand[i].InstanceID, hand[j].InstanceID}}))
		}
	}
	in := input(0, v, moves...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "bottom Dragon + Angel" {
		t.Errorf("chose %q, want the two big creatures on the bottom", got)
	}
}

// Outside the mulligan a bottom pick over the hand keeps its old price.
func TestOpeningBottomOnlyWhileMulligansAreOpen(t *testing.T) {
	brush := basic(cardID(3), "Forest", "{G}")
	hand := []protocol.CardView{
		basic(cardID(1), "Forest", "{G}"),
		rock(cardID(2), 0, "Thought Vessel", "{2}", protocol.ManaAbilityView{TapCost: true, Produced: "{C}"}),
		brush,
		typed(cardID(7), "Myr Battlesphere", "{7}", "Artifact Creature — Myr Construct", 4, 7),
	}
	in := bottomInput(t, hand)
	in.View.MulligansOpen = false
	on := chose(t, in, decide(t, heuristic.New(), in))
	cfg := heuristic.DefaultConfig()
	cfg.OpeningBottom = false
	off := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
	if on != off {
		t.Errorf("mulligans closed: on chose %q, off %q; want the same pick", on, off)
	}
}

func arcaneSignetCard(id string) protocol.CardView {
	return rock(id, 0, "Arcane Signet", "{2}", protocol.ManaAbilityView{TapCost: true, Produced: "{W|U|B|R|G}"})
}

// #8590 (Config.OpeningBottomPlays): seed 10000101, three mulligans in,
// two of seven go to the bottom. The bot kept three lands with two
// four-drops and bottomed both three-drops; with the switch on a
// three-drop stays.
func TestOpeningBottomKeepsAPlayForItsLands(t *testing.T) {
	const choiceID = "choice-london"
	hand := []protocol.CardView{
		basic(cardID(1), "Forest", "{G}"),
		typed(cardID(2), "Topography Tracker", "{2}{G}", "Creature — Merfolk Scout", 2, 2),
		basic(cardID(3), "Forest", "{G}"),
		typed(cardID(4), "Ripjaw Raptor", "{2}{G}{G}", "Creature — Dinosaur", 4, 5),
		typed(cardID(5), "Hulking Raptor", "{2}{G}{G}", "Creature — Dinosaur", 5, 3),
		basic(cardID(6), "Plains", "{W}"),
		typed(cardID(7), "Ranging Raptors", "{2}{G}", "Creature — Dinosaur", 2, 3),
	}
	pick := handChoice(choiceID, "London mulligan — put 2 cards from your hand on the bottom of your library", 2, 2, hand...)
	pick.ChooseDestination = "library_bottom"
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)}, withChoice(pick))
	v.MulligansOpen = true
	var moves []legal.Move
	for i := range hand {
		for j := i + 1; j < len(hand); j++ {
			moves = append(moves, choiceMove(t, 0, choiceID, fmt.Sprintf("bottom %s + %s", hand[i].Name, hand[j].Name),
				map[string]any{"card_ids": []string{hand[i].InstanceID, hand[j].InstanceID}}))
		}
	}
	in := input(0, v, moves...)
	pick2 := func(on bool) string {
		cfg := heuristic.DefaultConfig()
		cfg.OpeningBottomPlays = on
		return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
	}
	if got := pick2(true); got == "bottom Topography Tracker + Ranging Raptors" || got == "bottom Ripjaw Raptor + Hulking Raptor" ||
		got == "bottom Forest + Forest" || got == "bottom Forest + Plains" {
		t.Errorf("on: chose %q, want three lands, a three-drop and a four-drop kept", got)
	}
	if got := pick2(false); got != "bottom Topography Tracker + Ranging Raptors" {
		t.Errorf("off: chose %q, want the old pick, both three-drops", got)
	}
}
