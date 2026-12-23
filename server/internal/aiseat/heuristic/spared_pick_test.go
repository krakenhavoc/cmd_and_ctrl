package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// spared_pick_test.go pins Config.PriceSparedPicks (#7485): the bot's own
// Duneblast, "choose up to one creature; destroy the rest", spares its
// best creature instead of choosing nothing.

func noSparedPicks() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceSparedPicks = false
	return heuristic.NewWithConfig(c)
}

// duneblastPrompt is the caster's Duneblast pick over every creature in
// options, and the moves answering it: nothing, or each one.
func duneblastPrompt(t *testing.T, v protocol.GameView, options ...protocol.CardView) aiseat.Input {
	t.Helper()
	withChoice(protocol.PendingChoiceView{
		ID: "dune", Kind: "own_permanents", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
		Source: cardID(99), Reason: "Duneblast — choose up to one creature; destroy the rest", Options: options, ChooseMax: 1,
	})(&v)
	moves := []legal.Move{choiceMove(t, 0, "dune", "choose nothing", map[string]any{})}
	for _, o := range options {
		moves = append(moves, choiceMove(t, 0, "dune", "choose "+o.Name, map[string]any{"card_ids": []string{o.InstanceID}}))
	}
	return input(0, v, moves...)
}

// data51's seed 7540203, seating B, T14: the caster's twelve creatures
// against the last opponent's eight, Seeker of Sunlight 9/9 among them.
func TestDuneblastSparesTheBotsBestCreature(t *testing.T) {
	mine := []protocol.CardView{
		creature(cardID(1), 0, "Ironsoul Enforcer", 5, 5, func(c *protocol.CardView) { c.ManaCost = "{4}{W}" }),
		creature(cardID(2), 0, "Scuttling Doom Engine", 3, 6, func(c *protocol.CardView) { c.ManaCost = "{6}"; c.TypeLine = "Artifact Creature — Construct" }),
		creature(cardID(3), 0, "Wandering Tombshell", 1, 6, func(c *protocol.CardView) { c.ManaCost = "{3}{B}" }),
		creature(cardID(4), 0, "Thought Harvester", 2, 4, func(c *protocol.CardView) { c.ManaCost = "{3}{U}" }),
		creature(cardID(5), 0, "Ingris Stingerquill", 1, 4, func(c *protocol.CardView) { c.ManaCost = "{2}{B}" }),
		creature(cardID(6), 0, "Azlask", 2, 2, func(c *protocol.CardView) { c.ManaCost = "{3}{G}" }),
	}
	for i := range 6 {
		mine = append(mine, creature(cardID(10+i), 0, fmt.Sprintf("Cadet %d", i+1), 1, 1, tokenOpt))
	}
	theirs := []protocol.CardView{creature(cardID(20), 1, "Seeker of Sunlight", 9, 9, func(c *protocol.CardView) { c.ManaCost = "{2}{G}" })}
	for i := range 7 {
		theirs = append(theirs, creature(cardID(21+i), 1, fmt.Sprintf("Opposing %d", i+1), 2, 2))
	}
	all := append(append([]protocol.CardView{}, mine...), theirs...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(21)), newSeat(1)},
		withBattlefield(all...),
		withTurn(14, 0, "precombat_main"))
	in := duneblastPrompt(t, v, all...)
	got := chose(t, in, decide(t, heuristic.New(), in))
	if got != "choose Ironsoul Enforcer" && got != "choose Scuttling Doom Engine" {
		t.Errorf("the heuristic chose %q, want Ironsoul Enforcer or Scuttling Doom Engine spared", got)
	}
	if got := chose(t, in, decide(t, noSparedPicks(), in)); got != "choose nothing" {
		t.Errorf("with PriceSparedPicks off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// With only an opponent's creature and its own indestructible one on
// offer, sparing either buys nothing: the bot chooses nothing.
func TestDuneblastSparesNothingWhenNothingOfItsOwnWouldDie(t *testing.T) {
	god := creature(cardID(1), 0, "Indestructible God", 5, 5, keywords("indestructible"))
	opp := creature(cardID(2), 1, "Seeker of Sunlight", 9, 9)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(god, opp),
		withTurn(14, 0, "precombat_main"))
	in := duneblastPrompt(t, v, god, opp)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose nothing" {
		t.Errorf("the heuristic chose %q, want nothing spared", got)
	}
}
