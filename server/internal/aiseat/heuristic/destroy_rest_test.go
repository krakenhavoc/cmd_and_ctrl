package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// destroy_rest_test.go is Config.DestroyRestKeepsBest (destroy_rest.go):
// data51's seed 7540203, seating B, turn 14. Duneblast's caster was asked
// which creature stays and chose nothing, destroying its own Ironsoul
// Enforcer and Scuttling Doom Engine with the rest.

func duneblastBoard() (protocol.GameView, []protocol.CardView) {
	setCost := func(cost, typeLine string) func(*protocol.CardView) {
		return func(c *protocol.CardView) { c.ManaCost, c.TypeLine = cost, typeLine }
	}
	token := func(c *protocol.CardView) { c.IsToken = true; c.ManaCost = "" }
	mine := []protocol.CardView{
		creature(cardID(1), 0, "Ironsoul Enforcer", 5, 5, setCost("{4}{W}", "Artifact Creature — Soldier")),
		creature(cardID(2), 0, "Scuttling Doom Engine", 3, 6, setCost("{6}", "Artifact Creature — Construct")),
		creature(cardID(3), 0, "Cadet", 2, 2, token),
		creature(cardID(4), 0, "Cadet", 2, 2, token),
		creature(cardID(5), 0, "Ingris Stingerquill", 1, 4, setCost("{1}{G}", "Creature — Insect")),
	}
	theirs := []protocol.CardView{
		creature(cardID(11), 1, "Seeker of Sunlight", 9, 9, setCost("{2}{G}", "Creature — Human Druid")),
		creature(cardID(12), 1, "Spartan Veteran", 1, 1, setCost("{1}{W}", "Creature — Human Soldier")),
	}
	all := append(append([]protocol.CardView{}, mine...), theirs...)
	bf := append(ownIslands(100, 8), all...)
	v := newView([]protocol.PlayerView{newSeat(0, func(s *protocol.PlayerView) { s.Life = 21 }), newSeat(1, func(s *protocol.PlayerView) { s.Life = 24 })},
		withBattlefield(bf...),
		withTurn(14, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "dune", Kind: "own_permanents", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Reason: "Duneblast — choose up to one creature; destroy the rest", ChooseMin: 0, ChooseMax: 1,
			Options: all,
		}))
	return v, all
}

func duneblastMoves(t *testing.T, v protocol.GameView, all []protocol.CardView) func(*heuristic.Policy) string {
	t.Helper()
	in := input(0, v, choiceMove(t, 0, "dune", "nothing", map[string]any{"card_ids": []string{}}))
	for _, c := range all {
		in.Moves = append(in.Moves, choiceMove(t, 0, "dune", c.Name, map[string]any{"card_ids": []string{c.InstanceID}}))
	}
	return func(p *heuristic.Policy) string { return chose(t, in, decide(t, p, in)) }
}

func TestDuneblastKeepsTheBotsBestCreature(t *testing.T) {
	v, all := duneblastBoard()
	pick := duneblastMoves(t, v, all)
	if got := pick(heuristic.New()); got != "Ironsoul Enforcer" && got != "Scuttling Doom Engine" {
		t.Errorf("the heuristic kept %q, want its Ironsoul Enforcer or Scuttling Doom Engine", got)
	}
	if got := pick(withConfig(func(c *heuristic.Config) { c.DestroyRestKeepsBest = false })); got != "nothing" {
		t.Errorf("with DestroyRestKeepsBest off the heuristic kept %q; the test no longer shows the difference", got)
	}
}

// With only an opponent's creature and an indestructible one of its own on
// the battlefield, the bot names nothing: sparing the opponent's helps
// them, and its own survives anyway.
func TestDuneblastNeverSparesAnOpponentsCreature(t *testing.T) {
	indestructible := func(c *protocol.CardView) { c.Abilities = append(c.Abilities, "indestructible") }
	all := []protocol.CardView{
		creature(cardID(1), 0, "Darksteel Myr", 0, 1, indestructible),
		creature(cardID(11), 1, "Seeker of Sunlight", 9, 9),
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(append(ownIslands(100, 8), all...)...),
		withTurn(14, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "dune", Kind: "own_permanents", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Reason: "Duneblast — choose up to one creature; destroy the rest", ChooseMin: 0, ChooseMax: 1,
			Options: all,
		}))
	if got := duneblastMoves(t, v, all)(heuristic.New()); got != "nothing" {
		t.Errorf("the heuristic kept %q, want nothing", got)
	}
}
