package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_each_payoff_test.go is #9900's Config.PriceEachSacrificePayoff:
// Angelic Aberration's "sacrifice any number of creatures each with base
// power or toughness 1 or less. Create that many 4/4 colorless Eldrazi
// Angel creature tokens with flying and vigilance" was answered with
// nothing in 3 of 3 picks of data146's round.

var aberrationPayoff = protocol.SacrificePayoffView{Tokens: 1, TokenPower: 4, TokenToughness: 4,
	TokenKeywords: "flying,vigilance", Each: true, Of: "creature"}

func noEachSacrificePayoff() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceEachSacrificePayoff = false
	return heuristic.NewWithConfig(c)
}

// anyNumberPrompt is the source's "sacrifice any number" prompt over the
// options, answered by each listed set.
func anyNumberPrompt(t *testing.T, v protocol.GameView, src protocol.CardView, options []protocol.CardView, sets ...[]protocol.CardView) aiseat.Input {
	t.Helper()
	withChoice(protocol.PendingChoiceView{
		ID: "sac", Kind: "own_permanents", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
		Source: src.InstanceID, Reason: "Angelic Aberration — sacrifice any number of creatures each with base power or toughness 1 or less",
		Options: options, ChooseMax: len(options),
	})(&v)
	var moves []legal.Move
	for _, set := range sets {
		ids, names := []string{}, []string{}
		for _, c := range set {
			ids = append(ids, c.InstanceID)
			names = append(names, c.Name)
		}
		label := "choose nothing"
		if len(names) > 0 {
			label = "choose " + strings.Join(names, " + ")
		}
		moves = append(moves, choiceMove(t, 0, "sac", label, map[string]any{"card_ids": ids}))
	}
	return input(0, v, moves...)
}

func aberrationSource() protocol.CardView {
	return creature(cardID(1), 0, "Angelic Aberration", 4, 4, withAbilities("flying", "vigilance"),
		withSacrificePayoff("Angelic Aberration — sacrifice any number of creatures each with base power or toughness 1 or less, then create that many 4/4 Eldrazi Angels", aberrationPayoff))
}

// Seed 14610100 T7, seat 3 (m3c-eldrazi-incursion): offered nothing, the
// Eldrazi Spawn, the Spawn and Ulalek, or Ulalek. The Spawn becomes an
// Angel; the commander stays.
func TestAngelicAberrationTradesASpawnNotItsCommander(t *testing.T) {
	src := aberrationSource()
	spawn := creature(cardID(2), 0, "Eldrazi Spawn", 0, 1, tokenOpt, func(c *protocol.CardView) { c.TypeLine = "Token Creature — Eldrazi Spawn" })
	ulalek := creature(cardID(3), 0, "Ulalek, Fused Atrocity", 2, 5, func(c *protocol.CardView) { c.IsCommander = true })
	opp := creature(cardID(4), 1, "Grizzly Bears", 2, 2)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(src, spawn, ulalek, opp),
		withTurn(7, 0, "postcombat_main"))
	options := []protocol.CardView{spawn, ulalek}
	in := anyNumberPrompt(t, v, src, options, nil, []protocol.CardView{spawn}, []protocol.CardView{spawn, ulalek}, []protocol.CardView{ulalek})
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose Eldrazi Spawn" {
		t.Errorf("the heuristic chose %q, want the Spawn traded for an Angel and Ulalek kept", got)
	}
	if got := chose(t, in, decide(t, noEachSacrificePayoff(), in)); got != "choose nothing" {
		t.Errorf("with PriceEachSacrificePayoff off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// Seed 14610101 T12, seat 0: two Eldrazi Scions, and both go.
func TestAngelicAberrationTradesEveryScion(t *testing.T) {
	src := aberrationSource()
	scion := func(i int) protocol.CardView {
		return creature(cardID(i), 0, "Eldrazi Scion", 1, 1, tokenOpt, func(c *protocol.CardView) { c.TypeLine = "Token Creature — Eldrazi Scion" })
	}
	a, b := scion(2), scion(3)
	b.Name = "Eldrazi Scion 2"
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(src, a, b),
		withTurn(12, 0, "precombat_main"))
	in := anyNumberPrompt(t, v, src, []protocol.CardView{a, b}, nil, []protocol.CardView{a}, []protocol.CardView{a, b}, []protocol.CardView{b})
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose Eldrazi Scion + Eldrazi Scion 2" {
		t.Errorf("the heuristic chose %q, want both Scions traded for Angels", got)
	}
}

// The commander alone on offer (a pick of at most one) stays.
func TestAngelicAberrationKeepsTheCommanderAlone(t *testing.T) {
	src := aberrationSource()
	ulalek := creature(cardID(3), 0, "Ulalek, Fused Atrocity", 2, 5, func(c *protocol.CardView) { c.IsCommander = true })
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(src, ulalek),
		withTurn(7, 0, "postcombat_main"))
	in := anyNumberPrompt(t, v, src, []protocol.CardView{ulalek}, nil, []protocol.CardView{ulalek})
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose nothing" {
		t.Errorf("the heuristic chose %q, want the commander kept", got)
	}
}
