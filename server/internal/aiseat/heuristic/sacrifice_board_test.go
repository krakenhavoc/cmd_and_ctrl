package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_board_test.go covers Config.SacrificePicksReadBoard (#7615).

// wireEdict answers "sacrifice a creature" over cards as the wire asks it:
// the prompt lists its candidates without their rows, anthems, keyword
// grants or mana abilities.
func wireEdict(t *testing.T, on bool, hand []protocol.CardView, cards ...protocol.CardView) string {
	t.Helper()
	const id = "c-7615"
	ch := protocol.PendingChoiceView{ID: id, Kind: "choose_cards", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
		Reason: "Sacrifice a creature or planeswalker", ChooseDestination: "sacrifice", ChooseMin: 1, ChooseMax: 1, Count: 1}
	for _, c := range cards {
		c.AbilityRows, c.Anthems, c.KeywordGrants, c.ManaAbilities = nil, nil, nil, nil
		ch.Options = append(ch.Options, c)
	}
	in := input(0, newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withTurn(6, 1, "precombat_main"), withBattlefield(cards...), withChoice(ch)))
	for _, c := range cards {
		in.Moves = append(in.Moves, choiceMove(t, 0, id, c.Name, map[string]any{"card_ids": []string{c.InstanceID}}))
	}
	cfg := heuristic.DefaultConfig()
	cfg.SacrificePicksReadBoard = on
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func thopterToken(id string) protocol.CardView {
	c := creature(id, 0, "Thopter", 2, 2, keywords("flying"))
	c.TypeLine, c.IsToken = "Token Artifact Creature — Thopter", true
	return c
}

// judged-cda17709-1743-s2: The Eldest Reborn and Stridehangar Automaton,
// whose anthem pumps the Thopter token.
func TestAnEdictReadsTheAnthemOffTheBattlefield(t *testing.T) {
	auto := creature(cardID(1), 0, "Stridehangar Automaton", 1, 4)
	auto.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Thopters you control get +1/+1."}}
	auto.Anthems = []protocol.AnthemView{{Power: 1, Toughness: 1, Creatures: []string{cardID(2)}}}
	if got := wireEdict(t, false, nil, auto, thopterToken(cardID(2))); got != auto.Name {
		t.Fatalf("switch off: gave up %q; the test no longer shows the difference", got)
	}
	if got := wireEdict(t, true, nil, auto, thopterToken(cardID(2))); got != "Thopter" {
		t.Errorf("gave up %q, want the Thopter token", got)
	}
	// Guard: the same body with no text is still the cheaper one to lose.
	plain := creature(cardID(1), 0, "Plain Construct", 1, 4)
	if got := wireEdict(t, true, nil, plain, thopterToken(cardID(2))); got != plain.Name {
		t.Errorf("gave up %q, want the 1/4 with no text", got)
	}
}

// judged-539f16f6-1304-s3: #7498's keyword grant, on the prompt the wire
// really sends.
func TestAnEdictReadsTheKeywordGrantOffTheBattlefield(t *testing.T) {
	kin := creature(cardID(1), 0, "Ainok Bond-Kin", 2, 1)
	kin.KeywordGrants = []protocol.KeywordGrantView{{Keyword: "first strike", Creatures: []string{cardID(3)}}}
	walkers := creature(cardID(2), 0, "Beast Walkers", 2, 2)
	tree := creature(cardID(3), 0, "Treebeard, Gracious Host", 6, 11, keywords("trample", "first strike"))
	if got := wireEdict(t, false, nil, kin, walkers, tree); got != kin.Name {
		t.Fatalf("switch off: gave up %q; the test no longer shows the difference", got)
	}
	if got := wireEdict(t, true, nil, kin, walkers, tree); got != walkers.Name {
		t.Errorf("gave up %q, want the 2/2", got)
	}
}

// judged-62636acc-830-s2: Omnath makes an Elemental off each land, and one
// is in hand; the commander at 3 loyalty goes back to the command zone.
func TestAnEdictChargesTheLandfallEngine(t *testing.T) {
	omnath := creature(cardID(1), 0, "Omnath, Locus of Rage", 5, 5)
	omnath.AbilityRows = []protocol.AbilityRowView{
		{Kind: "triggered", Label: "Create a 5/5 Elemental", Purpose: &protocol.PurposeView{LandfallPayoff: &protocol.LandfallPayoffView{Tokens: 1}}},
		{Kind: "triggered", Label: "3 damage to any target"},
	}
	windgrace := protocol.CardView{InstanceID: cardID(2), Name: "Lord Windgrace", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker — Windgrace", ManaCost: "{2}{B}{R}{G}", Counters: map[string]int{"loyalty": 3},
		IsCommander: true, KnownByYou: true}
	hand := []protocol.CardView{land(cardID(9), 0)}
	if got := wireEdict(t, false, hand, omnath, windgrace); got != omnath.Name {
		t.Fatalf("switch off: gave up %q; the test no longer shows the difference", got)
	}
	// newSeat records no earlier cast of the commander, so its price here
	// is one CommanderTax below the position's; Omnath's still tops it.
	if got := wireEdict(t, true, hand, omnath, windgrace); got != windgrace.Name {
		t.Errorf("gave up %q, want the commander at 3 loyalty", got)
	}
}
