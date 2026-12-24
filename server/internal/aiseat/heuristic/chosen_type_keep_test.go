package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// chosen_type_keep_test.go is Config.ChosenTypeKeepsMost
// (chosen_type_keep.go, #7756): judged54's seed 7854601, round 7. Kindred
// Dominance's type prompt went to the first type offered, Thopter, the
// bot's most common, which kept two Ornithopters and destroyed Yuriko, the
// bot's commander.

func kindredDominanceBoard(sweep protocol.SweepView) protocol.GameView {
	typed := func(cost, typeLine string) func(*protocol.CardView) {
		return func(c *protocol.CardView) { c.ManaCost, c.TypeLine = cost, typeLine }
	}
	commander := func(c *protocol.CardView) { c.IsCommander = true }
	mine := []protocol.CardView{
		creature(cardID(1), 0, "Ornithopter of Paradise", 0, 2, typed("{1}", "Artifact Creature — Thopter")),
		creature(cardID(2), 0, "Ornithopter", 0, 2, typed("{0}", "Artifact Creature — Thopter")),
		creature(cardID(3), 0, "Baleful Strix", 1, 1, typed("{U}{B}", "Artifact Creature — Bird")),
		creature(cardID(4), 0, "Yuriko, the Tiger's Shadow", 1, 3, typed("{1}{U}{B}", "Legendary Creature — Human Ninja"), commander),
	}
	theirs := []protocol.CardView{
		creature(cardID(11), 1, "Mother of Runes", 1, 1, typed("{W}", "Creature — Human Cleric")),
		creature(cardID(12), 1, "Adeline, Resplendent Cathar", 4, 4, typed("{1}{W}{W}", "Legendary Creature — Human Knight"), commander),
	}
	spell := protocol.CardView{
		InstanceID: cardID(50), Name: "Kindred Dominance", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Sorcery", ManaCost: "{5}{B}{B}", KnownByYou: true,
		Purpose: &protocol.PurposeView{Sweep: &sweep},
	}
	return newView([]protocol.PlayerView{newSeat(0, func(s *protocol.PlayerView) { s.Life = 26 }), newSeat(1, func(s *protocol.PlayerView) { s.Life = 41 })},
		withBattlefield(append(append(ownIslands(100, 8), mine...), theirs...)...),
		withStack(spell),
		withTurn(25, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "kd", Kind: "choose_creature_type", Chooser: seatID(0).String(), Source: cardID(50),
			Reason: "Kindred Dominance — choose a creature type",
		}))
}

func kindredDominancePick(t *testing.T, v protocol.GameView, types ...string) func(*heuristic.Policy) string {
	t.Helper()
	in := input(0, v)
	for _, ty := range types {
		in.Moves = append(in.Moves, choiceMove(t, 0, "kd", ty, map[string]any{"creature_type": ty}))
	}
	return func(p *heuristic.Policy) string { return chose(t, in, decide(t, p, in)) }
}

var kindredDominanceSweep = protocol.SweepView{Matches: "creatures", How: "destroy", Partial: true, SparesChosenType: true}

func TestKindredDominanceKeepsTheCommanderOverTwoOrnithopters(t *testing.T) {
	pick := kindredDominancePick(t, kindredDominanceBoard(kindredDominanceSweep), "Thopter", "Bird", "Human", "Ninja")
	if got := pick(heuristic.New()); got != "Ninja" {
		t.Errorf("the heuristic named %q, want Ninja: it keeps Yuriko and spares no opposing creature", got)
	}
	if got := pick(withConfig(func(c *heuristic.Config) { c.ChosenTypeKeepsMost = false })); got != "Thopter" {
		t.Errorf("with ChosenTypeKeepsMost off the heuristic named %q; the test no longer shows the difference", got)
	}
}

// Human keeps Yuriko too, but it spares the opponent's Mother of Runes and
// Adeline: offered Human before Ninja, the bot still names Ninja.
func TestKindredDominanceDoesNotSpareTheOpponentsTribe(t *testing.T) {
	pick := kindredDominancePick(t, kindredDominanceBoard(kindredDominanceSweep), "Human", "Ninja")
	if got := pick(heuristic.New()); got != "Ninja" {
		t.Errorf("the heuristic named %q, want Ninja over Human, which spares the opponent's Humans", got)
	}
}

// A sweep that doesn't say it spares the chosen type (Extinction declares
// the same Sweep without SparesChosenType) keeps the first type offered.
func TestChosenTypeKeepNeedsTheSparesChosenTypeDeclaration(t *testing.T) {
	sweep := kindredDominanceSweep
	sweep.SparesChosenType = false
	pick := kindredDominancePick(t, kindredDominanceBoard(sweep), "Thopter", "Bird", "Human", "Ninja")
	if got := pick(heuristic.New()); got != "Thopter" {
		t.Errorf("the heuristic named %q for an undeclared sweep, want the first type offered (Thopter)", got)
	}
}
