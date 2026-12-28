package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// miracle_top_test.go pins #9590's Config.TopReadsMiracle (miracle_top.go):
// a card on top of the bot's library is priced at its miracle cost when
// that is cheaper, the printed one off its decklist or one its own
// permanent grants.

// aminatouDeck is a decklist with Aminatou, Veil Piercer and Archetype of
// Imagination, which her grant makes {U}{U} (aiseat.DeckCard.MiracleBy).
var aminatouDeck = []aiseat.DeckCard{
	{Name: "Aminatou, Veil Piercer", ManaValue: 4, Count: 1},
	{Name: "Archetype of Imagination", ManaValue: 6, Count: 1, MiracleBy: map[string]string{"Aminatou, Veil Piercer": "{U}{U}"}},
	{Name: "Island", Land: true, Count: 30},
}

// aminatouPolicy is a policy under cfg told aminatouDeck.
func aminatouPolicy(cfg heuristic.Config) *heuristic.Policy {
	p := heuristic.NewWithConfig(cfg)
	p.SetOwnDeck(seatID(0), aminatouDeck)
	return p
}

// aminatouOf is Aminatou, Veil Piercer on the battlefield under seat.
func aminatouOf(seat int) protocol.CardView {
	c := creature(cardID(90), seat, "Aminatou, Veil Piercer", 2, 4)
	c.TypeLine = "Legendary Creature — Human Wizard"
	c.ManaCost = "{1}{W}{U}{B}"
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Surveil 2"}}
	return c
}

// miracleLook is a look at the bot's top two cards, an Island over top,
// with three Islands out and an empty hand: the land is wanted, and top
// costs more than the bot can pay.
func miracleLook(t *testing.T, top protocol.CardView, extra ...protocol.CardView) aiseat.Input {
	t.Helper()
	island := land(cardID(1), 0, func(c *protocol.CardView) {
		c.Name, c.TypeLine = "Island", "Basic Land — Island"
	})
	cards := []protocol.CardView{island, top}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(append(ownIslands(100, 3), extra...)...),
		withTurn(6, 0, "upkeep"),
		withChoice(protocol.PendingChoiceView{
			ID: "ponder", Kind: "look_at_top", Chooser: seatID(0).String(),
			Reason: "look at the top two cards of your library, then put them back in any order", Options: cards,
		}))
	return input(0, v, lookAtTopMoves(t, cards...)...)
}

func archetype() protocol.CardView {
	return protocol.CardView{InstanceID: cardID(2), Name: "Archetype of Imagination", TypeLine: "Enchantment Creature — Human Wizard",
		ManaCost: "{4}{U}{U}", Power: 3, Toughness: 2, Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true}
}

func withoutMiracle() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.TopReadsMiracle = false
	return c
}

// look16, dsc game 5e24d1b2, turn 6: with Aminatou out and three lands,
// Archetype of Imagination drawn first is cast for {U}{U}. The bot kept the
// Glacial Fortress on top of it.
func TestTopReadsAminatousGrantedMiracle(t *testing.T) {
	in := miracleLook(t, archetype(), aminatouOf(0))
	if got := chose(t, in, decide(t, aminatouPolicy(heuristic.DefaultConfig()), in)); got != "put Archetype of Imagination on top" {
		t.Errorf("chose %q, want Archetype first: Aminatou makes it {U}{U}", got)
	}
	if got := chose(t, in, decide(t, aminatouPolicy(withoutMiracle()), in)); got != "leave the order alone" {
		t.Errorf("switch off chose %q, want the land first, as before", got)
	}
}

// Without Aminatou on the battlefield, or with her under an opponent's
// control, Archetype is a six-drop and the land the bot needs stays on top.
// An opponent's grant reaches only that opponent's hand.
func TestTopReadsNoMiracleThatIsNotTheBots(t *testing.T) {
	for name, extra := range map[string][]protocol.CardView{
		"no Aminatou":            nil,
		"an opponent's Aminatou": {aminatouOf(1)},
	} {
		in := miracleLook(t, archetype(), extra...)
		if got := chose(t, in, decide(t, aminatouPolicy(heuristic.DefaultConfig()), in)); got != "leave the order alone" {
			t.Errorf("%s: chose %q, want the land first", name, got)
		}
	}
}

