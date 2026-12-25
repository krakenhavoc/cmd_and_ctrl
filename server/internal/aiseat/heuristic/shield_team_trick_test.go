package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shield_team_trick_test.go is Config.ShieldsTakeTeamTricks
// (shield_team_trick.go, #8205).

func teamTricksProxied() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.ShieldsTakeTeamTricks = false })
}

// makeAStand is Make a Stand as the catalog declares it.
func makeAStand(id string) protocol.CardView {
	c := spell(id, 0, "Make a Stand", "{2}{W}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"survive", "pump"}}
	return c
}

// TestTeamTrickIsKeptWithNothingToSave: seeds 11900207 round 4 (the bot's
// first main phase) and 11900101 round 18 (an opponent's end step). With
// no threat on the stack and no combat, Make a Stand stays in hand; with
// the switch off the proxy casts it, as on develop.
func TestTeamTrickIsKeptWithNothingToSave(t *testing.T) {
	for _, tc := range []struct {
		name   string
		active int
		step   string
	}{
		{"own first main phase (11900207 r4)", 0, "precombat_main"},
		{"an opponent's end step (11900101 r18)", 1, "end"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			board := append(openPlains(3), creature(cardID(1), 0, "Thalia, Guardian of Thraben", 2, 1, keywords("first strike")),
				creature(cardID(10), 1, "Citizen", 1, 1))
			v := newView([]protocol.PlayerView{newSeat(0, withHand(makeAStand(cardID(20))), withLife(38)), newSeat(1)},
				withBattlefield(board...), withTurn(4, tc.active, tc.step))
			in := input(0, v, passMove(0), castMove(t, 0, cardID(20), "Cast Make a Stand"))
			if got := chose(t, in, decide(t, teamTricksProxied(), in)); got != "Cast Make a Stand" {
				t.Fatalf("with ShieldsTakeTeamTricks off chose %q: the test shows nothing", got)
			}
			if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
				t.Errorf("with nothing to save chose %q, want Make a Stand kept", got)
			}
		})
	}
}

// TestTeamTrickSavesBlockers: seed 11900101 round 18's combat. The bot's
// Righteous Valkyrie 5/4 and Knight of the White Orchid 2/2 block a 5/4
// Goreclaw, and both would die; Make a Stand keeps them.
func TestTeamTrickSavesBlockers(t *testing.T) {
	gc := cardID(10)
	board := append(openPlains(3), creature(gc, 1, "Goreclaw, Terror of Qal Sisma", 5, 4, attacking(0), keywords("trample")),
		creature(cardID(1), 0, "Righteous Valkyrie", 5, 4, blocking(gc), keywords("flying")),
		creature(cardID(2), 0, "Knight of the White Orchid", 2, 2, blocking(gc), keywords("first strike")))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(makeAStand(cardID(20))), withLife(14)), newSeat(1)},
		withBattlefield(board...), withTurn(18, 1, "declare_blockers"))
	in := input(0, v, passMove(0), castMove(t, 0, cardID(20), "Cast Make a Stand"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Make a Stand" {
		t.Errorf("with its blockers dying chose %q, want Make a Stand cast", got)
	}
}

func TestShieldsTakeTeamTricksIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().ShieldsTakeTeamTricks || !heuristic.DefaultConfig().ShieldsTakeTeamTricks {
		t.Error("ShieldsTakeTeamTricks: want on in DefaultConfig and off in BaselineConfig")
	}
}
