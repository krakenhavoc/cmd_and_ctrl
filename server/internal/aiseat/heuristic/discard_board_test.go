package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// discard_board_test.go covers #7615's three discard terms
// (discard_board.go).

// boardDiscard answers ownDiscard's prompt with more permanents on the
// bot's battlefield and cfg changed by off.
func boardDiscard(t *testing.T, off func(*heuristic.Config), bf []protocol.CardView, hand ...protocol.CardView) string {
	t.Helper()
	in := ownDiscard(t, 30, 6, hand...)
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, bf...)
	in.View.Battlefield.Count = len(in.View.Battlefield.Cards)
	cfg := heuristic.DefaultConfig()
	if off != nil {
		off(&cfg)
	}
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

// judged-59819270-885-s3: with Purphoros out a creature is worth its body
// and 2 damage to each opponent.
func TestDiscardKeepsTheCreaturePurphorosPaysFor(t *testing.T) {
	person := creature(cardID(1), 0, "Person of Interest", 2, 2)
	person.ManaCost = "{3}{R}"
	score := spell(cardID(2), 0, "Big Score", "{3}{R}")
	score.Purpose = &protocol.PurposeView{Draws: 2, Tokens: 2}
	purphoros := creature(cardID(3), 0, "Purphoros, God of the Forge", 6, 5)
	purphoros.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "2 damage to each opponent",
		Purpose: &protocol.PurposeView{CreatureEnterPayoff: &protocol.CreatureEnterPayoffView{DamageEachOpponent: 2}}}}
	off := func(c *heuristic.Config) { c.DiscardKeepsEntryPayoffs = false }
	if got := boardDiscard(t, off, []protocol.CardView{purphoros}, person, score); got != "discard Person of Interest" {
		t.Fatalf("switch off: %q; the test no longer shows the difference", got)
	}
	if got := boardDiscard(t, nil, []protocol.CardView{purphoros}, person, score); got != "discard Big Score" {
		t.Errorf("%q, want Big Score", got)
	}
	// Guard: with no payoff on the battlefield nothing changes.
	if got := boardDiscard(t, nil, nil, person, score); got != "discard Person of Interest" {
		t.Errorf("no payoff: %q, want Person of Interest", got)
	}
}

// judged-e84da425-1934-s3: a 6/5 flying Vehicle is more than an artifact
// of its mana value, if there is a creature to crew it.
func TestDiscardKeepsTheVehicleItCanCrew(t *testing.T) {
	sky := protocol.CardView{InstanceID: cardID(1), Name: "Skysovereign, Consul Flagship", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Artifact — Vehicle", ManaCost: "{5}", Power: 6, Toughness: 5, Abilities: []string{"flying"}, KnownByYou: true,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "3 damage"}}}
	mastery := protocol.CardView{InstanceID: cardID(2), Name: "Ugin's Mastery", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Enchantment", ManaCost: "{4}", KnownByYou: true,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "Manifest"}, {Kind: "triggered", Label: "Turn it face up"}}}
	crew := []protocol.CardView{creature(cardID(3), 0, "Geode Rager", 4, 3)}
	off := func(c *heuristic.Config) { c.DiscardKeepsVehicles = false }
	if got := boardDiscard(t, off, crew, sky, mastery); got != "discard "+sky.Name {
		t.Fatalf("switch off: %q; the test no longer shows the difference", got)
	}
	if got := boardDiscard(t, nil, crew, sky, mastery); got != "discard "+mastery.Name {
		t.Errorf("%q, want Ugin's Mastery", got)
	}
	// Guard: nothing to crew it, so it is priced as before.
	if got := boardDiscard(t, nil, nil, sky, mastery); got != "discard "+sky.Name {
		t.Errorf("no creature: %q, want the Vehicle", got)
	}
}

// judged-d85c4f14-1007-s1: the bot keeps the land of the colour it has
// fewest sources of, whichever is offered first.
func TestDiscardKeepsTheScarceColour(t *testing.T) {
	basic := func(id, name, sym string) protocol.CardView {
		c := land(id, 0)
		c.Name, c.TypeLine = name, "Basic Land — "+name
		c.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{" + sym + "}"}}
		return c
	}
	board := []protocol.CardView{basic(cardID(10), "Island", "U"), basic(cardID(11), "Island", "U"), basic(cardID(12), "Plains", "W")}
	plains, isl := basic(cardID(1), "Plains", "W"), basic(cardID(2), "Island", "U")
	off := func(c *heuristic.Config) { c.DiscardKeepsScarceColor = false }
	if got := boardDiscard(t, off, board, plains, isl); got != "discard Plains" {
		t.Fatalf("switch off: %q; the test no longer shows the difference", got)
	}
	for _, hand := range [][]protocol.CardView{{plains, isl}, {isl, plains}} {
		if got := boardDiscard(t, nil, board, hand...); got != "discard Island" {
			t.Errorf("%q, want the Island", got)
		}
	}
	// Guard: a colour is a tie-break; a spare land still goes before a spell.
	if got := boardDiscard(t, nil, board, strike(cardID(3)), plains); got != "discard Plains" {
		t.Errorf("%q, want the spare Plains over Lightning Strike", got)
	}
}