// A printed miracle is read off the bot's own decklist: Metamorphosis
// Fanatic is {4}{B}{B}, and {1}{B} as the first card drawn.
func TestTopReadsAPrintedMiracleOffTheDecklist(t *testing.T) {
	fanatic := creature(cardID(2), 0, "Metamorphosis Fanatic", 4, 4)
	fanatic.TypeLine, fanatic.ManaCost = "Creature — Human Cleric", "{4}{B}{B}"
	deck := []aiseat.DeckCard{{Name: "Metamorphosis Fanatic", ManaValue: 6, Miracle: "{1}{B}", Count: 1}, {Name: "Swamp", Land: true, Count: 30}}
	swamp := func(c *protocol.CardView) {
		c.Name, c.TypeLine = "Swamp", "Basic Land — Swamp"
		c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{B}"}}
	}
	swamps := []protocol.CardView{land(cardID(110), 0, tapped(), swamp), land(cardID(111), 0, tapped(), swamp), land(cardID(112), 0, tapped(), swamp)}
	build := func(cfg heuristic.Config, deck []aiseat.DeckCard) (*heuristic.Policy, aiseat.Input) {
		cards := []protocol.CardView{land(cardID(1), 0, swamp), fanatic}
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
			withBattlefield(swamps...),
			withTurn(6, 0, "precombat_main"),
			withChoice(protocol.PendingChoiceView{
				ID: "ponder", Kind: "look_at_top", Chooser: seatID(0).String(),
				Reason: "look at the top two cards", Options: cards,
			}))
		p := heuristic.NewWithConfig(cfg)
		p.SetOwnDeck(seatID(0), deck)
		return p, input(0, v, lookAtTopMoves(t, cards...)...)
	}
	p, in := build(heuristic.DefaultConfig(), deck)
	if got := chose(t, in, decide(t, p, in)); got != "put Metamorphosis Fanatic on top" {
		t.Errorf("chose %q, want the Fanatic first: its miracle is {1}{B}", got)
	}
	p, in = build(withoutMiracle(), deck)
	if got := chose(t, in, decide(t, p, in)); got != "leave the order alone" {
		t.Errorf("switch off chose %q, want the land first", got)
	}
	// A decklist without the miracle cost: priced at {4}{B}{B}.
	plain := []aiseat.DeckCard{{Name: "Metamorphosis Fanatic", ManaValue: 6, Count: 1}, {Name: "Swamp", Land: true, Count: 30}}
	p, in = build(heuristic.DefaultConfig(), plain)
	if got := chose(t, in, decide(t, p, in)); got != "leave the order alone" {
		t.Errorf("no miracle on the list: chose %q, want the land first", got)
	}
}

// A put-back's order (Brainstorm) under Aminatou: Archetype of Imagination
// over the land is no stranded draw (topStrandsLand), since it is cast for
// {U}{U} off the three Islands out. Off, the land goes first.
func TestAPutBackDrawsTheMiracleFirst(t *testing.T) {
	const choiceID = "choice-put"
	island := land(cardID(1), 0, func(c *protocol.CardView) { c.Name, c.TypeLine = "Island", "Basic Land — Island" })
	arch := archetype()
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(append(ownIslands(100, 3), aminatouOf(0))...), withTurn(6, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "put_in_library", Chooser: seatID(0).String(), Count: 2,
			Reason: "Put these cards on top of your library in any order", Options: []protocol.CardView{island, arch},
		}))
	in := input(0, v,
		choiceMove(t, 0, choiceID, "the Island first", map[string]any{"top_order": []string{island.InstanceID, arch.InstanceID}, "bottom": []string{}}),
		choiceMove(t, 0, choiceID, "Archetype first", map[string]any{"top_order": []string{arch.InstanceID, island.InstanceID}, "bottom": []string{}}))
	if got := chose(t, in, decide(t, aminatouPolicy(heuristic.DefaultConfig()), in)); got != "Archetype first" {
		t.Errorf("chose %q, want Archetype first: Aminatou makes it {U}{U}", got)
	}
	if got := chose(t, in, decide(t, aminatouPolicy(withoutMiracle()), in)); got != "the Island first" {
		t.Errorf("switch off chose %q, want the land first", got)
	}
}
