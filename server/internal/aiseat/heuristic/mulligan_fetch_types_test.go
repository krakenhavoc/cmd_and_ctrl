package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mulligan_fetch_types_test.go pins Config.KeepReadsFetchTypes (#9935,
// mulligan_fetch_types.go): an opening hand reads a fetch that names its
// land types as those types' colours, and one that names none as any.

// handFetch is a fetch land in hand: no mana ability, one sacrifice row
// that puts a land onto the battlefield, worded as label.
func handFetch(id, name, label string) protocol.CardView {
	c := land(id, 0)
	c.Name, c.TypeLine, c.ManaAbilities = name, "Land", nil
	c.AbilityRows = []protocol.AbilityRowView{{
		Label: label, SacrificeSelf: true,
		Purpose: &protocol.PurposeView{Lands: 1},
	}}
	return c
}

func pollutedDelta(id string) protocol.CardView {
	return handFetch(id, "Polluted Delta",
		"{T}, Pay 1 life, Sacrifice Polluted Delta: Search your library for an Island or Swamp card, put it onto the battlefield, then shuffle.")
}

func prismaticVista(id string) protocol.CardView {
	return handFetch(id, "Prismatic Vista",
		"{T}, Pay 1 life, Sacrifice Prismatic Vista: Search your library for a basic land card, put it onto the battlefield, then shuffle.")
}

// greenHand is Plains and a fetch beside five green spells: with
// Polluted Delta it casts nothing, whatever lands it draws next.
func greenHand(fetch protocol.CardView) []protocol.CardView {
	return []protocol.CardView{
		basic(cardID(1), "Plains", "{W}"),
		fetch,
		typed(cardID(3), "Birds of Paradise", "{G}", "Creature — Bird", 0, 1),
		spell(cardID(4), 0, "Nature's Lore", "{1}{G}"),
		typed(cardID(5), "Llanowar Elves", "{G}", "Creature — Elf Druid", 1, 1),
		spell(cardID(6), 0, "Rampant Growth", "{1}{G}"),
		spell(cardID(7), 0, "Cultivate", "{2}{G}"),
	}
}

func TestMulliganReadsPollutedDeltaAsBlueOrBlack(t *testing.T) {
	seat := newSeat(0, withHand(greenHand(pollutedDelta(cardID(2)))...))
	if got := decideMulligan(t, heuristic.New(), seat, 7); got != "Mulligan" {
		t.Fatalf("chose %q on Plains, Polluted Delta and five green spells: no green source", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.KeepReadsFetchTypes = false
	if got := decideMulligan(t, heuristic.NewWithConfig(cfg), seat, 7); got != "Keep hand" {
		t.Fatalf("with KeepReadsFetchTypes off chose %q; the fetch read as any colour, as before", got)
	}
}

func TestMulliganStillReadsAFetchNamingNoTypeAsAnyColour(t *testing.T) {
	seat := newSeat(0, withHand(greenHand(prismaticVista(cardID(2)))...))
	if got := decideMulligan(t, heuristic.New(), seat, 7); got != "Keep hand" {
		t.Fatalf("chose %q on Plains, Prismatic Vista and green spells: a basic land card can be a Forest", got)
	}
}

func TestMulliganReadsAFetchNamingGreenAsGreen(t *testing.T) {
	seat := newSeat(0, withHand(greenHand(handFetch(cardID(2), "Windswept Heath",
		"{T}, Pay 1 life, Sacrifice Windswept Heath: Search your library for a Forest or Plains card, put it onto the battlefield, then shuffle."))...))
	if got := decideMulligan(t, heuristic.New(), seat, 7); got != "Keep hand" {
		t.Fatalf("chose %q on Plains, Windswept Heath and green spells: the Heath finds a Forest", got)
	}
}

// Seed 305000 seat 3 (wubrg-dragons, The Ur-Dragon), out of mulligans:
// Plains, Polluted Delta, Birds of Paradise, Nature's Lore, Swiftfoot
// Boots, Teferi's Protection and Dragonlord Dromoka. With no green
// source, the bottom pick sheds a green spell the lands never cast.
func ur305000Hand() []protocol.CardView {
	return []protocol.CardView{
		basic(cardID(1), "Plains", "{W}"),
		pollutedDelta(cardID(2)),
		typed(cardID(3), "Birds of Paradise", "{G}", "Creature — Bird", 0, 1),
		spell(cardID(4), 0, "Nature's Lore", "{1}{G}"),
		typed(cardID(5), "Swiftfoot Boots", "{2}", "Artifact — Equipment", 0, 0),
		spell(cardID(6), 0, "Teferi's Protection", "{2}{W}"),
		typed(cardID(7), "Dragonlord Dromoka", "{4}{G}{W}", "Legendary Creature — Elder Dragon", 5, 7),
	}
}

func TestMulliganReadsTheSeed305000HandWithNoGreenSource(t *testing.T) {
	// The hand without its colourless and white plays: Birds, Nature's
	// Lore and Dromoka need green that Plains and Polluted Delta never make.
	hand := ur305000Hand()
	green := []protocol.CardView{hand[0], hand[1], hand[2], hand[3], hand[6]}
	seat := newSeat(0, withHand(green...))
	if got := decideMulligan(t, heuristic.New(), seat, 7); got != "Mulligan" {
		t.Fatalf("chose %q on Plains, Polluted Delta and three green cards", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.KeepReadsFetchTypes = false
	if got := decideMulligan(t, heuristic.NewWithConfig(cfg), seat, 7); got != "Keep hand" {
		t.Fatalf("with KeepReadsFetchTypes off chose %q; Birds read as castable, as in seed 305000", got)
	}
}
